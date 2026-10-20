package app

import (
	"testing"

	"mempalace/internal/infra/config"
)

// 12-factor F4/F6/F10: stateless process, state only in PG.
// Empty DATABASE_URL fails fast with a clear error (memory store
// is a test-only adapter in tests/, app never selects it).
func TestValidateRuntimeRequiresDatabaseURL(t *testing.T) {
	cfg := config.Config{DatabaseURL: ""}
	if err := validateRuntime(cfg); err == nil {
		t.Fatal("empty DATABASE_URL must not start the server")
	}
	cfg.DatabaseURL = "postgres://mempalace:mempalace@localhost:5432/mempalace?sslmode=disable"
	cfg.MetricsPort = "9090"
	if err := validateRuntime(cfg); err != nil {
		t.Fatalf("set DATABASE_URL must start, got %v", err)
	}
}

// Two listeners cannot share a port; fail with a config error, not EADDRINUSE.
func TestValidateRuntimeRejectsMetricsPortCollision(t *testing.T) {
	cfg := config.Config{
		DatabaseURL: "postgres://localhost/mempalace",
		Port:        "8080",
		MetricsPort: "8080",
	}
	if err := validateRuntime(cfg); err == nil {
		t.Fatal("same PORT and METRICS_PORT must not start")
	}
}

// 12-factor F12: migrations are a one-off process with the same image:
// `server migrate`, default is serve without DDL.
func TestCommandDefaultsToServe(t *testing.T) {
	if got := command(nil); got != "serve" {
		t.Errorf("no args: want serve got %q", got)
	}
	if got := command([]string{"migrate"}); got != "migrate" {
		t.Errorf("migrate arg: want migrate got %q", got)
	}
	if got := command([]string{"bogus"}); got != "usage" {
		t.Errorf("unknown arg: want usage got %q", got)
	}
}
