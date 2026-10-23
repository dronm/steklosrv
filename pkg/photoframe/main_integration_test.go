package photoframe

import (
	"context"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/dronm/steklomarket/pkg/photocompose"
)

func TestFramedMainPhotoKeepsSubjectSizeAndPosition(t *testing.T) {
	tool := imageTool(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("Python is not installed")
	}
	scripts, err := filepath.Abs("../../scripts/vehicle_group_photos")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(scripts, "render.py")); err != nil {
		t.Skip("main renderer scripts are unavailable")
	}
	source := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 400; x++ {
			source.Set(x, y, color.RGBA{R: 230, A: 255})
		}
	}
	template := image.NewRGBA(image.Rect(0, 0, 1200, 1600))
	for y := 0; y < 1600; y++ {
		for x := 0; x < 1200; x++ {
			template.Set(x, y, color.RGBA{B: 80, A: 255})
		}
	}
	sourcePath, templatePath := sourcePNG(t, source), sourcePNG(t, template)
	renderer, err := photocompose.New(photocompose.Config{ScriptsDir: scripts, MagickPath: tool, Timeout: 20 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name        string
		framing     Framing
		minX, width int
	}{
		{"full-width", Default("contain"), 100, 1000},
		{"shrink-and-pan", Framing{Mode: "contain", Zoom: 0.5, OffsetX: 0.2}, 550, 500},
	} {
		t.Run(test.name, func(t *testing.T) {
			// These are the actual bundled main-layout.json subject dimensions.
			frame, err := Frame(context.Background(), sourcePath, Format{Width: 1000, Height: 630, Background: "#FFFFFF"}, test.framing, tool, 10*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			framedPath := filepath.Join(t.TempDir(), "framed.webp")
			if err := os.WriteFile(framedPath, frame.Data, 0o600); err != nil {
				t.Fatal(err)
			}
			result, err := renderer.Render(context.Background(), photocompose.Request{Mode: "main", SourcePath: framedPath, TemplatePath: templatePath, Texts: []string{"", "", "", "", ""}, PreserveFraming: true})
			if err != nil {
				t.Fatal(err)
			}
			if result.Width != 1200 || result.Height != 1600 {
				t.Fatalf("main output dimensions: %dx%d", result.Width, result.Height)
			}
			data := pixels(t, tool, &Result{Data: result.Data, Width: result.Width, Height: result.Height})
			minX, maxX := result.Width, -1
			for y := 445; y < 1075; y++ {
				for x := 0; x < result.Width; x++ {
					p := data[(y*result.Width+x)*3:][:3]
					if p[0] > 160 && p[1] < 60 && p[2] < 60 {
						if x < minX {
							minX = x
						}
						if x > maxX {
							maxX = x
						}
					}
				}
			}
			if abs(minX-test.minX) > 3 || abs((maxX-minX+1)-test.width) > 5 {
				t.Fatalf("framing was resized or recentered: x=%d width=%d, want x=%d width=%d", minX, maxX-minX+1, test.minX, test.width)
			}
		})
	}
}

func abs(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
