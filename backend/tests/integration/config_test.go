//go:build integration

package api_test

import (
	"encoding/json"
	"testing"

	"mempalace/internal/domain/game"
)

func TestApiConfigDefaults(t *testing.T) {
	mux := newMuxWith(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"x"}})
	rec := doRequest(mux, "GET", "/api/config", "")
	if rec.Code != 200 {
		t.Fatalf("config: want 200 got %d", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("config: want Cache-Control no-store, got %q", got)
	}
	var body struct {
		MinLength          int      `json:"minLength"`
		MaxLength          int      `json:"maxLength"`
		MinMemorizeSec     int      `json:"minMemorizeSec"`
		MaxMemorizeSec     int      `json:"maxMemorizeSec"`
		DefaultType        string   `json:"defaultType"`
		DefaultLength      int      `json:"defaultLength"`
		DefaultMemorizeSec int      `json:"defaultMemorizeSec"`
		NumbersDomain      int      `json:"numbersDomain"`
		NumbersMaxDigits   int      `json:"numbersMaxDigits"`
		Palette            []string `json:"palette"`
		CardRanks          []string `json:"cardRanks"`
		CardSuits          []string `json:"cardSuits"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("config body: %v", err)
	}
	def := game.DefaultLimits()
	if body.MinLength != def.MinLength || body.MaxLength != def.MaxLength ||
		body.MinMemorizeSec != def.MinMemorizeSec || body.MaxMemorizeSec != def.MaxMemorizeSec {
		t.Errorf("config ranges differ from defaults: %+v", body)
	}
	if body.DefaultType != string(def.DefaultType) || body.DefaultLength != def.DefaultLength ||
		body.DefaultMemorizeSec != def.DefaultMemorizeSec {
		t.Errorf("config defaults differ: %+v", body)
	}
	if body.NumbersDomain != def.NumbersDomain || body.NumbersMaxDigits != def.NumbersDigits() {
		t.Errorf("config numbers differ: %+v", body)
	}
	if len(body.Palette) != len(def.Palette) || len(body.CardRanks) != len(def.CardRanks) ||
		len(body.CardSuits) != len(def.CardSuits) {
		t.Errorf("config palette/deck differ: %+v", body)
	}
}

// Custom limits must flow end-to-end: validation messages, generation
// and /api/config all reflect the configured values.
func TestCustomLimitsEndToEnd(t *testing.T) {
	limits := game.Limits{
		MinLength: 1, MaxLength: 4,
		MinMemorizeSec: 1, MaxMemorizeSec: 60,
		NumbersDomain: 10,
		Palette:       []string{"pink", "cyan"},
	}.Sanitized()
	setup := newAuthedSetupLimits(&fakeRand{values: []int{1}}, &fakeIDs{ids: []string{"u1"}}, limits)
	mux := setup.mux

	rec := doRequest(mux, "GET", "/api/config", "")
	var cfg struct {
		MinLength int      `json:"minLength"`
		MaxLength int      `json:"maxLength"`
		Palette   []string `json:"palette"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &cfg)
	if cfg.MinLength != 3 || cfg.MaxLength != 4 || len(cfg.Palette) != 2 || cfg.Palette[0] != "pink" {
		t.Fatalf("config must reflect clamped limits, got %s", rec.Body.String())
	}

	rec = authed(mux, setup, "POST", "/api/rounds", `{"type":"numbers","length":2,"memorize_sec":10}`)
	var errBody map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &errBody)
	if rec.Code != 400 || errBody["error"] != "length must be 3..4" {
		t.Errorf("want 400 'length must be 3..4', got %d %q", rec.Code, errBody["error"])
	}

	rec = authed(mux, setup, "POST", "/api/rounds", `{"type":"numbers","length":3,"memorize_sec":2}`)
	_ = json.Unmarshal(rec.Body.Bytes(), &errBody)
	if rec.Code != 400 || errBody["error"] != "memorize_sec must be 3..60" {
		t.Errorf("want 400 'memorize_sec must be 3..60', got %d %q", rec.Code, errBody["error"])
	}

	rec = authed(mux, setup, "POST", "/api/rounds", `{"type":"colors","length":3,"memorize_sec":10}`)
	if rec.Code != 201 {
		t.Fatalf("custom palette create: want 201 got %d (%s)", rec.Code, rec.Body.String())
	}
}
