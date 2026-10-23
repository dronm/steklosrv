package photoframe

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func imageTool(t *testing.T) string {
	t.Helper()
	for _, name := range []string{"magick", "convert"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	t.Skip("ImageMagick is not installed")
	return ""
}

func sourcePNG(t *testing.T, source image.Image) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "source.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, source); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func pixels(t *testing.T, tool string, result *Result) []byte {
	t.Helper()
	cmd := exec.Command(tool, "webp:-", "-depth", "8", "rgb:-")
	cmd.Stdin = bytes.NewReader(result.Data)
	data, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != result.Width*result.Height*3 {
		t.Fatalf("unexpected RGB output length %d", len(data))
	}
	return data
}

func isWhite(data []byte, width, x, y int) bool {
	pixel := data[(y*width+x)*3:][:3]
	return pixel[0] > 245 && pixel[1] > 245 && pixel[2] > 245
}

func TestFrameCropContainZoomAndPosition(t *testing.T) {
	tool := imageTool(t)
	source := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			c := color.RGBA{R: 240, A: 255}
			if x >= 100 {
				c = color.RGBA{B: 240, A: 255}
			}
			source.Set(x, y, c)
		}
	}
	path := sourcePNG(t, source)
	format := Format{Width: 100, Height: 100, Background: "#ffffff"}
	for _, test := range []struct {
		name        string
		framing     Framing
		topWhite    bool
		centerWhite bool
	}{
		{"contain", Default("contain"), true, false},
		{"crop", Default("crop"), false, false},
		{"shrink", Framing{Mode: "crop", Zoom: 0.5}, true, false},
		{"move_down", Framing{Mode: "contain", Zoom: 1, OffsetY: 0.5}, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := Frame(context.Background(), path, format, test.framing, tool, 10*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			if result.Width != 100 || result.Height != 100 {
				t.Fatalf("dimensions = %d x %d", result.Width, result.Height)
			}
			data := pixels(t, tool, result)
			if got := isWhite(data, 100, 50, 10); got != test.topWhite {
				t.Errorf("top background = %v, expected %v", got, test.topWhite)
			}
			if got := isWhite(data, 100, 50, 50); got != test.centerWhite {
				t.Errorf("center background = %v, expected %v", got, test.centerWhite)
			}
		})
	}
	left, err := Frame(context.Background(), path, format, Framing{Mode: "crop", Zoom: 1, OffsetX: 0.5}, tool, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	data := pixels(t, tool, left)
	pixel := data[(50*100+50)*3:][:3]
	if pixel[0] < 200 || pixel[2] > 30 {
		t.Fatalf("moving image right should show its red left half at center; got %v", pixel)
	}
}

func TestFrameAutoOrientsBeforeFitting(t *testing.T) {
	tool := imageTool(t)
	var encoded bytes.Buffer
	source := image.NewRGBA(image.Rect(0, 0, 100, 50))
	for y := 0; y < 50; y++ {
		for x := 0; x < 100; x++ {
			source.Set(x, y, color.RGBA{R: 240, A: 255})
		}
	}
	if err := jpeg.Encode(&encoded, source, nil); err != nil {
		t.Fatal(err)
	}
	// Minimal little-endian EXIF with orientation 6 (90 degrees clockwise).
	exif := []byte{'E', 'x', 'i', 'f', 0, 0, 'I', 'I', 42, 0, 8, 0, 0, 0, 1, 0, 0x12, 1, 3, 0, 1, 0, 0, 0, 6, 0, 0, 0, 0, 0, 0, 0}
	segment := []byte{0xff, 0xe1, 0, 0}
	binary.BigEndian.PutUint16(segment[2:], uint16(len(exif)+2))
	data := append([]byte{}, encoded.Bytes()[:2]...)
	data = append(data, segment...)
	data = append(data, exif...)
	data = append(data, encoded.Bytes()[2:]...)
	path := filepath.Join(t.TempDir(), "rotated.jpg")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	result, err := Frame(context.Background(), path, Format{Width: 100, Height: 100, Background: "#ffffff"}, Default("contain"), tool, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	rgb := pixels(t, tool, result)
	if !isWhite(rgb, 100, 10, 50) || isWhite(rgb, 100, 50, 10) {
		t.Fatal("oriented portrait should have side margins and fill the canvas height")
	}
}

func TestFrameRejectsInvalidSettingsAndUnsupportedImages(t *testing.T) {
	format := Format{Width: 1200, Height: 1600, Background: "#ffffff"}
	for _, framing := range []Framing{
		{Mode: "stretch", Zoom: 1}, {Mode: "crop", Zoom: 0}, {Mode: "crop", Zoom: math.NaN()}, {Mode: "contain", Zoom: 1, OffsetX: math.Inf(1)}, {Mode: "crop", Zoom: 1, OffsetY: 3},
	} {
		if err := Validate(format, framing); err == nil {
			t.Errorf("invalid framing accepted: %#v", framing)
		}
	}
	if err := Validate(Format{Width: 999999, Height: 1600, Background: "#ffffff"}, Default("crop")); err == nil {
		t.Error("oversized format accepted")
	}
	if err := Validate(Format{Width: 1200, Height: 1600, Background: "url(http://example.test)"}, Default("crop")); err == nil {
		t.Error("non-color background accepted")
	}
	path := filepath.Join(t.TempDir(), "source.svg")
	if err := os.WriteFile(path, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Frame(context.Background(), path, format, Default("crop"), "missing-image-tool", time.Second); err == nil {
		t.Error("non-raster source accepted")
	}
}

func TestFrameHonorsCancelledContext(t *testing.T) {
	tool := imageTool(t)
	path := sourcePNG(t, image.NewRGBA(image.Rect(0, 0, 10, 10)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Frame(ctx, path, Format{Width: 100, Height: 100, Background: "#ffffff"}, Default("crop"), tool, time.Second); err == nil {
		t.Fatal("cancelled framing succeeded")
	}
}
