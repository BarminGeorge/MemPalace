package app

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/infra/config"
)

var migrationFiles = []string{"0001_rounds.sql", "0002_users.sql", "0003_sessions_rounds_owner.sql"}

func runMigrate(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	pool, err := openPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		return err
	}
	defer pool.Close()
	if err := runMigrations(ctx, pool, cfg.MigrationsDir); err != nil {
		logger.Error("migrations failed", "err", err)
		return err
	}
	logger.Info("migrations applied")
	return nil
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	bases := []string{dir, filepath.Join("..", "..", dir)}
	for _, file := range migrationFiles {
		applied := false
		var lastErr error
		for _, base := range bases {
			sql, err := os.ReadFile(filepath.Join(base, file)) //nolint:gosec // filenames come from a fixed migration list
			if err != nil {
				lastErr = err
				continue
			}
			ctxTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
			_, err = pool.Exec(ctxTimeout, string(sql))
			cancel()
			if err != nil {
				return err
			}
			applied = true
			break
		}
		if !applied {
			return lastErr
		}
	}
	return nil
}
