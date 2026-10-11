package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

// newLoggerTo must emit stdout JSON with the required schema on every line.
func TestNewLoggerToEmitsJSON(t *testing.T) {
	var buf bytes.Buffer
	logger := newLoggerTo(&buf)
	logger.Info("listening", "port", "8080")

	var line map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &line); err != nil {
		t.Fatalf("log line is not JSON: %v (%q)", err, buf.String())
	}
	for _, key := range []string{"timestamp", "level", "message", "service.name"} {
		if _, ok := line[key]; !ok {
			t.Errorf("missing key %q in %v", key, line)
		}
	}
	if line["service.name"] != "mempalace" {
		t.Errorf("service.name: want mempalace, got %v", line["service.name"])
	}
	if line["message"] != "listening" {
		t.Errorf("message: want listening, got %v", line["message"])
	}
}
