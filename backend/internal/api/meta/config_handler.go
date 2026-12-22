package meta

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
	"mempalace/internal/domain/game"
)

const defaultHealthTimeout = 2 * time.Second

type Deps struct {
	Limits        game.Limits
	AuthProviders []string
	Version       string
	Instance      string
	CheckHealth   func(context.Context) bool
	HealthTimeout time.Duration
}

func Register(engine *gin.Engine, d Deps) {
	RegisterApp(engine, d)
	engine.GET("/healthz", handleHealth(d.CheckHealth, d.HealthTimeout))
	engine.GET("/readyz", handleHealth(d.CheckHealth, d.HealthTimeout))
	engine.GET("/livez", handleLive)
}

func RegisterApp(engine *gin.Engine, d Deps) {
	engine.GET("/api/config", handleConfig(d.Limits, d.AuthProviders))
	engine.GET("/api/version", handleVersion(d.Version, d.Instance))
}

func handleConfig(limits game.Limits, authProviders []string) gin.HandlerFunc {
	if authProviders == nil {
		authProviders = []string{}
	}
	payload := gin.H{
		"minLength":          limits.MinLength,
		"maxLength":          limits.MaxLength,
		"minMemorizeSec":     limits.MinMemorizeSec,
		"maxMemorizeSec":     limits.MaxMemorizeSec,
		"defaultType":        string(limits.DefaultType),
		"defaultLength":      limits.DefaultLength,
		"defaultMemorizeSec": limits.DefaultMemorizeSec,
		"numbersDomain":      limits.NumbersDomain,
		"numbersMaxDigits":   limits.NumbersDigits(),
		"palette":            limits.Palette,
		"cardRanks":          limits.CardRanks,
		"cardSuits":          limits.CardSuits,
		"authProviders":      authProviders,
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		httpx.WriteJSON(c, http.StatusOK, payload)
	}
}

func handleVersion(version, instance string) gin.HandlerFunc {
	if version == "" {
		version = "dev"
	}
	if instance == "" {
		instance = "unknown"
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		httpx.WriteJSON(c, http.StatusOK, gin.H{"version": version, "instance": instance})
	}
}

func handleLive(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	httpx.WriteJSON(c, http.StatusOK, gin.H{"ok": true})
}

func handleHealth(checkHealth func(context.Context) bool, timeout time.Duration) gin.HandlerFunc {
	if timeout <= 0 {
		timeout = defaultHealthTimeout
	}
	return func(c *gin.Context) {
		if checkHealth != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
			defer cancel()
			if !checkHealth(ctx) {
				httpx.WriteErr(c, http.StatusServiceUnavailable, "db not ready")
				return
			}
		}
		httpx.WriteJSON(c, http.StatusOK, gin.H{"ok": true})
	}
}
