package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigureRequestLogTeeWritesJSONLines(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	base := slog.New(slog.NewTextHandler(&stdout, nil))
	logPath := filepath.Join(t.TempDir(), "nested", "requests.jsonl")

	logger, closer, err := configureRequestLogTee(base, logPath)
	if err != nil {
		t.Fatalf("configureRequestLogTee() error = %v", err)
	}
	if closer == nil {
		t.Fatal("expected non-nil closer")
	}

	logger.With(slog.String("service", "api")).WithGroup("http").Info(
		"request",
		slog.String("request_id", "req-123"),
		slog.Int("status", 200),
	)
	if closeErr := closer.Close(); closeErr != nil {
		t.Fatalf("Close() error = %v", closeErr)
	}

	if !strings.Contains(stdout.String(), "req-123") {
		t.Fatalf("stdout %q missing req-123", stdout.String())
	}

	raw, err := os.ReadFile(filepath.Clean(logPath))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var line map[string]any
	if unmarshalErr := json.Unmarshal(bytes.TrimSpace(raw), &line); unmarshalErr != nil {
		t.Fatalf("Unmarshal JSON log line: %v (%s)", unmarshalErr, raw)
	}
	if line["msg"] != "request" || line["service"] != "api" {
		t.Fatalf("unexpected JSON log line: %+v", line)
	}
}

func TestConfigureRequestLogTeeNoOpWhenEmpty(t *testing.T) {
	t.Parallel()

	base := slog.New(slog.DiscardHandler)
	got, closer, err := configureRequestLogTee(base, "")
	if err != nil {
		t.Fatalf("configureRequestLogTee(\"\") error = %v", err)
	}
	if closer != nil || got != base {
		t.Fatal("expected base logger and nil closer when path is empty")
	}
}
