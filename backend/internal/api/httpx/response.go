package httpx

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"mempalace/internal/service"
)

func WriteServiceErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		WriteErr(c, http.StatusNotFound, "round not found or expired")
	case errors.Is(err, service.ErrUnauthorized) || errors.Is(err, service.ErrAuthFailed):
		WriteErr(c, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, service.ErrValidation):
		WriteErr(c, http.StatusBadRequest, validationDetail(err))
	default:
		WriteErr(c, http.StatusInternalServerError, "internal error")
	}
}

func validationDetail(err error) string {
	if _, detail, found := strings.Cut(err.Error(), "\n"); found && detail != "" {
		return detail
	}
	return err.Error()
}

func WriteJSON(c *gin.Context, code int, value any) {
	c.JSON(code, value)
}

func WriteErr(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{"error": message})
}
