package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api"
	"mempalace/internal/api/session"
	"mempalace/internal/infra/config"
	"mempalace/internal/infra/janitor"
	"mempalace/internal/infra/metrics"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/infra/postgres"
	"mempalace/internal/infra/random"
	"mempalace/internal/infra/tracing"
	authsvc "mempalace/internal/service/auth"
	roundsvc "mempalace/internal/service/rounds"
)

func runServe(ctx context.Context, cfg config.Config, version string, logger *slog.Logger) error {
	if len(cfg.SessionSecret) < 32 {
		err := errors.New("SESSION_SECRET must be at least 32 bytes")
		logger.Error(err.Error())
		return err
	}
	gin.SetMode(gin.ReleaseMode)

	pool, err := openPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		return err
	}
	defer pool.Close()

	roundRepo := postgres.New(pool)
	janitor.StartJanitor(ctx, pool, cfg.RoundTTL, cfg.CleanupInterval, logger, cfg.JanitorEnabled)
	logger.Info("using postgres store")

	providers := buildProviders(ctx, cfg, logger)
	appMetrics := metrics.New()
	svc := roundsvc.New(roundRepo, random.CryptoRand{}, random.UUIDv7Gen{}, cfg.Limits, cfg.RoundTTL, appMetrics)
	authSvc := authsvc.New(postgres.NewUser(pool), postgres.NewSession(pool), random.UUIDv7Gen{}, sessionTTL(cfg), appMetrics)
	instance := instanceName()
	logger = withInstance(logger, version, instance)
	shutdownTracing, err := tracing.Setup(ctx, tracing.Config{
		Endpoint:    cfg.OTLPEndpoint,
		Insecure:    cfg.OTLPInsecure,
		Disabled:    cfg.OTELDisabled,
		Environment: cfg.Env,
		Version:     version,
		Instance:    instance,
	})
	if err != nil {
		logger.Warn("tracing setup failed", "err", err)
	} else {
		defer func() {
			shutCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
			defer cancel()
			if err := shutdownTracing(shutCtx); err != nil {
				logger.Warn("tracing shutdown failed", "err", err)
			}
		}()
	}
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      buildMux(cfg, svc, authSvc, providers, appMetrics, version, instance, func(ctx context.Context) bool { return roundRepo.Ping(ctx) == nil }),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	metricsServer := &http.Server{
		Addr:         ":" + cfg.MetricsPort,
		Handler:      appMetrics.Handler(),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}
	listenConfig := net.ListenConfig{}
	metricsListener, err := listenConfig.Listen(ctx, "tcp", metricsServer.Addr)
	if err != nil {
		logger.Error("metrics listen failed", "port", cfg.MetricsPort, "err", err)
		return err
	}
	defer func() { _ = metricsServer.Close() }()
	go func() {
		if err := metricsServer.Serve(metricsListener); err != nil && err != http.ErrServerClosed {
			logger.Error("metrics server failed", "err", err)
		}
	}()

	go awaitShutdown(server, ctx, cfg.ShutdownTimeout, logger)        //nolint:gosec // drain deadline must outlive the cancelled signal ctx
	go awaitShutdown(metricsServer, ctx, cfg.ShutdownTimeout, logger) //nolint:gosec // drain deadline must outlive the cancelled signal ctx
	logger.Info("listening", "port", cfg.Port, "metrics_port", cfg.MetricsPort)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "err", err)
		return err
	}
	return nil
}

func sessionTTL(cfg config.Config) authsvc.SessionTTL {
	return authsvc.SessionTTL{TTL: cfg.SessionTTL, Sliding: cfg.SessionSliding, Absolute: cfg.SessionAbsolute}
}

func buildProviders(ctx context.Context, cfg config.Config, logger *slog.Logger) *oauth.Providers {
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

func buildMux(cfg config.Config, svc *roundsvc.Service, authSvc *authsvc.AuthService, providers *oauth.Providers, appMetrics api.HTTPMetrics, version, instance string, checkHealth func(context.Context) bool) http.Handler {
	return api.NewMux(api.Deps{
		Rounds: svc, Auth: authSvc, Providers: providers, Metrics: appMetrics,
		AuthCfg:    session.AuthConfig{BaseURL: cfg.OAuthBaseURL, Env: cfg.Env},
		SessionTTL: cfg.SessionTTL, CheckHealth: checkHealth, WebDir: cfg.WebDir,
		Limits: cfg.Limits, AuthProviders: cfg.AuthProviders(), Version: version, Instance: instance,
	})
}

func instanceName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "unknown"
	}
	return name
}

func awaitShutdown(server *http.Server, ctx context.Context, timeout time.Duration, logger *slog.Logger) {
	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := server.Shutdown(shutCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
}
