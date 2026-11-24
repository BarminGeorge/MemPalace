package infra_test

import (
	"testing"
	"time"

	"mempalace/internal/infra/config"
)

// Session lifetimes and env name live in the file like other non-secrets;
// env still wins for single-key overrides.
func TestSessionFileConfig(t *testing.T) {
	path := writeFile(t, `{
		"env": "dev",
		"sessionTtl": "48h",
		"sessionSliding": "12h",
		"sessionAbsolute": "240h"
	}`)
	t.Setenv("APPSETTINGS", path)

	cfg := config.Load()
	if cfg.Env != "dev" {
		t.Errorf("file env: want dev got %q", cfg.Env)
	}
	if cfg.SessionTTL != 48*time.Hour || cfg.SessionSliding != 12*time.Hour ||
		cfg.SessionAbsolute != 240*time.Hour {
		t.Errorf("file session lifetimes: got %v/%v/%v",
			cfg.SessionTTL, cfg.SessionSliding, cfg.SessionAbsolute)
	}
}

func TestSessionEnvBeatsFile(t *testing.T) {
	path := writeFile(t, `{"sessionTtl": "168h"}`)
	t.Setenv("APPSETTINGS", path)
	t.Setenv("SESSION_TTL", "24h")

	if cfg := config.Load(); cfg.SessionTTL != 24*time.Hour {
		t.Errorf("env must beat file for sessionTtl, got %v", cfg.SessionTTL)
	}
}

// 12-factor F8/F9: disposability settings via env only,
// defaults: 10s drain, janitor enabled (leader-only via false on replicas).
func TestOpsDefaults(t *testing.T) {
	isolate(t)
	cfg := config.Load()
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

	cfg := config.Load()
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

	cfg := config.Load()
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("bad shutdown timeout must fall back to 10s, got %v", cfg.ShutdownTimeout)
	}
	if !cfg.JanitorEnabled {
		t.Errorf("bad janitor flag must fall back to enabled")
	}
}

// Telemetry is opt-in: no endpoint means the tracer stays a no-op.
func TestTelemetryDefaultsAndEnv(t *testing.T) {
	isolate(t)
	cfg := config.Load()
	if cfg.OTLPEndpoint != "" || cfg.OTLPInsecure || cfg.OTELDisabled {
		t.Errorf("telemetry must default to disabled, got %+v", cfg)
	}

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://alloy.monitoring.svc.cluster.local:4318")
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")
	t.Setenv("OTEL_SDK_DISABLED", "true")

	cfg = config.Load()
	if cfg.OTLPEndpoint != "http://alloy.monitoring.svc.cluster.local:4318" {
		t.Errorf("otlp endpoint: got %q", cfg.OTLPEndpoint)
	}
	if !cfg.OTLPInsecure {
		t.Error("otlp insecure: want true")
	}
	if !cfg.OTELDisabled {
		t.Error("otel disabled: want true")
	}
}

// Metrics use a dedicated listener and must not collide with the public port.
func TestMetricsPortDefaultAndEnv(t *testing.T) {
	isolate(t)
	t.Setenv("METRICS_PORT", "")
	if cfg := config.Load(); cfg.MetricsPort != "9090" {
		t.Errorf("default metrics port: want 9090 got %q", cfg.MetricsPort)
	}

	t.Setenv("METRICS_PORT", "9191")
	if cfg := config.Load(); cfg.MetricsPort != "9191" {
		t.Errorf("env metrics port: want 9191 got %q", cfg.MetricsPort)
	}
}
