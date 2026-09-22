package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/api"
	"mempalace/internal/infra"
	"mempalace/internal/infra/postgres"
	"mempalace/internal/service"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(log)

	cfg := infra.Load()
	ctx := context.Background()

	var store service.RoundStore
	var pool *pgxpool.Pool
	healthy := func() bool { return true }

	if cfg.DatabaseURL != "" {
		var err error
		pool, err = pgxpool.New(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Error("db connect failed", "err", err)
			os.Exit(1)
		}
		defer pool.Close()
		if err := runMigrations(ctx, pool); err != nil {
			log.Error("migrations failed", "err", err)
			os.Exit(1)
		}
		repo := postgres.New(pool, cfg.RoundTTL)
		store = repo
		healthy = func() bool { return repo.Ping(ctx) == nil }
		infra.StartJanitor(ctx, pool, cfg.RoundTTL, log)
		log.Info("using postgres store")
	} else {
		log.Info("DATABASE_URL empty: using in-memory store")
		store = infra.NewMemoryStore(cfg.RoundTTL)
	}

	svc := service.New(store, infra.CryptoRand{}, infra.UUIDv7Gen{})
	handler := api.NewMux(svc, healthy, cfg.WebDir)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	log.Info("listening", "port", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("server failed", "err", err)
		os.Exit(1)
	}
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	// 0001 only — 0002 is a v2 placeholder and must NOT be applied.
	sql, err := os.ReadFile("migrations/0001_rounds.sql")
	if err != nil {
		// Docker WORKDIR is /app where migrations/ is copied; fallback for `go run ./cmd/server`.
		sql, err = os.ReadFile("../../migrations/0001_rounds.sql")
		if err != nil {
			return err
		}
	}
	_, err = pool.Exec(ctx, string(sql))
	return err
}
