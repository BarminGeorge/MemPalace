package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/meta"
)

func TestVersionReportsBuildAndInstance(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	meta.Register(engine, meta.Deps{Version: "2.0.0", Instance: "app-v2-abc"})

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/version", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("version: want 200 got %d", rec.Code)
	}
	var body struct {
		Version  string `json:"version"`
		Instance string `json:"instance"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("version body: %v", err)
	}
	if body.Version != "2.0.0" {
		t.Errorf("version: want 2.0.0 got %q", body.Version)
	}
	if body.Instance != "app-v2-abc" {
		t.Errorf("instance: want app-v2-abc got %q", body.Instance)
	}
}
