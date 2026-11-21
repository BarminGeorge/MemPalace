package app

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"

	"mempalace/internal/infra/config"
	"mempalace/internal/infra/logging"
)

func newLogger() *slog.Logger {
	return newLoggerTo(os.Stdout)
}

func newLoggerTo(w io.Writer) *slog.Logger {
	logger := slog.New(logging.JSONHandler(w)).With("service.name", logging.ServiceName)
	slog.SetDefault(logger)
	return logger
}

func withInstance(logger *slog.Logger, version, instance string) *slog.Logger {
	logger = logger.With("version", version, "instance", instance)
	slog.SetDefault(logger)
	return logger
}

func validateRuntime(cfg config.Config) error {
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return errors.New("DATABASE_URL is required (local PG: docker compose -f deploy/docker-compose.yml up --build)")
	}
	if cfg.MetricsPort == cfg.Port {
		return errors.New("METRICS_PORT must differ from PORT")
	}
	return nil
}
