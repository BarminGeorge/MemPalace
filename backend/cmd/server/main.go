// Server wires config, PostgreSQL stores, services, and the HTTP router
// into a single deployable. It serves the API and static UI by default,
// or applies DDL once via the `migrate` subcommand. All state lives in
// PostgreSQL; the process itself is stateless (12-factor F4/F6/F10).
//
// DDL never runs on serve: `migrate` is a one-off process with the same
// image and env, and the >=32-byte SESSION_SECRET is checked only in serve
// because migrate never touches cookies. A missing DATABASE_URL aborts
// startup. Migrations run with a 30s statement timeout, trying the working
// directory first and the repo layout second. On SIGINT/SIGTERM in-flight
// requests drain within ShutdownTimeout and the same context stops the
// janitor. The version string is baked in at build time via ldflags, "dev"
// outside Docker.
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"mempalace/internal/api"
	"mempalace/internal/infra"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/infra/postgres"
	"mempalace/internal/service"
)

var version = "dev"

func main() {
	gin.SetMode(gin.ReleaseMode)
	logger := newLogger()

	cfg, warnings := infra.LoadWithWarnings()
	logger.Info("config loaded", "source", cfg.Source)
	for _, warning := range warnings {
		logger.Warn("config warning", "detail", warning)
	}
	if err := validateRuntime(cfg); err != nil {
		logger.Error("invalid runtime config", "err", err)
		os.Exit(1)
	}
	switch subcommand(os.Args) {
	case "migrate":
		os.Exit(runMigrate(context.Background(), cfg, logger))
	case "usage":
		logger.Error("usage: server [serve|migrate]")
		os.Exit(2)
	}
	os.Exit(runServe(cfg, logger))
}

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
	return nil
}

func subcommand(args []string) string {
	if len(args) < 2 {
		return "serve"
	}
	switch args[1] {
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

func runMigrate(ctx context.Context, cfg infra.Config, logger *slog.Logger) int {
	pool, err := openPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		return 1
	}
	defer pool.Close()
	if err := runMigrations(ctx, pool, cfg.MigrationsDir); err != nil {
		logger.Error("migrations failed", "err", err)
		return 1
	}
	logger.Info("migrations applied")
	return 0
}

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

func runServe(cfg infra.Config, logger *slog.Logger) int {
	if len(cfg.SessionSecret) < 32 {
		logger.Error("SESSION_SECRET must be at least 32 bytes")
		return 1
	}
	ctx := context.Background()
	pool, err := openPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		return 1
	}
	defer pool.Close()
	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	roundRepo := postgres.New(pool, cfg.RoundTTL)
	infra.StartJanitor(sigCtx, pool, cfg.RoundTTL, cfg.CleanupInterval, logger, cfg.JanitorEnabled)
	logger.Info("using postgres store")

	providers := buildProviders(ctx, cfg, logger)
	svc := service.New(roundRepo, infra.CryptoRand{}, infra.UUIDv7Gen{}, cfg.Limits)
	authSvc := service.NewAuth(postgres.NewUser(pool), postgres.NewSession(pool), infra.UUIDv7Gen{}, sessionTTL(cfg))

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      buildMux(cfg, svc, authSvc, providers, func() bool { return roundRepo.Ping(ctx) == nil }),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
	go awaitShutdown(server, sigCtx, cfg.ShutdownTimeout, logger)
	logger.Info("listening", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "err", err)
		return 1
	}
	return 0
}

func sessionTTL(cfg infra.Config) service.SessionTTL {
	return service.SessionTTL{TTL: cfg.SessionTTL, Sliding: cfg.SessionSliding, Absolute: cfg.SessionAbsolute}
}

func buildMux(cfg infra.Config, svc *service.Service, authSvc *service.AuthService, providers *oauth.Providers, checkHealth func() bool) http.Handler {
	return api.NewMux(api.Deps{
		Rounds: svc, Auth: authSvc, Providers: providers,
		AuthCfg:    api.AuthConfig{BaseURL: cfg.OAuthBaseURL, Env: cfg.Env},
		SessionTTL: cfg.SessionTTL, CheckHealth: checkHealth, WebDir: cfg.WebDir,
		Limits: cfg.Limits, AuthProviders: cfg.AuthProviders(), Version: version,
	})
}

func awaitShutdown(server *http.Server, sigCtx context.Context, timeout time.Duration, logger *slog.Logger) {
	<-sigCtx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := server.Shutdown(shutCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
}
