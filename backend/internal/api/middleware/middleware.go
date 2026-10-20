package middleware

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/session"
)

type HTTPMetrics interface {
	RequestStarted()
	RequestFinished(method, route, status string, seconds float64)
}

func Metrics(m HTTPMetrics) gin.HandlerFunc {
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

func RequestLogger() gin.HandlerFunc {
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
		if id := session.CurrentUser(c).ID; id != "" {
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

func RecoveryLogger() gin.HandlerFunc {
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
