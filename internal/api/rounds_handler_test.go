package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"mempalace/internal/domain"
	"mempalace/internal/infra"
	"mempalace/internal/service"
)

type seqRand struct{ vals []int }

func (r *seqRand) Intn(n int) int { return r.vals[0] % n }

type seqIDs struct{ next string }

func (g *seqIDs) NewID() string { return g.next }

func newTestMux() http.Handler {
	store := infra.NewMemoryStore(3600000000000)
	svc := service.New(store, &seqRand{vals: []int{7}}, &seqIDs{next: "test-id-1"})
	return NewMux(svc, func() bool { return true }, "../../web")
}

func TestHealthz(t *testing.T) {
	h := newTestMux()
	r := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("healthz: want 200 got %d", w.Code)
	}
	var body map[string]bool
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || !body["ok"] {
		t.Errorf("healthz body: want {ok:true}, got %q", w.Body.String())
	}
}

func TestCreateRoundValidation400(t *testing.T) {
	h := newTestMux()
	reqBody := `{"type":"numbers","length":2,"memorize_sec":200}`
	r := httptest.NewRequest("POST", "/api/rounds", bytes.NewBufferString(reqBody))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("create invalid: want 400 got %d (%s)", w.Code, w.Body.String())
	}
	var body map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body["error"] == "" {
		t.Errorf("want error message, got %q", w.Body.String())
	}
}

func TestCreateAndCheckStrictDiff(t *testing.T) {
	store := infra.NewMemoryStore(3600000000000)
	rnd := &fixedRand{vals: []int{0, 1, 2}}
	ids := &fixedIDs{ids: []string{"round-1"}}
	svc := service.New(store, rnd, ids)
	h := NewMux(svc, func() bool { return true }, "../../web")

	// create colors len 3
	r := httptest.NewRequest("POST", "/api/rounds",
		bytes.NewBufferString(`{"type":"colors","length":3,"memorize_sec":10}`))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 201 {
		t.Fatalf("create: want 201 got %d (%s)", w.Code, w.Body.String())
	}
	var created struct {
		ID     string   `json:"id"`
		Display []string `json:"display"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	if created.ID != "round-1" || len(created.Display) != 3 {
		t.Fatalf("unexpected create body %s", w.Body.String())
	}

	// check with one wrong -> success false + diff
	checkBody, _ := json.Marshal(map[string]any{"answer": []string{created.Display[0], "WRONG-COLOR", created.Display[2]}})
	// WRONG-COLOR is invalid palette -> expect 400; use valid-but-wrong instead:
	wrong := pickWrongColor(created.Display[1])
	checkBody, _ = json.Marshal(map[string]any{"answer": []string{created.Display[0], wrong, created.Display[2]}})
	r2 := httptest.NewRequest("POST", "/api/rounds/round-1/check", bytes.NewReader(checkBody))
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, r2)
	if w2.Code != 200 {
		t.Fatalf("check: want 200 got %d (%s)", w2.Code, w2.Body.String())
	}
	var checked struct {
		Success bool     `json:"success"`
		Diff    []bool   `json:"diff"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &checked)
	if checked.Success {
		t.Error("want success=false")
	}
	if len(checked.Diff) != 3 || !checked.Diff[1] {
		t.Errorf("want diff[1]=true, got %v", checked.Diff)
	}

	// double check -> 404
	r3 := httptest.NewRequest("POST", "/api/rounds/round-1/check", bytes.NewReader(checkBody))
	w3 := httptest.NewRecorder()
	h.ServeHTTP(w3, r3)
	if w3.Code != 404 {
		t.Fatalf("double check: want 404 got %d (%s)", w3.Code, w3.Body.String())
	}
	_ = domain.TypeColors
}

func pickWrongColor(cur string) string {
	for _, c := range []string{"red", "blue", "green", "yellow", "purple", "orange"} {
		if c != cur {
			return c
		}
	}
	return "red"
}

type fixedRand struct {
	vals []int
	pos  int
}

func (r *fixedRand) Intn(n int) int {
	v := r.vals[r.pos%len(r.vals)] % n
	r.pos++
	return v
}

type fixedIDs struct {
	ids []string
	pos int
}

func (g *fixedIDs) NewID() string {
	id := g.ids[g.pos%len(g.ids)]
	g.pos++
	return id
}
