// Package api is the HTTP edge of MemPalace: route map, JSON DTO binding,
// and error-to-status mapping. Auth routes are public; rounds require a
// session. It owns no business logic and never touches storage directly.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/domain"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/service"
)

// NewMux wires the JSON API, auth, health, version, config, and static
// routes into one handler. Auth routes are public; rounds require a
// session. providers may be nil in tests without OAuth.
func NewMux(svc *service.Service, authSvc *service.AuthService, providers *oauth.Providers, authCfg AuthConfig, sessionTTL time.Duration, checkHealth func() bool, webDir string, limits domain.Limits, authProviders []string, version string) http.Handler {
	engine := gin.New()
	engine.Use(gin.Recovery(), requestLogger())
	// Behind Caddy the peer is the proxy, not the browser: trust loopback +
	// RFC1918 so ClientIP() follows X-Forwarded-For from our own edge.
	// An outside RemoteAddr never matches, so spoofed XFF is ignored.
	_ = engine.SetTrustedProxies([]string{
		"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16",
	})
	limiter := newRateLimit()
	engine.GET("/api/auth/login/:provider", rateLimited(limiter), handleLogin(providers))
	engine.GET("/api/auth/callback/:provider", rateLimited(limiter), handleCallback(authSvc, providers, authCfg, sessionTTL))
	engine.GET("/api/auth/me", RequireSession(authSvc), handleMe())
	engine.POST("/api/auth/logout", RequireSession(authSvc), handleLogout(authSvc, authCfg))
	engine.POST("/api/rounds", RequireSession(authSvc), handleCreate(svc, limits))
	engine.POST("/api/rounds/:id/check", RequireSession(authSvc), handleCheck(svc))
	engine.GET("/api/config", handleConfig(limits, authProviders))
	engine.GET("/api/version", handleVersion(version))
	engine.GET("/healthz", handleHealth(checkHealth))
	engine.GET("/", serveRoot(webDir))
	engine.NoRoute(serveStatic(webDir))
	return engine
}

func requestLogger() gin.HandlerFunc {
	logger := slog.Default()
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		logger.Info("request",
			"method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status(), "ms", time.Since(start).Milliseconds())
	}
}
