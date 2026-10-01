package config

import (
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
