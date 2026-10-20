//go:build integration

package api_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"mempalace/internal/infra/logging"
)

// captureLogs swaps the default logger for a JSON buffer with the prod
// schema and returns the buffer plus a restore func.
func captureLogs() (*bytes.Buffer, func()) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(logging.JSONHandler(&buf)).With("service.name", logging.ServiceName))
	return &buf, func() { slog.SetDefault(prev) }
}

func logLines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	trimmed := strings.TrimSpace(buf.String())
	if trimmed == "" {
		return nil
	}
	var out []map[string]any
	for _, raw := range strings.Split(trimmed, "\n") {
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("log line is not JSON: %v (%q)", err, raw)
		}
		out = append(out, line)
	}
	return out
}

func requireSchema(t *testing.T, line map[string]any) {
	t.Helper()
	for _, key := range []string{"timestamp", "level", "message", "service.name"} {
		if _, ok := line[key]; !ok {
			t.Fatalf("missing key %q in %v", key, line)
		}
	}
}

// Rounds create logs one info line with controller and user, no secrets.
func TestRequestLogRoundsCreate(t *testing.T) {
	buf, restore := captureLogs()
	defer restore()
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1", roundOneID}})

	rec := authed(setup.mux, setup, "POST", "/api/rounds", `{"type":"numbers","length":5,"memorize_sec":10}`)
	if rec.Code != 201 {
		t.Fatalf("create: want 201 got %d (%s)", rec.Code, rec.Body.String())
	}
	lines := logLines(t, buf)
	if len(lines) != 1 {
		t.Fatalf("want 1 log line, got %d (%q)", len(lines), buf.String())
	}
	line := lines[0]
	requireSchema(t, line)
	if line["level"] != "info" || line["controller"] != "rounds.create" {
		t.Errorf("want info/rounds.create, got %v", line)
	}
	if line["method"] != "POST" || line["path"] != "/api/rounds" {
		t.Errorf("want POST /api/rounds, got %v", line)
	}
	if line["status"] != float64(201) {
		t.Errorf("want status 201, got %v", line)
	}
	if line["user_id"] != setup.userID {
		t.Errorf("want user_id %q, got %v", setup.userID, line)
	}
	for _, banned := range []string{"display", "expected", "answer", "diff", "cookie", "code"} {
		if _, ok := line[banned]; ok {
			t.Errorf("banned key %q present in %v", banned, line)
		}
	}
}

// Health and version probes stay silent.
func TestRequestLogSkipsHealthAndVersion(t *testing.T) {
	buf, restore := captureLogs()
	defer restore()
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1"}})

	if rec := doRequest(setup.mux, "GET", "/healthz", ""); rec.Code != 200 {
		t.Fatalf("healthz: want 200 got %d", rec.Code)
	}
	if rec := doRequest(setup.mux, "GET", "/api/version", ""); rec.Code != 200 {
		t.Fatalf("version: want 200 got %d", rec.Code)
	}
	if got := strings.TrimSpace(buf.String()); got != "" {
		t.Errorf("health/version must not log, got %q", got)
	}
}

// Client errors log at warn with the controller that rejected them.
func TestRequestLogWarnOn400(t *testing.T) {
	buf, restore := captureLogs()
	defer restore()
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})

	rec := authed(setup.mux, setup, "POST", "/api/rounds", `{"type":"pairs","length":5,"memorize_sec":10}`)
	if rec.Code != 400 {
		t.Fatalf("bad type: want 400 got %d", rec.Code)
	}
	lines := logLines(t, buf)
	if len(lines) != 1 {
		t.Fatalf("want 1 log line, got %d", len(lines))
	}
	if lines[0]["level"] != "warn" || lines[0]["controller"] != "rounds.create" {
		t.Errorf("want warn/rounds.create, got %v", lines[0])
	}
}

// Config and static traffic logs at info under their controllers.
func TestRequestLogConfigAndStatic(t *testing.T) {
	buf, restore := captureLogs()
	defer restore()
	mux := newMuxWith(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"x"}})

	if rec := doRequest(mux, "GET", "/api/config", ""); rec.Code != 200 {
		t.Fatalf("config: want 200 got %d", rec.Code)
	}
	if rec := doRequest(mux, "GET", "/", ""); rec.Code != 200 {
		t.Fatalf("root: want 200 got %d", rec.Code)
	}
	lines := logLines(t, buf)
	if len(lines) != 2 {
		t.Fatalf("want 2 log lines, got %d (%q)", len(lines), buf.String())
	}
	if lines[0]["controller"] != "config.get" || lines[0]["level"] != "info" {
		t.Errorf("config line: want info/config.get, got %v", lines[0])
	}
	if lines[1]["controller"] != "static" || lines[1]["level"] != "info" {
		t.Errorf("static line: want info/static, got %v", lines[1])
	}
}

// A rejected round keeps the coarse 404 for the client but records the real
// reason (missing/expired/checked/foreign) in the request log.
func TestRequestLogRoundUnavailableReason(t *testing.T) {
	buf, restore := captureLogs()
	defer restore()
	setup := newAuthedSetup(&fakeRand{values: []int{0, 1, 2}}, &fakeIDs{ids: []string{"u1", roundOneID}})

	rec := authed(setup.mux, setup, "POST", "/api/rounds", `{"type":"colors","length":3,"memorize_sec":10}`)
	if rec.Code != 201 {
		t.Fatalf("create: want 201 got %d (%s)", rec.Code, rec.Body.String())
	}
	var created struct {
		Display []string `json:"display"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	answer, _ := json.Marshal(map[string]any{"answer": created.Display})
	if rec := authed(setup.mux, setup, "POST", "/api/rounds/"+roundOneID+"/check", string(answer)); rec.Code != 200 {
		t.Fatalf("first check: want 200 got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := authed(setup.mux, setup, "POST", "/api/rounds/"+roundOneID+"/check", string(answer)); rec.Code != 404 {
		t.Fatalf("second check: want 404 got %d (%s)", rec.Code, rec.Body.String())
	}

	lines := logLines(t, buf)
	if len(lines) != 3 {
		t.Fatalf("want 3 log lines, got %d (%q)", len(lines), buf.String())
	}
	last := lines[len(lines)-1]
	if last["level"] != "warn" || last["controller"] != "rounds.check" || last["status"] != float64(404) {
		t.Errorf("want warn rounds.check 404, got %v", last)
	}
	if last["reason"] != "checked" {
		t.Errorf("want reason checked, got %v", last["reason"])
	}
}

// Auth logout carries the acting user.
func TestRequestLogLogout(t *testing.T) {
	buf, restore := captureLogs()
	defer restore()
	setup := newAuthedSetup(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"u1", "s1"}})

	if rec := authed(setup.mux, setup, "POST", "/api/auth/logout", ""); rec.Code != 200 {
		t.Fatalf("logout: want 200 got %d", rec.Code)
	}
	lines := logLines(t, buf)
	if len(lines) != 1 {
		t.Fatalf("want 1 log line, got %d", len(lines))
	}
	if lines[0]["controller"] != "auth.logout" || lines[0]["user_id"] != setup.userID {
		t.Errorf("want auth.logout with user_id, got %v", lines[0])
	}
}
