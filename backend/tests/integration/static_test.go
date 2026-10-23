//go:build integration

package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStaticPages(t *testing.T) {
	mux := newMuxWith(&fakeRand{values: []int{0}}, &fakeIDs{ids: []string{"id"}})
	for _, path := range []string{"/", "/login.html", "/setup.html", "/memorize.html", "/recall.html", "/result.html"} {
		req := httptest.NewRequestWithContext(context.Background(), "GET", path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Errorf("GET %s: want 200 got %d", path, rec.Code)
			continue
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("GET %s: want Cache-Control no-store, got %q", path, got)
		}
	}

	body := getBody(t, mux, "/setup.html")
	if strings.Contains(body, "showSeq") || strings.Contains(body, "recallArea") || strings.Contains(body, "resExpected") {
		t.Error("setup.html must not contain memorize/recall/result markup")
	}
	if strings.Contains(getBody(t, mux, "/memorize.html"), "recallArea") {
		t.Error("memorize.html must not contain recall markup")
	}
}

func TestStaticAssets(t *testing.T) {
	mux := newMuxWith(&fakeRand{values: []int{0}}, &fakeIDs{ids: []string{"id"}})
	for _, path := range []string{
		"/styles.css",
		"/css/base.css", "/css/steps.css", "/css/controls.css", "/css/board.css",
		"/js/core.js", "/js/storage.js", "/js/net.js", "/js/deck.js", "/js/ui.js", "/js/config.js",
		"/js/pages/setup.js", "/js/pages/memorize.js",
		"/js/pages/recall.js", "/js/pages/recall-numbers.js",
		"/js/pages/recall-colors.js", "/js/pages/recall-cards.js",
		"/js/pages/result.js", "/js/pages/login.js",
	} {
		req := httptest.NewRequestWithContext(context.Background(), "GET", path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Errorf("GET %s: want 200 got %d", path, rec.Code)
		}
	}
	for _, path := range []string{"/app.js", "/index.html", "/etc/passwd", "/api/nope.js"} {
		req := httptest.NewRequestWithContext(context.Background(), "GET", path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != 404 {
			t.Errorf("GET %s: want 404 got %d", path, rec.Code)
		}
	}
}

func TestAPIUnknownRouteIsJSON404(t *testing.T) {
	mux := newMuxWith(&fakeRand{values: []int{0}}, &fakeIDs{ids: []string{"id"}})
	rec := doRequest(mux, "GET", "/api/nope", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" {
		t.Errorf("unknown API route must answer JSON error, got %q", rec.Body.String())
	}
}

func TestAPIWrongMethodIsJSON405(t *testing.T) {
	mux := newMuxWith(&fakeRand{values: []int{0}}, &fakeIDs{ids: []string{"id"}})
	rec := doRequest(mux, "GET", "/api/rounds", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("want 405, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" {
		t.Errorf("wrong method must answer JSON error, got %q", rec.Body.String())
	}
}

func TestMalformedRoundIDIs404(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{0, 1, 2}}, &fakeIDs{ids: []string{"u1", "s1"}})
	rec := authed(setup.mux, setup, "POST", "/api/rounds/not-a-uuid/check", `{"answer":["red"]}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestNonCanonicalRoundIDIs404(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{0, 1, 2}}, &fakeIDs{ids: []string{"u1", "s1"}})
	rec := authed(setup.mux, setup, "POST",
		"/api/rounds/urn:uuid:00000000-0000-0000-0000-000000000001/check", `{"answer":["red"]}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func getBody(t *testing.T, mux http.Handler, path string) string {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), "GET", path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec.Body.String()
}
