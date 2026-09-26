package infra_test

import (
	"testing"
	"time"

	"mempalace/internal/infra"
)

// 12-factor Ф8/Ф9: disposability-настройки — только env (прецедент SESSION_*),
// дефолты: drain 10s, janitor включён (leader-only через false на репликах).
func TestOpsDefaults(t *testing.T) {
	isolate(t)
	cfg := infra.Load()
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("default shutdown timeout: want 10s got %v", cfg.ShutdownTimeout)
	}
	if !cfg.JanitorEnabled {
		t.Errorf("default janitor: want enabled")
	}
}

func TestOpsEnv(t *testing.T) {
	isolate(t)
	t.Setenv("SHUTDOWN_TIMEOUT", "25s")
	t.Setenv("JANITOR_ENABLED", "false")

	cfg := infra.Load()
	if cfg.ShutdownTimeout != 25*time.Second {
		t.Errorf("env shutdown timeout: want 25s got %v", cfg.ShutdownTimeout)
	}
	if cfg.JanitorEnabled {
		t.Errorf("env janitor: want disabled")
	}
}

func TestOpsBadEnvFallsBack(t *testing.T) {
	isolate(t)
	t.Setenv("SHUTDOWN_TIMEOUT", "bogus")
	t.Setenv("JANITOR_ENABLED", "maybe")

	cfg := infra.Load()
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("bad shutdown timeout must fall back to 10s, got %v", cfg.ShutdownTimeout)
	}
	if !cfg.JanitorEnabled {
		t.Errorf("bad janitor flag must fall back to enabled")
	}
}
