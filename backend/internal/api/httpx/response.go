package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"mempalace/internal/service"
)

// ErrorReasonKey is the gin-context key where WriteServiceErr stores the
// machine-readable business reason (for RequestLogger, never for the client).
const ErrorReasonKey = "error_reason"

const roundNotFound = "round not found or expired"

// WriteServiceErr maps a service error to the public HTTP contract. Business
// rejections keep the intentionally coarse messages required by the MVP:
// missing, expired, checked and foreign rounds all answer the same 404. Their
// real reason is attached to the request log instead of being discarded.
func WriteServiceErr(c *gin.Context, err error) {
	var validation *service.ValidationError
	var unavailable *service.UnavailableError

	switch {
	case errors.As(err, &validation):
		WriteErr(c, http.StatusBadRequest, validation.Detail().Error())
	case errors.As(err, &unavailable):
		c.Set(ErrorReasonKey, string(unavailable.Reason()))
		WriteErr(c, http.StatusNotFound, roundNotFound)
	case errors.Is(err, service.ErrUnauthorized):
		WriteErr(c, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, service.ErrAuthFailed):
		WriteErr(c, http.StatusUnauthorized, "authentication failed")
	case errors.Is(err, service.ErrUnavailable):
		logServiceErr(c, err)
		WriteErr(c, http.StatusServiceUnavailable, "service unavailable")
	case errors.Is(err, service.ErrValidation):
		// A sentinel without the typed wrapper has no safe detail to expose.
		logServiceErr(c, err)
		WriteErr(c, http.StatusBadRequest, "invalid request")
	default:
		logServiceErr(c, err)
		WriteErr(c, http.StatusInternalServerError, "internal error")
	}
}

func logServiceErr(c *gin.Context, err error) {
	slog.Error("service error", "err", err, "method", c.Request.Method, "path", c.Request.URL.Path)
}

func WriteJSON(c *gin.Context, code int, value any) {
	c.JSON(code, value)
}

func WriteErr(c *gin.Context, code int, message string) {
	c.JSON(code, gin.H{"error": message})
}
