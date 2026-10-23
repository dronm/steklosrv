package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/dronm/steklomarket/internal/config"
	"github.com/dronm/steklomarket/pkg/photoframe"
)

func TestPhotoFramingSettingsPreserveDependencies(t *testing.T) {
	input := VehicleGroupEditablePhotoInput{Settings: json.RawMessage(`{"labels":["Camera"],"option_dependency":{"signature":"keep"}}`)}
	frame := photoframe.Framing{Mode: "crop", Zoom: 1.2, OffsetX: 0.25, OffsetY: -0.1}
	format := photoframe.Format{Width: 1200, Height: 1600, Background: "#FFFFFF"}
	if err := framedPhotoSettings(&input, frame, format, format, []string{"original"}, []string{"/original.png"}); err != nil {
		t.Fatal(err)
	}
	var settings map[string]json.RawMessage
	if err := json.Unmarshal(input.Settings, &settings); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"labels", "option_dependency", "framing", "output_format", "original_media_asset_ids", "original_image_urls", "source_frame_format"} {
		if len(settings[key]) == 0 {
			t.Fatalf("lost setting %s", key)
		}
	}
	if sourceFraming(nil, false).Mode != "crop" || sourceFraming(nil, true).Mode != "contain" {
		t.Fatal("origin defaults changed")
	}
	if sourceFraming(&frame, true) != frame {
		t.Fatal("explicit framing was replaced by origin default")
	}
}

func TestMainPhotoFramingUsesLayoutSubjectDimensions(t *testing.T) {
	directory := t.TempDir()
	filename := filepath.Join(directory, "main-layout.json")
	if err := os.WriteFile(filename, []byte(`{"version":1,"canvas":{"width":1200,"height":1600},"subject":{"x":100,"y":445,"width":1000,"height":630}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	service := &VehicleGroupPhotoService{ImagesConfig: config.ProductImagesConfig{VehicleGroupPhotos: config.VehicleGroupPhotosConfig{PhotoRendering: config.VehicleGroupPhotoRenderingConfig{ScriptsDir: directory}}}}
	format, err := service.sourcePhotoFormat("main")
	if err != nil || format.Width != 1000 || format.Height != 630 {
		t.Fatalf("main source was padded to full portrait canvas: %+v err=%v", format, err)
	}
	ordinary, err := service.sourcePhotoFormat("customer")
	if err != nil || ordinary.Width != 1200 || ordinary.Height != 1600 {
		t.Fatalf("ordinary photo canvas changed: %+v err=%v", ordinary, err)
	}
	if err := os.WriteFile(filename, []byte(`{"version":1,"canvas":{"width":1200,"height":1600},"subject":{"x":100,"y":445,"width":1300,"height":630}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := service.sourcePhotoFormat("main"); err == nil {
		t.Fatal("accepted subject outside main canvas")
	}
	if err := os.Remove(filename); err != nil {
		t.Fatal(err)
	}
	if _, err := service.sourcePhotoFormat("main"); err == nil {
		t.Fatal("missing main layout should prevent ambiguous framing")
	}
	if _, err := service.sourcePhotoFormat("customer"); err != nil {
		t.Fatal("missing main layout blocks unrelated photo")
	}
}
