package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/infra/config"
)

// Run loads config and dispatches the subcommand. Errors are already logged
// with their actionable detail; the caller only maps them to an exit code.
func Run(ctx context.Context, args []string, version string) error {
	logger := newLogger()

	cfg, warnings := config.LoadWithWarnings()
	logger.Info("config loaded", "source", cfg.Source)
	for _, warning := range warnings {
		logger.Warn("config warning", "detail", warning)
	}
	if err := validateRuntime(cfg); err != nil {
		logger.Error("invalid runtime config", "err", err)
		return err
	}

	switch command(args) {
	case "migrate":
		return runMigrate(ctx, cfg, logger)
	case "serve":
		return runServe(ctx, cfg, version, logger)
	default:
		err := errors.New("usage: server [serve|migrate]")
		logger.Error(err.Error())
		return err
	}
}

func command(args []string) string {
	if len(args) < 1 {
		return "serve"
	}
	switch args[0] {
	case "serve":
		return "serve"
	case "migrate":
		return "migrate"
	default:
		return "usage"
	}
}

func openPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, databaseURL)
}
