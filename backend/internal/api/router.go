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

// Deps groups everything the HTTP edge needs in one parameter.
// Route registration itself lives next to the handlers:
// auth.go, handlers.go, config_handler.go, and static.go.
type Deps struct {
	Rounds    *service.Service
	Auth      *service.AuthService
	Providers *oauth.Providers
	AuthCfg   AuthConfig

	SessionTTL  time.Duration
	CheckHealth func() bool
	WebDir      string

	Limits        domain.Limits
	AuthProviders []string
	Version       string
}

// NewMux wires the JSON API, auth, health, version, config, and static
// routes into one handler. Auth routes are public; rounds require a
// session. providers may be nil in tests without OAuth.
func NewMux(d Deps) http.Handler {
	engine := gin.New()
	engine.Use(recoveryLogger(), requestLogger())
	// Behind Caddy the peer is the proxy, not the browser: trust loopback +
	// RFC1918 so ClientIP() follows X-Forwarded-For from our own edge.
	// An outside RemoteAddr never matches, so spoofed XFF is ignored.
	_ = engine.SetTrustedProxies([]string{
		"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16",
	})
	registerAuthRoutes(engine, d)
	registerRoundRoutes(engine, d)
	registerMetaRoutes(engine, d)
	registerStaticRoutes(engine, d)
	return engine
}

// skipLog reports whether path is a silent probe excluded from logs.
func skipLog(path string) bool {
	return path == "/healthz" || path == "/api/version"
}

// controllerFor names the per-controller bucket for a request; unknown
// routes fall back to static.
func controllerFor(c *gin.Context) string {
	switch c.FullPath() {
	case "/api/rounds":
		return "rounds.create"
	case "/api/rounds/:id/check":
		return "rounds.check"
	case "/api/auth/login/:provider":
		return "auth.login"
	case "/api/auth/callback/:provider":
		return "auth.callback"
	case "/api/auth/me":
		return "auth.me"
	case "/api/auth/logout":
		return "auth.logout"
	case "/api/config":
		return "config.get"
	default:
		return "static"
	}
}

// requestLogger emits one JSON line per request (2xx info, 4xx warn,
// 5xx error), carrying the controller and the acting user when a session
// is present. Sequences, tokens and OAuth codes are never logged.
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if skipLog(c.Request.URL.Path) {
			return
		}
		status := c.Writer.Status()
		attrs := []any{
			"method", c.Request.Method, "path", c.Request.URL.Path,
			"controller", controllerFor(c),
			"status", status, "ms", time.Since(start).Milliseconds(),
		}
		if id := currentUser(c).ID; id != "" {
			attrs = append(attrs, "user_id", id)
		}
		switch logger := slog.Default(); {
		case status >= 500:
			logger.Error("request", attrs...)
		case status >= 400:
			logger.Warn("request", attrs...)
		default:
			logger.Info("request", attrs...)
		}
	}
}

// recoveryLogger converts panics into a JSON error line and a 500,
// replacing gin.Recovery so nothing is printed to stderr.
func recoveryLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Default().Error("panic",
					"method", c.Request.Method, "path", c.Request.URL.Path,
					"controller", controllerFor(c), "panic", recovered)
				c.AbortWithStatus(http.StatusInternalServerError)
			}
		}()
		c.Next()
	}
}
