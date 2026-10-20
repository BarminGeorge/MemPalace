package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/httpx"
	"mempalace/internal/service"
)

func newContext(t *testing.T) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/test", nil)
	return c, rec
}

func errorMessage(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return body["error"]
}

func TestWriteServiceErr_ValidationUsesDetail(t *testing.T) {
	c, rec := newContext(t)
	httpx.WriteServiceErr(c, service.Invalid(errors.New("length must be 3..15")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
	if got := errorMessage(t, rec); got != "length must be 3..15" {
		t.Errorf("want detail only, got %q", got)
	}
}

func TestWriteServiceErr_InternalHidesCause(t *testing.T) {
	c, rec := newContext(t)
	httpx.WriteServiceErr(c, errors.New("db down"))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
	if got := errorMessage(t, rec); got != "internal error" {
		t.Errorf("want generic message, got %q", got)
	}
}

func TestWriteServiceErr_UnavailableKeepsReason(t *testing.T) {
	c, rec := newContext(t)
	httpx.WriteServiceErr(c, service.Unavailable(service.ReasonExpired))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	if got := errorMessage(t, rec); got != "round not found or expired" {
		t.Errorf("want round message, got %q", got)
	}
	if got := c.GetString(httpx.ErrorReasonKey); got != string(service.ReasonExpired) {
		t.Errorf("want reason %q, got %q", service.ReasonExpired, got)
	}
}

func TestWriteServiceErr_RawNotFoundIsServerBug(t *testing.T) {
	c, rec := newContext(t)
	httpx.WriteServiceErr(c, service.ErrNotFound)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
	if got := errorMessage(t, rec); got != "internal error" {
		t.Errorf("want generic message, got %q", got)
	}
}

func TestWriteServiceErr_UnauthorizedAndAuthFailedDiffer(t *testing.T) {
	c, rec := newContext(t)
	httpx.WriteServiceErr(c, service.ErrUnauthorized)
	if rec.Code != http.StatusUnauthorized || errorMessage(t, rec) != "unauthorized" {
		t.Fatalf("unauthorized: want 401/unauthorized, got %d/%q", rec.Code, errorMessage(t, rec))
	}

	c, rec = newContext(t)
	httpx.WriteServiceErr(c, service.ErrAuthFailed)
	if rec.Code != http.StatusUnauthorized || errorMessage(t, rec) != "authentication failed" {
		t.Fatalf("auth failed: want 401/authentication failed, got %d/%q", rec.Code, errorMessage(t, rec))
	}
}

func TestWriteServiceErr_DependencyUnavailableIs503(t *testing.T) {
	c, rec := newContext(t)
	httpx.WriteServiceErr(c, service.ErrUnavailable)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
	if got := errorMessage(t, rec); got != "service unavailable" {
		t.Errorf("want generic dependency message, got %q", got)
	}
}

func TestWriteServiceErr_ValidationSentinelWithoutDetailDoesNotLeak(t *testing.T) {
	c, rec := newContext(t)
	httpx.WriteServiceErr(c, errors.New("storage internals: "+service.ErrValidation.Error()))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("plain error must stay 500, got %d", rec.Code)
	}

	c, rec = newContext(t)
	httpx.WriteServiceErr(c, wrappedValidation{})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("wrapped validation: want 400, got %d", rec.Code)
	}
	if got := errorMessage(t, rec); got != "invalid request" {
		t.Errorf("want no internal detail, got %q", got)
	}
}

// wrappedValidation matches ErrValidation through Is but is not a
// *service.ValidationError, so it has no safe detail to expose.
type wrappedValidation struct{}

func (wrappedValidation) Error() string { return "wrapped: " + service.ErrValidation.Error() }
func (wrappedValidation) Is(target error) bool {
	return target == service.ErrValidation
}
