package serverless

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mempalace/internal/domain/game"
	roundsvc "mempalace/internal/service/rounds"
)

type testStore map[string]game.Round

func (s testStore) Save(_ context.Context, r game.Round) error {
	s[r.ID] = r
	return nil
}
func (s testStore) Get(_ context.Context, id string) (game.Round, error) {
	return s[id], nil
}
func (s testStore) MarkChecked(_ context.Context, id string) error {
	r := s[id]
	now := time.Now()
	r.CheckedAt = &now
	s[id] = r
	return nil
}

func TestAnonymousRoundAcrossReplicas(t *testing.T) {
	store := testStore{}
	a, b := New(store, "test", "a"), New(store, "test", "b")
	call := func(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(w, r)
		return w
	}
	created := call(a, "POST", "/api/rounds", `{"type":"numbers","length":3,"memorize_sec":3}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", created.Code, created.Body)
	}
	var round struct {
		ID      string
		Display []string
	}
	if err := json.Unmarshal(created.Body.Bytes(), &round); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string][]string{"answer": round.Display})
	if err != nil {
		t.Fatal(err)
	}
	path := "/api/rounds/" + round.ID + "/check"
	checked := call(b, "POST", path, string(body))
	if checked.Code != http.StatusOK || !strings.Contains(checked.Body.String(), `"success":true`) {
		t.Fatalf("check: %d %s", checked.Code, checked.Body)
	}
	version := call(b, "GET", "/api/version", "")
	if version.Code != http.StatusOK || !strings.Contains(version.Body.String(), `"instance":"b"`) ||
		!strings.Contains(version.Body.String(), `"version":"test"`) {
		t.Fatalf("version: %d %s", version.Code, version.Body)
	}
	for _, path := range []string{"/api/auth/me", "/metrics"} {
		if got := call(a, "GET", path, ""); got.Code != http.StatusNotFound {
			t.Fatalf("%s: %d", path, got.Code)
		}
	}
}

var _ roundsvc.RoundStore = testStore{}
