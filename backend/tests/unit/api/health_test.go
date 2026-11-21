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

func TestProbesSplitLivenessAndReadiness(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name     string
		healthy  bool
		path     string
		wantCode int
	}{
		{name: "livez ignores dependency", healthy: false, path: "/livez", wantCode: http.StatusOK},
		{name: "readyz reports dependency down", healthy: false, path: "/readyz", wantCode: http.StatusServiceUnavailable},
		{name: "readyz reports dependency up", healthy: true, path: "/readyz", wantCode: http.StatusOK},
		{name: "healthz stays an alias", healthy: false, path: "/healthz", wantCode: http.StatusServiceUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			meta.Register(engine, meta.Deps{
				CheckHealth: func(context.Context) bool { return tc.healthy },
			})

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)

			if rec.Code != tc.wantCode {
				t.Fatalf("%s: want %d, got %d", tc.path, tc.wantCode, rec.Code)
			}
		})
	}
}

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
