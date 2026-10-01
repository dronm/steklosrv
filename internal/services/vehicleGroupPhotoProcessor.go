package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	vehicleGroupPhotoWidth         = 1200
	vehicleGroupPhotoHeight        = 1600
	vehicleGroupPDFMaxBytes        = 20 << 20
	vehicleGroupBackgroundMaxBytes = 25 << 20
	vehicleGroupRasterMaxBytes     = 24 << 20
	vehicleGroupOutputMaxBytes     = 24 << 20
	vehicleGroupTotalTimeout       = 45 * time.Second
	vehicleGroupProcessTimeout     = 25 * time.Second
)

var errVehicleGroupImageOutputLimit = errors.New("image processing output exceeds size limit")

// composeVehicleGroupCertificate renders page one of an AGC PDF and centers it
// over a vertical photo-bank background. PDF rasterization is deliberately done
// by Poppler: ImageMagick installations often prohibit PDF decoding by policy.
// All paths must come from previously stored files, never from request input.
func composeVehicleGroupCertificate(
	ctx context.Context,
	magickPath string,
	backgroundPath string,
	pdfPath string,
) ([]byte, error) {
	if strings.TrimSpace(magickPath) == "" {
		return nil, errors.New("ImageMagick executable is not configured")
	}
	backgroundPath, err := vehicleGroupExistingFile(backgroundPath, vehicleGroupBackgroundMaxBytes)
	if err != nil {
		return nil, fmt.Errorf("photo-bank background: %w", err)
	}
	pdfPath, err = vehicleGroupExistingFile(pdfPath, vehicleGroupPDFMaxBytes)
	if err != nil {
		return nil, fmt.Errorf("AGC certificate: %w", err)
	}
	if err := vehicleGroupCheckPDF(pdfPath); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, vehicleGroupTotalTimeout)
	defer cancel()

	// -scale-to bounds either page dimension; -f/-l restrict rendering to page 1.
	pagePNG, err := vehicleGroupRunImageCommand(
		ctx,
		"pdftoppm",
		[]string{"-f", "1", "-l", "1", "-singlefile", "-scale-to", "1400", "-png", pdfPath},
		nil,
		vehicleGroupRasterMaxBytes,
	)
	if err != nil {
		return nil, fmt.Errorf("render first AGC certificate page with pdftoppm: %w", err)
	}
	page, format, err := image.DecodeConfig(bytes.NewReader(pagePNG))
	if err != nil || format != "png" || page.Width < 1 || page.Height < 1 || page.Width > 1400 || page.Height > 1400 {
		return nil, errors.New("pdftoppm did not return a valid bounded PNG page")
	}

	// Keep 120 px or more of the source background visible at each side.
	// The white frame around the certificate separates it from busy photos.
	args := []string{
		"-limit", "memory", "128MiB",
		"-limit", "map", "256MiB",
		"-limit", "disk", "256MiB",
		"-limit", "width", "6000",
		"-limit", "height", "6000",
		backgroundPath + "[0]",
		"-auto-orient",
		"-resize", "1200x1600^",
		"-gravity", "center",
		"-extent", "1200x1600",
		"(", "png:-", "-resize", "960x1280", "-bordercolor", "white", "-border", "12", ")",
		"-gravity", "center",
		"-compose", "over",
		"-composite",
		"-background", "white",
		"-alpha", "remove",
		"-alpha", "off",
		"-strip",
		"png:-",
	}
	result, err := vehicleGroupRunImageCommand(ctx, magickPath, args, pagePNG, vehicleGroupOutputMaxBytes)
	if err != nil {
		return nil, fmt.Errorf("combine AGC certificate and photo-bank background: %w", err)
	}
	composed, format, err := image.DecodeConfig(bytes.NewReader(result))
	if err != nil || format != "png" || composed.Width != vehicleGroupPhotoWidth || composed.Height != vehicleGroupPhotoHeight {
		return nil, errors.New("ImageMagick did not return a valid 1200x1600 PNG image")
	}
	return result, nil
}

func vehicleGroupExistingFile(filePath string, maxBytes int64) (string, error) {
	if strings.TrimSpace(filePath) == "" {
		return "", errors.New("file path is empty")
	}
	absolute, err := filepath.Abs(filePath)
	if err != nil {
		return "", fmt.Errorf("resolve file path: %w", err)
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > maxBytes {
		return "", fmt.Errorf("expected a nonempty regular file of at most %d bytes", maxBytes)
	}
	return absolute, nil
}

func vehicleGroupCheckPDF(pdfPath string) error {
	f, err := os.Open(pdfPath)
	if err != nil {
		return fmt.Errorf("open AGC certificate: %w", err)
	}
	defer f.Close()
	header := make([]byte, len("%PDF-"))
	if _, err := io.ReadFull(f, header); err != nil || !bytes.Equal(header, []byte("%PDF-")) {
		return errors.New("AGC certificate is not a PDF")
	}
	return nil
}

type vehicleGroupLimitedOutput struct {
	buffer bytes.Buffer
	limit  int
	cancel context.CancelFunc
	tooBig bool
}

func (w *vehicleGroupLimitedOutput) Write(p []byte) (int, error) {
	if len(p) > w.limit-w.buffer.Len() {
		w.tooBig = true
		w.cancel()
		return 0, errVehicleGroupImageOutputLimit
	}
	return w.buffer.Write(p)
}

// Commands receive separate arguments, so neither stored paths nor PDF data
// can be interpreted by a shell. stderr is capped to avoid returning an
// unbounded ImageMagick/Poppler diagnostic for a damaged source image.
func vehicleGroupRunImageCommand(
	ctx context.Context,
	executable string,
	args []string,
	stdin []byte,
	outputMaxBytes int,
) ([]byte, error) {
	commandCtx, cancel := context.WithTimeout(ctx, vehicleGroupProcessTimeout)
	defer cancel()
	cmd := exec.CommandContext(commandCtx, executable, args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	output := &vehicleGroupLimitedOutput{limit: outputMaxBytes, cancel: cancel}
	cmd.Stdout = output
	var stderr bytes.Buffer
	cmd.Stderr = &vehicleGroupLimitedOutputLog{buffer: &stderr, limit: 4096}
	err := cmd.Run()
	if output.tooBig {
		return nil, errVehicleGroupImageOutputLimit
	}
	if commandCtx.Err() != nil {
		return nil, commandCtx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("%s failed: %w: %s", filepath.Base(executable), err, strings.TrimSpace(stderr.String()))
	}
	if output.buffer.Len() == 0 {
		return nil, fmt.Errorf("%s produced an empty image: %s", filepath.Base(executable), strings.TrimSpace(stderr.String()))
	}
	return output.buffer.Bytes(), nil
}

type vehicleGroupLimitedOutputLog struct {
	buffer *bytes.Buffer
	limit  int
}

func (w *vehicleGroupLimitedOutputLog) Write(p []byte) (int, error) {
	if remaining := w.limit - w.buffer.Len(); remaining > 0 {
		w.buffer.Write(p[:min(len(p), remaining)])
	}
	return len(p), nil
}
