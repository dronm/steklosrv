package config

import (
	"encoding/json"
	"testing"
)

func TestPhotoOutputConfiguration(t *testing.T) {
	cfg := defaultConfig().ProductImages.VehicleGroupPhotos
	if cfg.Output.Width != 1200 || cfg.Output.Height != 1600 || cfg.Output.Background != "#FFFFFF" {
		t.Fatalf("unexpected canvas defaults: %+v", cfg.Output)
	}
	if err := json.Unmarshal([]byte(`{"output":{"width":900,"height":1200,"background":"#f0f0f0"}}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Output.Width != 900 || cfg.Output.Height != 1200 || cfg.Output.Validate() != nil {
		t.Fatalf("output override lost: %+v", cfg.Output)
	}
	for _, invalid := range []VehicleGroupPhotoOutputConfig{
		{Width: -1, Height: 1600, Background: "#FFFFFF"},
		{Width: 0, Height: 1600, Background: "#FFFFFF"},
		{Width: 6001, Height: 1600, Background: "#FFFFFF"},
		{Width: 1200, Height: 1600, Background: "white"},
		{Width: 1200, Height: 1600, Background: "#GGGGGG"},
	} {
		if invalid.Validate() == nil {
			t.Fatalf("invalid output accepted: %+v", invalid)
		}
	}
	if (VehicleGroupPhotoOutputConfig{}).WithDefaults().Width != 1200 {
		t.Fatal("legacy configurations need a default canvas")
	}
}
