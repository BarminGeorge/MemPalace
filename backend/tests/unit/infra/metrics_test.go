package infra_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mempalace/internal/domain/game"
	"mempalace/internal/domain/identity"
	appmetrics "mempalace/internal/infra/metrics"
)

func scrape(t *testing.T, handler http.Handler, accept string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/metrics", nil)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("scrape: want 200 got %d (%s)", rec.Code, rec.Body.String())
	}
	return rec
}

func TestHandlerExposesRuntimeMetrics(t *testing.T) {
	body := scrape(t, appmetrics.New().Handler(), "").Body.String()
	for _, name := range []string{
		"# HELP go_goroutines",
		"go_goroutines",
		"mempalace_http_requests_in_flight",
	} {
		if !strings.Contains(body, name) {
			t.Errorf("metrics output must contain %q", name)
		}
	}
}

func TestHandlerNegotiatesOpenMetrics(t *testing.T) {
	rec := scrape(t, appmetrics.New().Handler(),
		"application/openmetrics-text; version=1.0.0; charset=utf-8")
	if got := rec.Header().Get("Content-Type"); !strings.Contains(got, "application/openmetrics-text") {
		t.Errorf("want OpenMetrics content type, got %q", got)
	}
	if !strings.Contains(rec.Body.String(), "# EOF") {
		t.Error("OpenMetrics output must end with # EOF")
	}
}

func TestBusinessMetrics(t *testing.T) {
	m := appmetrics.New()
	m.RoundCreated(game.TypeNumbers)
	m.RoundChecked(game.TypeNumbers, true, 3.5, 0.75)
	m.LoginAttempt(identity.ProviderGitHub, false)
	m.LoginAttempt(identity.Provider("bogus"), true)

	body := scrape(t, m.Handler(), "").Body.String()
	for _, want := range []string{
		`mempalace_rounds_created_total{type="numbers"} 1`,
		`mempalace_round_checks_total{result="success",type="numbers"} 1`,
		`mempalace_round_check_duration_seconds_count{type="numbers"} 1`,
		`mempalace_round_check_duration_seconds_sum{type="numbers"} 3.5`,
		`mempalace_round_accuracy_ratio_count{type="numbers"} 1`,
		`mempalace_round_accuracy_ratio_sum{type="numbers"} 0.75`,
		`mempalace_auth_logins_total{provider="github",result="failure"} 1`,
		`mempalace_auth_logins_total{provider="unknown",result="success"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics output must contain %q", want)
		}
	}
}

func TestHTTPMetrics(t *testing.T) {
	m := appmetrics.New()
	m.RequestStarted()
	m.RequestStarted()
	m.RequestFinished(http.MethodGet, "/api/version", "200", 0.01)

	body := scrape(t, m.Handler(), "").Body.String()
	for _, want := range []string{
		`mempalace_http_requests_total{method="GET",route="/api/version",status="200"} 1`,
		`mempalace_http_requests_in_flight 1`,
		`mempalace_http_request_duration_seconds_count{method="GET",route="/api/version",status="200"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics output must contain %q", want)
		}
	}

	m.RequestFinished(http.MethodGet, "/api/version", "200", 0.02)
	body = scrape(t, m.Handler(), "").Body.String()
	if !strings.Contains(body, "mempalace_http_requests_in_flight 0") {
		t.Error("in-flight gauge must return to zero")
	}
}
