package app

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"

	"mempalace/internal/infra"
)

func newLogger() *slog.Logger {
	return newLoggerTo(os.Stdout)
}

func newLoggerTo(w io.Writer) *slog.Logger {
	logger := slog.New(infra.JSONHandler(w)).With("service.name", infra.ServiceName)
	slog.SetDefault(logger)
	return logger
}

func validateRuntime(cfg infra.Config) error {
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return errors.New("DATABASE_URL is required (local PG: docker compose -f deploy/docker-compose.yml up --build)")
	}
	if cfg.MetricsPort == cfg.Port {
		return errors.New("METRICS_PORT must differ from PORT")
	}
	return nil
}
