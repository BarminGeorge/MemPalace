package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/api"
	"mempalace/internal/infra"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/infra/postgres"
	"mempalace/internal/service"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := infra.Load()
	logger.Info("config loaded", "source", cfg.Source)
	if len(cfg.SessionSecret) < 32 {
		logger.Error("SESSION_SECRET must be at least 32 bytes")
		os.Exit(1)
	}
	ctx := context.Background()

	sessionTTL := service.SessionTTL{TTL: cfg.SessionTTL, Sliding: cfg.SessionSliding, Absolute: cfg.SessionAbsolute}

	var roundStore service.RoundStore
	var userStore service.UserStore
	var sessionStore service.SessionStore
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
		roundRepo := postgres.New(pool, cfg.RoundTTL)
		roundStore = roundRepo
		userStore = postgres.NewUser(pool)
		sessionStore = postgres.NewSession(pool)
		checkHealth = func() bool { return roundRepo.Ping(ctx) == nil }
		infra.StartJanitor(ctx, pool, cfg.RoundTTL, cfg.CleanupInterval, logger)
		logger.Info("using postgres store")
	} else {
		logger.Info("DATABASE_URL empty: using in-memory store")
		mem := infra.NewMemoryStore(cfg.RoundTTL)
		roundStore = mem
		userStore = mem
		sessionStore = mem
	}

	providers := buildProviders(ctx, cfg, logger)
	svc := service.New(roundStore, infra.CryptoRand{}, infra.UUIDv7Gen{}, cfg.Limits)
	authSvc := service.NewAuth(userStore, sessionStore, infra.UUIDv7Gen{}, sessionTTL)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      api.NewMux(svc, authSvc, providers, api.AuthConfig{BaseURL: cfg.OAuthBaseURL, Env: cfg.Env}, cfg.SessionTTL, checkHealth, cfg.WebDir, cfg.Limits, cfg.AuthProviders()),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
	logger.Info("listening", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "err", err)
		os.Exit(1)
	}
}

// buildProviders wires enabled upstreams. Discovery/network failures only
// disable that provider (warn), never crash the server.
func buildProviders(ctx context.Context, cfg infra.Config, logger *slog.Logger) *oauth.Providers {
	providers := &oauth.Providers{Pending: oauth.NewPending()}
	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		redirect := cfg.OAuthBaseURL + "/api/auth/callback/google"
		google, err := oauth.NewGoogle(ctx, cfg.GoogleClientID, cfg.GoogleClientSecret, redirect)
		if err != nil {
			logger.Warn("google OIDC disabled: discovery failed", "err", err)
		} else {
			providers.Google = google
		}
	}
	if cfg.GitHubClientID != "" && cfg.GitHubClientSecret != "" {
		redirect := cfg.OAuthBaseURL + "/api/auth/callback/github"
		providers.GitHub = oauth.NewGitHub(cfg.GitHubClientID, cfg.GitHubClientSecret, redirect)
	}
	return providers
}

var migrationFiles = []string{"0001_rounds.sql", "0002_users.sql", "0003_sessions_rounds_owner.sql"}

func runMigrations(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	bases := []string{dir, filepath.Join("..", "..", dir)}
	for _, file := range migrationFiles {
		applied := false
		var lastErr error
		for _, base := range bases {
			sql, err := os.ReadFile(filepath.Join(base, file))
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
