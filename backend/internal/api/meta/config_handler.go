package meta

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
	"mempalace/internal/domain/game"
)

type Deps struct {
	Limits        game.Limits
	AuthProviders []string
	Version       string
	CheckHealth   func() bool
}

func Register(engine *gin.Engine, d Deps) {
	engine.GET("/api/config", handleConfig(d.Limits, d.AuthProviders))
	engine.GET("/api/version", handleVersion(d.Version))
	engine.GET("/healthz", handleHealth(d.CheckHealth))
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

func handleVersion(version string) gin.HandlerFunc {
	if version == "" {
		version = "dev"
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		httpx.WriteJSON(c, http.StatusOK, gin.H{"version": version})
	}
}

func handleHealth(checkHealth func() bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checkHealth != nil && !checkHealth() {
			httpx.WriteErr(c, http.StatusServiceUnavailable, "db not ready")
			return
		}
		httpx.WriteJSON(c, http.StatusOK, gin.H{"ok": true})
	}
}
