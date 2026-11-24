package infra_test

import (
	"context"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"mempalace/internal/infra/tracing"
)

// No endpoint (local dev, tests) must keep tracing off without an exporter.
func TestSetupTracingWithoutEndpointIsNoop(t *testing.T) {
	shutdown, err := tracing.Setup(context.Background(), tracing.Config{})
	if err != nil {
		t.Fatalf("setup without endpoint: %v", err)
	}
	if err := shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown without endpoint: %v", err)
	}
}

// A configured endpoint installs a real provider and can be shut down.
func TestSetupTracingWithEndpoint(t *testing.T) {
	previous := otel.GetTracerProvider()
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	shutdown, err := tracing.Setup(context.Background(), tracing.Config{
		Endpoint:    "http://127.0.0.1:4318",
		Insecure:    true,
		Environment: "test",
		Version:     "dev",
		Instance:    "test-1",
	})
	if err != nil {
		t.Fatalf("setup with endpoint: %v", err)
	}
	if _, ok := otel.GetTracerProvider().(noop.TracerProvider); ok {
		t.Fatal("configured tracing must not install a noop provider")
	}
	if got := trace.SpanFromContext(context.Background()).SpanContext(); got.IsValid() {
		t.Fatal("background context must not carry a span")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}
