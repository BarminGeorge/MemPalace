//go:build integration

package api_test

import (
	"encoding/json"
	"testing"
)

func TestMeAndLogout(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})
	rec := authed(setup.mux, setup, "GET", "/api/auth/me", "")
	if rec.Code != 200 {
		t.Fatalf("me: want 200 got %d (%s)", rec.Code, rec.Body.String())
	}
	var me struct {
		ID       string `json:"id"`
		Provider string `json:"provider"`
		Email    string `json:"email"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &me)
	if me.ID == "" || me.Provider != "google" || me.Email != "test@example.com" {
		t.Errorf("unexpected me body %s", rec.Body.String())
	}

	logout := authed(setup.mux, setup, "POST", "/api/auth/logout", "")
	if logout.Code != 200 {
		t.Fatalf("logout: want 200 got %d (%s)", logout.Code, logout.Body.String())
	}
	if rec := authed(setup.mux, setup, "GET", "/api/auth/me", ""); rec.Code != 401 {
		t.Errorf("me after logout: want 401 got %d", rec.Code)
	}
}

func TestLogoutIsIdempotent(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})

	for attempt := 1; attempt <= 2; attempt++ {
		rec := authed(setup.mux, setup, "POST", "/api/auth/logout", "")
		if rec.Code != 200 {
			t.Fatalf("logout attempt %d: want 200 got %d (%s)", attempt, rec.Code, rec.Body.String())
		}
	}

	rec := doRequest(setup.mux, "POST", "/api/auth/logout", "")
	if rec.Code != 200 {
		t.Fatalf("logout without cookie: want 200 got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := authed(setup.mux, setup, "GET", "/api/auth/me", ""); rec.Code != 401 {
		t.Errorf("me after logout: want 401 got %d", rec.Code)
	}
}

func TestLoginDisabledProvider404(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})
	if rec := doRequest(setup.mux, "GET", "/api/auth/login/apple", ""); rec.Code != 404 {
		t.Errorf("unknown provider: want 404 got %d", rec.Code)
	}
}

func TestLoginRateLimitHasRetryAfter(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})
	for i := 0; i < 30; i++ {
		if rec := doRequest(setup.mux, "GET", "/api/auth/login/apple", ""); rec.Code != 404 {
			t.Fatalf("request %d: want 404, got %d", i+1, rec.Code)
		}
	}
	rec := doRequest(setup.mux, "GET", "/api/auth/login/apple", "")
	if rec.Code != 429 {
		t.Fatalf("31st request: want 429, got %d", rec.Code)
	}
	if got := rec.Header().Get("Retry-After"); got != "60" {
		t.Errorf("want Retry-After 60, got %q", got)
	}
}

func TestConfigHasAuthProviders(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})
	rec := doRequest(setup.mux, "GET", "/api/config", "")
	var body struct {
		AuthProviders []string `json:"authProviders"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body.AuthProviders) != 2 {
		t.Errorf("want 2 authProviders, got %v", body.AuthProviders)
	}
}
