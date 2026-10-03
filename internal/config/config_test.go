package config

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDefaultConfigSetsDiscontinuedWorkerCount(t *testing.T) {
	t.Parallel()

	cfg := defaultConfig()
	if cfg.AGC.DiscontinuedWorkerCount != 5 {
		t.Fatalf(
			"default discontinued worker count = %d, want 5",
			cfg.AGC.DiscontinuedWorkerCount,
		)
	}
	if cfg.ProductImages.RemoveWatermarks.MethodTimeout != "400s" {
		t.Fatalf("default watermark method timeout = %q, want 400s", cfg.ProductImages.RemoveWatermarks.MethodTimeout)
	}
}

func TestWatermarkMethodTimeoutUsesMethodTimeout(t *testing.T) {
	t.Parallel()
	config := ProductImageRemoveWatermarksConfig{Timeout: "300s", MethodTimeout: "330s"}
	duration, err := config.MethodTimeoutDuration()
	if err != nil || duration != 330*time.Second {
		t.Fatalf("method timeout = %s, err=%v, want 330s", duration, err)
	}
	config.MethodTimeout = "invalid"
	if _, err := config.MethodTimeoutDuration(); err == nil {
		t.Fatal("expected invalid method timeout to fail")
	}
}

func TestVehicleGroupPhotoRenderingTimeout(t *testing.T) {
	config := defaultConfig().ProductImages.VehicleGroupPhotos.PhotoRendering
	if config.PythonPath != "python3" || config.ScriptsDir != "scripts/vehicle_group_photos" {
		t.Fatalf("unexpected renderer defaults: %+v", config)
	}
	for _, raw := range []string{"", "120s"} {
		config.Timeout = raw
		duration, err := config.TimeoutDuration()
		if err != nil || duration != 120*time.Second {
			t.Fatalf("timeout=%q duration=%s err=%v", raw, duration, err)
		}
	}
	for _, raw := range []string{"invalid", "-1s", "0s"} {
		config.Timeout = raw
		if _, err := config.TimeoutDuration(); err == nil {
			t.Fatalf("accepted invalid timeout %q", raw)
		}
	}
}

func TestVehicleGroupPhotoRenderingConfigurationCompatibility(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name string
		body string
	}{
		{"legacy", `{"subgroup_rendering":{"scripts_dir":"/opt/steklo/scripts/custom","timeout":"180s","car_layout_path":"/opt/steklo/car-custom.json"}}`},
		{"current", `{"photo_rendering":{"scripts_dir":"/opt/steklo/scripts/custom","timeout":"180s","car_layout_path":"/opt/steklo/car-custom.json"}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			config := defaultConfig().ProductImages.VehicleGroupPhotos
			if err := json.Unmarshal([]byte(test.body), &config); err != nil {
				t.Fatal(err)
			}
			got := config.PhotoRendering
			if got.PythonPath != "python3" || got.ScriptsDir != "/opt/steklo/scripts/custom" || got.Timeout != "180s" || got.CarLayoutPath != "/opt/steklo/car-custom.json" {
				t.Fatalf("deployment overrides or defaults were lost: %+v", got)
			}
			encoded, err := json.Marshal(config)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(encoded), "subgroup_rendering") || !strings.Contains(string(encoded), "photo_rendering") {
				t.Fatalf("configuration should serialize only the current key: %s", encoded)
			}
		})
	}

	config := defaultConfig().ProductImages.VehicleGroupPhotos
	body := `{"photo_rendering":{"timeout":"240s"},"subgroup_rendering":{"timeout":"180s","scripts_dir":"/opt/steklo/custom"},"comparison_code":"custom_comparison"}`
	if err := json.Unmarshal([]byte(body), &config); err != nil {
		t.Fatal(err)
	}
	if config.PhotoRendering.Timeout != "240s" || config.PhotoRendering.ScriptsDir != "/opt/steklo/custom" || config.ComparisonCode != "custom_comparison" {
		t.Fatalf("current fields should override legacy fields while preserving other settings: %+v", config)
	}

	for _, body := range []string{`{"subgroup_rendering":{"timeout":120}}`, `{"photo_rendering":{"timeout":120}}`} {
		if err := json.Unmarshal([]byte(body), &config); err == nil {
			t.Fatalf("invalid rendering configuration accepted: %s", body)
		}
	}
}
