package api_test

import (
	"encoding/json"
	"testing"
)

// 12-factor Ф5: неизменяемый релиз идентифицируем — версия из ldflags
// видна по API (healthz-контракт не тронут).
func TestApiVersionReportsBuild(t *testing.T) {
	mux := newMuxWithVersion(&fakeRand{values: []int{7}}, &fakeIDs{ids: []string{"x"}}, "1.2.3-test")
	rec := doRequest(mux, "GET", "/api/version", "")
	if rec.Code != 200 {
		t.Fatalf("version: want 200 got %d", rec.Code)
	}
	var body struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("version body: %v", err)
	}
	if body.Version != "1.2.3-test" {
		t.Errorf("version: want 1.2.3-test got %q", body.Version)
	}
}
