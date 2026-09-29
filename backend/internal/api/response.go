package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"mempalace/internal/service"
)

// writeServiceErr maps service errors to HTTP status codes and public
// messages, hiding storage internals behind generic 500s.
func writeServiceErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		writeErr(c, http.StatusNotFound, "round not found or expired")
	case errors.Is(err, service.ErrUnauthorized) || errors.Is(err, service.ErrAuthFailed):
		writeErr(c, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, service.ErrValidation):
		writeErr(c, http.StatusBadRequest, validationDetail(err))
	default:
		writeErr(c, http.StatusInternalServerError, "internal error")
	}
}

func validationDetail(err error) string {
	if _, detail, found := strings.Cut(err.Error(), "\n"); found && detail != "" {
		return detail
	}
	return err.Error()
}

func writeJSON(c *gin.Context, code int, value any) {
	c.JSON(code, value)
}

func writeErr(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{"error": message})
}
