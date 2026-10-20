package api_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"mempalace/internal/api/meta"
)

func TestHealthzTimesOutHungDependency(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	meta.Register(engine, meta.Deps{
		HealthTimeout: 20 * time.Millisecond,
		CheckHealth: func(ctx context.Context) bool {
			<-ctx.Done()
			return false
		},
	})

	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	start := time.Now()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("health check must be bounded, took %s", elapsed)
	}
}
