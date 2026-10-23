// Package photoframe places a source image on a fixed canvas before composition.
package photoframe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/steklomarket/pkg/photocompose"
)

const MaxFileBytes = 24 << 20
const maxPixels = 40_000_000

var backgroundPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Format is owned by server configuration, never by a processing request.
type Format struct {
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Background string `json:"background"`
}

// Offsets are measured in canvas-width/canvas-height units from the center.
// Zoom is relative to the selected crop (cover) or contain scale.
type Framing struct {
	Mode    string  `json:"mode"`
	Zoom    float64 `json:"zoom"`
	OffsetX float64 `json:"offset_x"`
	OffsetY float64 `json:"offset_y"`
}

type Result struct {
	Data   []byte
	Width  int
	Height int
}

func Default(mode string) Framing {
	return Framing{Mode: mode, Zoom: 1}
}

func ValidateFormat(format Format) error {
	if format.Width <= 0 || format.Height <= 0 || format.Width > 6000 || format.Height > 6000 || int64(format.Width)*int64(format.Height) > maxPixels {
		return errors.New("photo output dimensions must be positive, at most 6000 per side and 40 million pixels")
	}
	if !backgroundPattern.MatchString(format.Background) {
		return errors.New("photo output background must be #RRGGBB")
	}
	return nil
}

func ValidateFraming(framing Framing) error {
	if framing.Mode != "crop" && framing.Mode != "contain" {
		return errors.New("photo framing mode must be crop or contain")
	}
	if math.IsNaN(framing.Zoom) || math.IsInf(framing.Zoom, 0) || framing.Zoom < 0.1 || framing.Zoom > 5 {
		return errors.New("photo framing zoom must be between 0.1 and 5")
	}
	for _, offset := range []float64{framing.OffsetX, framing.OffsetY} {
		if math.IsNaN(offset) || math.IsInf(offset, 0) || offset < -2 || offset > 2 {
			return errors.New("photo framing offsets must be between -2 and 2")
		}
	}
	return nil
}

func Validate(format Format, framing Framing) error {
	if err := ValidateFormat(format); err != nil {
		return err
	}
	return ValidateFraming(framing)
}

// Frame auto-orients and resamples an image directly onto the final canvas.
// An affine viewport avoids allocating a huge intermediate at high crop zoom.
func Frame(ctx context.Context, inputPath string, format Format, framing Framing, magickPath string, timeout time.Duration) (*Result, error) {
	if err := Validate(format, framing); err != nil {
		return nil, err
	}
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	inputPath, err := filepath.Abs(inputPath)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(inputPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > MaxFileBytes {
		return nil, errors.New("photo source must be a bounded regular image file")
	}
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	header := make([]byte, 512)
	n, readErr := file.Read(header)
	file.Close()
	if readErr != nil && readErr != io.EOF {
		return nil, readErr
	}
	switch http.DetectContentType(header[:n]) {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		return nil, errors.New("photo source must be JPEG, PNG, WebP or GIF")
	}
	if magickPath == "" {
		if executable, err := exec.LookPath("magick"); err == nil {
			magickPath = executable
		} else {
			magickPath = "convert"
		}
	}
	limits := []string{"-limit", "thread", "2", "-limit", "memory", "256MiB", "-limit", "map", "512MiB", "-limit", "disk", "256MiB", "-limit", "width", "20000", "-limit", "height", "20000"}
	metadataArgs := append(append([]string{}, limits...), "-ping", inputPath+"[0]", "-format", "%w %h %[orientation]", "info:")
	metadata, err := run(ctx, magickPath, metadataArgs, 1024)
	if err != nil {
		return nil, fmt.Errorf("inspect photo source: %w", err)
	}
	fields := strings.Fields(string(metadata))
	if len(fields) < 2 {
		return nil, errors.New("photo source dimensions are unavailable")
	}
	width, errW := strconv.Atoi(fields[0])
	height, errH := strconv.Atoi(fields[1])
	if errW != nil || errH != nil || width <= 0 || height <= 0 || int64(width)*int64(height) > maxPixels {
		return nil, errors.New("photo source exceeds the pixel limit")
	}
	if len(fields) > 2 {
		switch fields[2] {
		case "LeftTop", "RightTop", "RightBottom", "LeftBottom":
			width, height = height, width
		}
	}
	scaleX, scaleY := float64(format.Width)/float64(width), float64(format.Height)/float64(height)
	scale := math.Min(scaleX, scaleY)
	if framing.Mode == "crop" {
		scale = math.Max(scaleX, scaleY)
	}
	scale *= framing.Zoom
	x := (float64(format.Width)-float64(width)*scale)/2 + framing.OffsetX*float64(format.Width)
	y := (float64(format.Height)-float64(height)*scale)/2 + framing.OffsetY*float64(format.Height)
	projection := fmt.Sprintf("%.12f,0,0,%.12f,%.12f,%.12f", scale, scale, x, y)
	args := append(append([]string{}, limits...), inputPath+"[0]", "-auto-orient", "+repage", "-colorspace", "sRGB", "-background", format.Background, "-virtual-pixel", "background", "-define", fmt.Sprintf("distort:viewport=%dx%d+0+0", format.Width, format.Height), "+distort", "AffineProjection", projection, "+repage", "-alpha", "remove", "-alpha", "off", "-strip", "-quality", "92", "webp:-")
	data, err := run(ctx, magickPath, args, MaxFileBytes)
	if err != nil {
		return nil, fmt.Errorf("frame photo: %w", err)
	}
	outputWidth, outputHeight, err := photocompose.WebPSize(data)
	if err != nil || outputWidth != format.Width || outputHeight != format.Height {
		return nil, errors.New("photo framing did not produce the configured dimensions")
	}
	return &Result{Data: data, Width: outputWidth, Height: outputHeight}, nil
}

type cappedWriter struct {
	buffer   bytes.Buffer
	limit    int
	truncate bool
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	original := len(p)
	remaining := w.limit - w.buffer.Len()
	if len(p) > remaining {
		if !w.truncate {
			return 0, errors.New("photo command output exceeds the size limit")
		}
		p = p[:max(remaining, 0)]
	}
	w.buffer.Write(p)
	return original, nil
}

func run(ctx context.Context, executable string, args []string, limit int) ([]byte, error) {
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.WaitDelay = 2 * time.Second
	stdout := &cappedWriter{limit: limit}
	stderr := &cappedWriter{limit: 4096, truncate: true}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("image command failed: %w: %s", err, strings.TrimSpace(stderr.buffer.String()))
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if stdout.buffer.Len() == 0 {
		return nil, errors.New("image command returned no data")
	}
	return stdout.buffer.Bytes(), nil
}
