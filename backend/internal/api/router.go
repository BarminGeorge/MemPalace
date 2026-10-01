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
	engine.Use(gin.Recovery(), requestLogger())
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
