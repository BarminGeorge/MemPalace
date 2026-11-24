package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"

	"mempalace/internal/api/httpx"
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
		if sc := trace.SpanContextFromContext(c.Request.Context()); sc.IsValid() {
			attrs = append(attrs, "trace_id", sc.TraceID().String())
		}
		if reason, ok := c.Get(httpx.ErrorReasonKey); ok {
			attrs = append(attrs, "reason", reason)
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
					"controller", controllerFor(c), "panic", recovered,
					"stack", string(debug.Stack()))
				if c.Writer.Written() {
					c.Abort()
					return
				}
				httpx.WriteErr(c, http.StatusInternalServerError, "internal error")
				c.Abort()
			}
		}()
		c.Next()
	}
}

func skipLog(path string) bool {
	switch path {
	case "/healthz", "/livez", "/readyz", "/api/version":
		return true
	default:
		return false
	}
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
