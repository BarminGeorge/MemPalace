package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/api"
	"mempalace/internal/infra"
	"mempalace/internal/infra/postgres"
	"mempalace/internal/service"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := infra.Load()
	logger.Info("config loaded", "source", cfg.Source)
	ctx := context.Background()

	var store service.RoundStore
	var pool *pgxpool.Pool
	checkHealth := func() bool { return true }

	if cfg.DatabaseURL != "" {
		var err error
		pool, err = pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			logger.Error("db connect failed", "err", err)
			os.Exit(1)
		}
		defer pool.Close()
		if err := runMigrations(ctx, pool, cfg.MigrationsDir); err != nil {
			logger.Error("migrations failed", "err", err)
			os.Exit(1)
		}
		repo := postgres.New(pool, cfg.RoundTTL)
		store = repo
		checkHealth = func() bool { return repo.Ping(ctx) == nil }
		infra.StartJanitor(ctx, pool, cfg.RoundTTL, cfg.CleanupInterval, logger)
		logger.Info("using postgres store")
	} else {
		logger.Info("DATABASE_URL empty: using in-memory store")
		store = infra.NewMemoryStore(cfg.RoundTTL)
	}

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      api.NewMux(service.New(store, infra.CryptoRand{}, infra.UUIDv7Gen{}, cfg.Limits), checkHealth, cfg.WebDir, cfg.Limits),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
	logger.Info("listening", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	candidates := []string{
		filepath.Join(dir, "0001_rounds.sql"),
		// Dev fallback: `go run ./cmd/server` from the repo root's cmd/server dir.
		filepath.Join("..", "..", dir, "0001_rounds.sql"),
	}
	for _, path := range candidates {
		sql, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		_, err = pool.Exec(ctx, string(sql))
		return err
	}
	return os.ErrNotExist
}
