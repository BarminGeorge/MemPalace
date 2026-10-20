package api

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/domain"
	"mempalace/internal/infra/oauth"
	"mempalace/internal/service"
)

type HTTPMetrics interface {
	RequestStarted()
	RequestFinished(method, route, status string, seconds float64)
}

type Deps struct {
	Rounds    *service.Service
	Auth      *service.AuthService
	Providers *oauth.Providers
	AuthCfg   AuthConfig
	Metrics   HTTPMetrics

	SessionTTL  time.Duration
	CheckHealth func() bool
	WebDir      string

	Limits        domain.Limits
	AuthProviders []string
	Version       string
}

func NewMux(d Deps) http.Handler {
	engine := gin.New()
	engine.Use(metricsMiddleware(d.Metrics), recoveryLogger(), requestLogger())
	_ = engine.SetTrustedProxies([]string{
		"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16",
	})
	registerAuthRoutes(engine, d)
	registerRoundRoutes(engine, d)
	registerMetaRoutes(engine, d)
	registerStaticRoutes(engine, d)
	return engine
}

func skipLog(path string) bool {
	return path == "/healthz" || path == "/api/version"
}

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

func metricsMiddleware(m HTTPMetrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		if m == nil {
			c.Next()
			return
		}
		start := time.Now()
		m.RequestStarted()
		defer func() {
			route := c.FullPath()
			if route == "" {
				route = "static"
			}
			m.RequestFinished(c.Request.Method, route, strconv.Itoa(c.Writer.Status()), time.Since(start).Seconds())
		}()
		c.Next()
	}
}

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
