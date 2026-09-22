package api

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/domain"
	"mempalace/internal/service"
)

func NewMux(svc *service.Service, checkHealth func() bool, webDir string, limits domain.Limits) http.Handler {
	engine := gin.New()
	engine.Use(gin.Recovery(), requestLogger())
	engine.POST("/api/rounds", handleCreate(svc, limits))
	engine.POST("/api/rounds/:id/check", handleCheck(svc))
	engine.GET("/api/config", handleConfig(limits))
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
