package infra_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"mempalace/internal/infra/logging"
)

// Every stdout line must carry timestamp, lowercase level, message and
// the flat service.name key; default slog keys time/msg must be gone.
func TestJSONHandlerEmitsRequiredFields(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(logging.JSONHandler(&buf)).With("service.name", logging.ServiceName)
	logger.Info("hello", "method", "GET")

	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &line); err != nil {
		t.Fatalf("log line is not JSON: %v (%q)", err, buf.String())
	}
	for _, key := range []string{"timestamp", "level", "message", "service.name"} {
		if _, ok := line[key]; !ok {
			t.Errorf("missing key %q in %v", key, line)
		}
	}
	for _, banned := range []string{"time", "msg"} {
		if _, ok := line[banned]; ok {
			t.Errorf("banned default key %q present in %v", banned, line)
		}
	}
	if line["level"] != "info" {
		t.Errorf("level: want lowercase info, got %v", line["level"])
	}
	if line["message"] != "hello" {
		t.Errorf("message: want hello, got %v", line["message"])
	}
	if line["service.name"] != "mempalace" {
		t.Errorf("service.name: want mempalace, got %v", line["service.name"])
	}
	stamp, _ := line["timestamp"].(string)
	if _, err := time.Parse(time.RFC3339Nano, stamp); err != nil {
		t.Errorf("timestamp: want RFC3339Nano, got %q (%v)", stamp, err)
	}
}

func TestJSONHandlerLowercasesWarn(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(logging.JSONHandler(&buf))
	logger.Warn("slow")

	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &line); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	if line["level"] != "warn" {
		t.Errorf("level: want warn, got %v", line["level"])
	}
}
