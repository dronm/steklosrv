// Package photocompose runs local, deterministic photo composition without
// dependencies on application services, storage, or configuration packages.
package photocompose

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const MaxFileBytes int64 = 24 << 20

const maxPixels = 40_000_000

type Config struct {
	PythonPath string
	ScriptsDir string
	MagickPath string
	Timeout    time.Duration
	TempDir    string
}

type Request struct {
	Mode         string
	SourcePaths  []string
	Labels       []string
	SourcePath   string
	TemplatePath string
	Texts        []string
	LayoutPath   string
	// PreserveFraming keeps the framed source canvas while retaining background masking.
	PreserveFraming bool
}

type Result struct {
	Data   []byte
	Width  int
	Height int
}

type Renderer struct{ config Config }

// RenderError carries a stable script error code for application localization.
// Message and Cause are diagnostics for server logs, not user-facing text.
type RenderError struct {
	Code    string
	Message string
	Cause   error
}

func (e *RenderError) Error() string {
	return fmt.Sprintf("photo composition failed (%s): %v: %s", e.Code, e.Cause, e.Message)
}

func (e *RenderError) Unwrap() error { return e.Cause }

func scriptRenderError(cause error, output string) *RenderError {
	result := &RenderError{Code: "RENDER_FAILED", Message: strings.TrimSpace(output), Cause: cause}
	var execError *exec.Error
	var pathError *os.PathError
	if errors.As(cause, &execError) || errors.As(cause, &pathError) {
		result.Code = "RENDER_UNAVAILABLE"
	}
	for _, line := range strings.Split(output, "\n") {
		const marker = "STEKLO_RENDER_ERROR "
		if !strings.HasPrefix(line, marker) {
			continue
		}
		var diagnostic struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, marker)), &diagnostic); err == nil && diagnostic.Code != "" {
			result.Code, result.Message = diagnostic.Code, diagnostic.Message
		}
	}
	return result
}

func New(config Config) (*Renderer, error) {
	if config.PythonPath == "" {
		config.PythonPath = "python3"
	}
	if config.ScriptsDir == "" {
		config.ScriptsDir = "scripts/vehicle_group_photos"
	}
	if config.Timeout == 0 {
		config.Timeout = 120 * time.Second
	}
	if config.Timeout < 0 {
		return nil, fmt.Errorf("composition timeout must be positive")
	}
	return &Renderer{config: config}, nil
}

// Render accepts trusted local source/template paths. Callers should snapshot
// mutable storage before calling and verify its provenance when publishing.
func (r *Renderer) Render(ctx context.Context, request Request) (*Result, error) {
	if request.Mode != "main" && request.Mode != "frame" && request.Mode != "equipment" && request.Mode != "catalog" && request.Mode != "options" {
		return nil, fmt.Errorf("unknown composition mode")
	}
	if request.Mode == "main" && len(request.Texts) != 5 {
		return nil, fmt.Errorf("main composition requires five text fields")
	}
	if request.Mode == "catalog" && len(request.Texts) != 3 {
		return nil, fmt.Errorf("catalog composition requires three text fields")
	}
	inputs := []string{request.SourcePath}
	if request.Mode == "equipment" {
		if len(request.SourcePaths) < 1 || len(request.SourcePaths) > 4 {
			return nil, fmt.Errorf("equipment composition requires one to four sources")
		}
		inputs = request.SourcePaths
	} else if (request.Mode == "main" || request.Mode == "frame") && request.TemplatePath == "" {
		return nil, fmt.Errorf("composition requires a template")
	}
	if request.TemplatePath != "" {
		inputs = append(inputs, request.TemplatePath)
	}
	for _, filename := range inputs {
		info, err := os.Stat(filename)
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("composition input is not an available local file")
		}
		if info.Size() <= 0 || info.Size() > MaxFileBytes {
			return nil, fmt.Errorf("composition input exceeds the file limit")
		}
	}
	work, err := os.MkdirTemp(r.config.TempDir, "steklo-compose-*")
	if err != nil {
		return nil, fmt.Errorf("create composition directory: %w", err)
	}
	defer os.RemoveAll(work)
	output := filepath.Join(work, "out.webp")
	args := []string{filepath.Join(r.config.ScriptsDir, "render.py"), "--mode", request.Mode, "--source", request.SourcePath, "--output", output}
	if request.Mode == "main" && request.PreserveFraming {
		args = append(args, "--preserve-framing")
	}
	if request.TemplatePath != "" {
		args = append(args, "--template", request.TemplatePath)
	}
	if request.Mode == "equipment" {
		args = args[:1]
		args = append(args, "--mode", "equipment", "--output", output)
		for _, filename := range request.SourcePaths {
			args = append(args, "--source", filename)
		}
		if request.TemplatePath != "" {
			args = append(args, "--template", request.TemplatePath)
		}
	}
	if request.Mode == "main" || request.Mode == "catalog" || request.Mode == "equipment" || request.Mode == "options" {
		values := request.Texts
		if request.Mode == "equipment" || request.Mode == "options" {
			values = request.Labels
		}
		if values == nil {
			values = []string{}
		}
		data, err := json.Marshal(values)
		if err != nil {
			return nil, err
		}
		texts := filepath.Join(work, "texts.json")
		if err := os.WriteFile(texts, data, 0o600); err != nil {
			return nil, err
		}
		args = append(args, "--texts", texts)
	}
	if request.LayoutPath != "" {
		args = append(args, "--layout", request.LayoutPath)
	}
	if r.config.MagickPath != "" {
		args = append(args, "--magick", r.config.MagickPath)
	}
	ctx, cancel := context.WithTimeout(ctx, r.config.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.config.PythonPath, args...)
	cmd.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1", "PYTHONUNBUFFERED=1")
	cmd.WaitDelay = 2 * time.Second
	configureProcess(cmd)
	logs := &boundedLog{limit: 4096}
	cmd.Stdout, cmd.Stderr = logs, logs
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("photo composition interrupted: %w", ctx.Err())
		}
		return nil, scriptRenderError(err, logs.String())
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	info, err := os.Lstat(output)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > MaxFileBytes {
		return nil, fmt.Errorf("composition did not produce a bounded WebP file")
	}
	file, err := os.Open(output)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > MaxFileBytes {
		return nil, fmt.Errorf("composition output is too large")
	}
	width, height, err := WebPSize(data)
	if err != nil {
		return nil, fmt.Errorf("invalid composition output: %w", err)
	}
	if request.Mode == "main" && (width != 1200 || height != 1600) {
		return nil, fmt.Errorf("main composition must produce 1200 by 1600 pixels")
	}
	return &Result{Data: data, Width: width, Height: height}, nil
}

