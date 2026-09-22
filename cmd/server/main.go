package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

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
		if err := runMigrations(ctx, pool); err != nil {
			logger.Error("migrations failed", "err", err)
			os.Exit(1)
		}
		repo := postgres.New(pool, cfg.RoundTTL)
		store = repo
		checkHealth = func() bool { return repo.Ping(ctx) == nil }
		infra.StartJanitor(ctx, pool, cfg.RoundTTL, logger)
		logger.Info("using postgres store")
	} else {
		logger.Info("DATABASE_URL empty: using in-memory store")
		store = infra.NewMemoryStore(cfg.RoundTTL)
	}

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      api.NewMux(service.New(store, infra.CryptoRand{}, infra.UUIDv7Gen{}), checkHealth, cfg.WebDir),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	logger.Info("listening", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	for _, path := range []string{"migrations/0001_rounds.sql", "../../migrations/0001_rounds.sql"} {
		sql, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		_, err = pool.Exec(ctx, string(sql))
		return err
	}
	return os.ErrNotExist
}
