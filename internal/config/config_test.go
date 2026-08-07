package config

import "testing"

func TestDefaultConfigSetsDiscontinuedWorkerCount(t *testing.T) {
	t.Parallel()

	cfg := defaultConfig()
	if cfg.AGC.DiscontinuedWorkerCount != 5 {
		t.Fatalf(
			"default discontinued worker count = %d, want 5",
			cfg.AGC.DiscontinuedWorkerCount,
		)
	}
}
