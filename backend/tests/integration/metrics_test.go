//go:build integration

package api_test

import (
	"context"
	"testing"

	"mempalace/internal/api"
)

type recordedRequest struct {
	method  string
	route   string
	status  string
	seconds float64
}

type fakeHTTPMetrics struct {
	started  int
	finished []recordedRequest
}

func (f *fakeHTTPMetrics) RequestStarted() { f.started++ }

func (f *fakeHTTPMetrics) RequestFinished(method, route, status string, seconds float64) {
	f.finished = append(f.finished, recordedRequest{method, route, status, seconds})
}

func TestHTTPMetricsMiddleware(t *testing.T) {
	fm := &fakeHTTPMetrics{}
	mux := api.NewMux(api.Deps{
		Metrics:     fm,
		Version:     "test",
		WebDir:      "../../../frontend/web",
		CheckHealth: func(context.Context) bool { return true },
	})

	rec := doRequest(mux, "GET", "/api/version", "")
	if rec.Code != 200 {
		t.Fatalf("version: want 200 got %d", rec.Code)
	}
	if fm.started != 1 {
		t.Errorf("RequestStarted: want 1 got %d", fm.started)
	}
	if len(fm.finished) != 1 {
		t.Fatalf("RequestFinished: want 1 got %d", len(fm.finished))
	}
	got := fm.finished[0]
	if got.method != "GET" || got.route != "/api/version" || got.status != "200" {
		t.Errorf("unexpected labels: %+v", got)
	}
	if got.seconds < 0 {
		t.Errorf("duration must be non-negative, got %v", got.seconds)
	}
}
