package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/middleware"
)

func TestRecoveryLoggerAnswersJSON500(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(middleware.RecoveryLogger())
	engine.GET("/boom", func(*gin.Context) { panic("boom") })

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/boom", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("panic body must be JSON, got %q", rec.Body.String())
	}
	if body["error"] != "internal error" {
		t.Errorf("want generic error, got %q", body["error"])
	}
}