type boundedLog struct {
	buffer bytes.Buffer
	limit  int
}

func (b *boundedLog) String() string { return b.buffer.String() }

func (b *boundedLog) Write(data []byte) (int, error) {
	original := len(data)
	remaining := b.limit - b.buffer.Len()
	if remaining > 0 {
		if len(data) > remaining {
			data = data[:remaining]
		}
		_, _ = b.buffer.Write(data)
	}
	return original, nil
}

// WebPSize validates the RIFF container and dimensions from a WebP image chunk.
// This avoids importing image decoders solely to inspect a generated file.
func WebPSize(data []byte) (int, int, error) {
	if len(data) < 20 || !bytes.Equal(data[:4], []byte("RIFF")) || !bytes.Equal(data[8:12], []byte("WEBP")) || uint64(binary.LittleEndian.Uint32(data[4:8]))+8 != uint64(len(data)) {
		return 0, 0, errors.New("not a complete WebP container")
	}
	width, height := 0, 0
	hasImage := false
	for offset := 12; offset < len(data); {
		if offset+8 > len(data) {
			return 0, 0, errors.New("truncated WebP chunk")
		}
		size := uint64(binary.LittleEndian.Uint32(data[offset+4 : offset+8]))
		end := uint64(offset) + 8 + size
		if end > uint64(len(data)) {
			return 0, 0, errors.New("truncated WebP payload")
		}
		chunk := data[offset+8 : int(end)]
		switch string(data[offset : offset+4]) {
		case "VP8X":
			if len(chunk) != 10 || chunk[0]&2 != 0 {
				return 0, 0, errors.New("invalid or animated WebP output")
			}
			width, height = 1+int(chunk[4])+int(chunk[5])<<8+int(chunk[6])<<16, 1+int(chunk[7])+int(chunk[8])<<8+int(chunk[9])<<16
		case "VP8 ":
			if len(chunk) < 10 || chunk[0]&1 != 0 || !bytes.Equal(chunk[3:6], []byte{0x9d, 0x01, 0x2a}) {
				return 0, 0, errors.New("invalid WebP VP8 image")
			}
			w, h := int(binary.LittleEndian.Uint16(chunk[6:8])&0x3fff), int(binary.LittleEndian.Uint16(chunk[8:10])&0x3fff)
			if width == 0 {
				width, height = w, h
			} else if width != w || height != h {
				return 0, 0, errors.New("inconsistent WebP dimensions")
			}
			hasImage = true
		case "VP8L":
			if len(chunk) < 5 || chunk[0] != 0x2f {
				return 0, 0, errors.New("invalid WebP lossless image")
			}
			bits := binary.LittleEndian.Uint32(chunk[1:5])
			if bits>>29 != 0 {
				return 0, 0, errors.New("unsupported WebP lossless version")
			}
			w, h := int(bits&0x3fff)+1, int((bits>>14)&0x3fff)+1
			if width == 0 {
				width, height = w, h
			} else if width != w || height != h {
				return 0, 0, errors.New("inconsistent WebP dimensions")
			}
			hasImage = true
		case "ANIM", "ANMF":
			return 0, 0, errors.New("animated WebP is not a generated photo")
		}
		offset = int(end + size%2)
		if offset > len(data) {
			return 0, 0, errors.New("missing WebP chunk padding")
		}
	}
	if !hasImage || width <= 0 || height <= 0 || int64(width)*int64(height) > maxPixels {
		return 0, 0, errors.New("missing or oversized WebP image")
	}
	return width, height, nil
}
