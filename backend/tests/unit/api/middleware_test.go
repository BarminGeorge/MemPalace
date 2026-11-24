package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"

	"mempalace/internal/api/middleware"
	"mempalace/internal/infra/logging"
)

// Loki links trace_id in request logs to the Tempo trace.
func TestRequestLoggerIncludesTraceID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(logging.JSONHandler(&buf)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	engine := gin.New()
	engine.Use(middleware.RequestLogger())
	engine.GET("/thing", func(c *gin.Context) { c.Status(http.StatusOK) })

	want := trace.TraceID{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    want,
		SpanID:     trace.SpanID{1, 2, 3, 4, 5, 6, 7, 8},
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/thing", nil)
	engine.ServeHTTP(httptest.NewRecorder(), req)

	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &line); err != nil {
		t.Fatalf("log line is not JSON: %v (%q)", err, buf.String())
	}
	if line["trace_id"] != want.String() {
		t.Errorf("trace_id: want %q, got %v", want.String(), line["trace_id"])
	}
}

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
