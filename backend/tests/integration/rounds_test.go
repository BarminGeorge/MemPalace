//go:build integration

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mempalace/internal/domain/game"
)

func doRequest(mux http.Handler, method, path, body string) *httptest.ResponseRecorder {
	return doCookieRequest(mux, method, path, body, nil)
}

func doCookieRequest(mux http.Handler, method, path, body string, cookies []*http.Cookie) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequestWithContext(context.Background(), method, path, reader)
	for _, ck := range cookies {
		req.AddCookie(ck)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func authed(mux http.Handler, setup *testSetup, method, path, body string) *httptest.ResponseRecorder {
	return doCookieRequest(mux, method, path, body, []*http.Cookie{setup.cookie})
}

const (
	roundOneID   = "00000000-0000-0000-0000-000000000001"
	roundTwoID   = "00000000-0000-0000-0000-000000000002"
	sharedRound  = "00000000-0000-0000-0000-000000000003"
	validationID = "00000000-0000-0000-0000-000000000004"
)

func TestHealthz(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1", validationID}})
	rec := doRequest(setup.mux, "GET", "/healthz", "")
	if rec.Code != 200 {
		t.Fatalf("healthz: want 200 got %d", rec.Code)
	}
	var body map[string]bool
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || !body["ok"] {
		t.Errorf("healthz body: want {ok:true}, got %q", rec.Body.String())
	}
}

func TestRoundsRequireAuth(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})
	if rec := doRequest(setup.mux, "POST", "/api/rounds", `{"type":"numbers","length":5,"memorize_sec":10}`); rec.Code != 401 {
		t.Errorf("create without session: want 401 got %d", rec.Code)
	}
	if rec := doRequest(setup.mux, "GET", "/api/auth/me", ""); rec.Code != 401 {
		t.Errorf("me without session: want 401 got %d", rec.Code)
	}
}

func TestCreateRoundValidation400(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1", validationID}})
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"length and memorize out of range", `{"type":"numbers","length":2,"memorize_sec":200}`, "length must be 3..15"},
		{"bad type", `{"type":"pairs","length":5,"memorize_sec":10}`, "type must be numbers|colors|cards"},
		{"missing type", `{"length":5,"memorize_sec":10}`, "type must be numbers|colors|cards"},
		{"memorize out of range", `{"type":"colors","length":5,"memorize_sec":200}`, "memorize_sec must be 3..120"},
		{"unknown field", `{"type":"numbers","length":5,"memorize_sec":10,"level":3}`, "invalid JSON body"},
		{"broken json", `{"type":`, "invalid JSON body"},
		{"trailing json", `{"type":"numbers","length":5,"memorize_sec":10}{"type":"colors"}`, "invalid JSON body"},
	} {
		rec := authed(setup.mux, setup, "POST", "/api/rounds", tc.body)
		if rec.Code != 400 {
			t.Errorf("%s: want 400 got %d (%s)", tc.name, rec.Code, rec.Body.String())
			continue
		}
		var body map[string]string
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["error"] != tc.want {
			t.Errorf("%s: want error %q got %q", tc.name, tc.want, body["error"])
		}
	}
}

func TestCreateAndCheckStrictDiff(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{0, 1, 2}}, &fakeIDs{ids: []string{"u1", roundOneID}})

	rec := authed(setup.mux, setup, "POST", "/api/rounds", `{"type":"colors","length":3,"memorize_sec":10}`)
	if rec.Code != 201 {
		t.Fatalf("create: want 201 got %d (%s)", rec.Code, rec.Body.String())
	}
	var created struct {
		ID      string   `json:"id"`
		Display []string `json:"display"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.ID != roundOneID || len(created.Display) != 3 {
		t.Fatalf("unexpected create body %s", rec.Body.String())
	}

	palette := game.DefaultLimits().Palette
	wrong := palette[0]
	if wrong == created.Display[1] {
		wrong = palette[1]
	}
	checkBody, _ := json.Marshal(map[string]any{
		"answer": []string{created.Display[0], wrong, created.Display[2]},
	})
	checkRec := authed(setup.mux, setup, "POST", "/api/rounds/00000000-0000-0000-0000-000000000001/check", string(checkBody))
	if checkRec.Code != 200 {
		t.Fatalf("check: want 200 got %d (%s)", checkRec.Code, checkRec.Body.String())
	}
	var checked struct {
		Success bool   `json:"success"`
		Diff    []bool `json:"diff"`
	}
	_ = json.Unmarshal(checkRec.Body.Bytes(), &checked)
	if checked.Success {
		t.Error("want success=false")
	}
	if len(checked.Diff) != 3 || !checked.Diff[1] {
		t.Errorf("want diff[1]=true, got %v", checked.Diff)
	}

	retryRec := authed(setup.mux, setup, "POST", "/api/rounds/00000000-0000-0000-0000-000000000001/check", string(checkBody))
	if retryRec.Code != 404 {
		t.Fatalf("double check: want 404 got %d (%s)", retryRec.Code, retryRec.Body.String())
	}
}

func TestCheckValidation400(t *testing.T) {
	setup := newAuthedSetup(&fakeRand{values: []int{0, 1, 2}}, &fakeIDs{ids: []string{"u1", roundOneID, roundTwoID}})
	_ = authed(setup.mux, setup, "POST", "/api/rounds", `{"type":"colors","length":3,"memorize_sec":10}`)
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"missing answer", `{}`, "answer must be an array"},
		{"null answer", `{"answer":null}`, "answer must be an array"},
		{"answer wrong type", `{"answer":"red"}`, "invalid JSON body"},
		{"unknown field", `{"answer":["red","blue","green"],"extra":1}`, "invalid JSON body"},
	} {
		rec := authed(setup.mux, setup, "POST", "/api/rounds/00000000-0000-0000-0000-000000000001/check", tc.body)
		if rec.Code != 400 {
			t.Errorf("%s: want 400 got %d (%s)", tc.name, rec.Code, rec.Body.String())
			continue
		}
		var body map[string]string
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if !strings.Contains(body["error"], tc.want) {
			t.Errorf("%s: want error containing %q got %q", tc.name, tc.want, body["error"])
		}
	}
}

func TestCheckForeignRound404(t *testing.T) {
	a := newAuthedSetup(&fakeRand{values: []int{0, 1, 2}}, &fakeIDs{ids: []string{"ua", "sa", sharedRound}})
	b := newAuthedSetup(&fakeRand{values: []int{0, 1, 2}}, &fakeIDs{ids: []string{"ub", "sb"}})
	// NOTE: separate stores — round from A unknown to B must 404 as well.
	rec := authed(a.mux, a, "POST", "/api/rounds", `{"type":"colors","length":3,"memorize_sec":10}`)
	var created struct {
		ID      string   `json:"id"`
		Display []string `json:"display"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	checkBody, _ := json.Marshal(map[string]any{"answer": created.Display})
	if rec := authed(b.mux, b, "POST", "/api/rounds/"+created.ID+"/check", string(checkBody)); rec.Code != 404 {
		t.Errorf("foreign check: want 404 got %d (%s)", rec.Code, rec.Body.String())
	}
}
