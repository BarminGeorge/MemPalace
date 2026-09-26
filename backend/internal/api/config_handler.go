package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mempalace/internal/domain"
)

// handleConfig serves the public runtime config: ranges, defaults,
// palette and deck. The frontend builds its sliders and inputs from this,
// so backend validation and UI can never disagree. Single source of truth:
// environment variables, changeable without recompiling.
func handleConfig(limits domain.Limits, authProviders []string) gin.HandlerFunc {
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
		writeJSON(c, http.StatusOK, payload)
	}
}

// handleVersion reports the immutable release id (Ф5 build/release/run).
// Set via ldflags `-X main.version=${VERSION}`; "dev" outside Docker.
func handleVersion(version string) gin.HandlerFunc {
	if version == "" {
		version = "dev"
	}
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		writeJSON(c, http.StatusOK, gin.H{"version": version})
	}
}
