package infra_test

import (
	"testing"
	"time"

	"mempalace/internal/infra/config"
)

// Bad file content must come back as warnings for the caller to log,
// never printed to stderr by the infra layer itself.
func TestLoadWithWarningsCollectsBadFile(t *testing.T) {
	path := writeFile(t, `{"roundTtl": "not-a-duration",`)
	t.Setenv("APPSETTINGS", path)

	_, warnings := config.LoadWithWarnings()
	if len(warnings) == 0 {
		t.Fatal("want warnings for unreadable config, got none")
	}
}

func TestLoadWithWarningsBadDurationFallsBack(t *testing.T) {
	path := writeFile(t, `{"roundTtl": "bogus"}`)
	t.Setenv("APPSETTINGS", path)

	cfg, warnings := config.LoadWithWarnings()
	if len(warnings) == 0 {
		t.Fatal("want warnings for bad duration, got none")
	}
	if cfg.RoundTTL != time.Hour {
		t.Errorf("roundTtl fallback: want 1h, got %v", cfg.RoundTTL)
	}
}

func TestLoadWithWarningsCleanFile(t *testing.T) {
	path := writeFile(t, `{"port": "9090"}`)
	t.Setenv("APPSETTINGS", path)

	cfg, warnings := config.LoadWithWarnings()
	if len(warnings) != 0 {
		t.Fatalf("want no warnings, got %v", warnings)
	}
	if cfg.Port != "9090" {
		t.Errorf("port: want 9090, got %q", cfg.Port)
	}
}
