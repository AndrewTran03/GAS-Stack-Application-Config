package log

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

func useTestLogger(t *testing.T, level slog.Level) *bytes.Buffer {
	t.Helper()

	original := Logger
	buffer := &bytes.Buffer{}
	Logger = slog.New(slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: level}))
	t.Cleanup(func() {
		Logger = original
	})
	return buffer
}

func decodeRecord(t *testing.T, data []byte) map[string]any {
	t.Helper()

	var record map[string]any
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatalf("decoded log record: %v", err)
	}
	return record
}

func TestConfiguredLevel(t *testing.T) {
	testCases := []struct {
		input    string
		expected slog.Level
	}{
		{input: "debug", expected: slog.LevelDebug},
		{input: " INFO ", expected: slog.LevelInfo},
		{input: "warn", expected: slog.LevelWarn},
		{input: "ERROR", expected: slog.LevelError},
		{input: "invalid", expected: slog.LevelInfo},
		{input: "", expected: slog.LevelInfo},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			if actual := configuredLevel(tc.input); actual != tc.expected {
				t.Fatalf("configuredLevel(%q) = %s, want %s", tc.input, actual, tc.expected)
			}
		})
	}
}

func TestDebugRespectsConfiguredLevel(t *testing.T) {
	buffer := useTestLogger(t, slog.LevelInfo)
	Debug(context.Background(), "hidden debug message")
	if buffer.Len() != 0 {
		t.Fatalf("debug record was emitted at info level: %s", buffer.String())
	}

	Logger = slog.New(slog.NewJSONHandler(buffer, &slog.HandlerOptions{Level: slog.LevelDebug}))
	Debug(context.Background(), "visible debug message")
	record := decodeRecord(t, buffer.Bytes())
	if record["msg"] != "visible debug message" {
		t.Fatalf("msg = %v, want visible debug message", record["msg"])
	}
}

func TestInfoIncludesAttributesCallerAndTraceID(t *testing.T) {
	buffer := useTestLogger(t, slog.LevelInfo)
	traceID := trace.TraceID{1, 2, 3, 4}
	spanID := trace.SpanID{5, 6, 7, 8}
	spanContext := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID,
		SpanID:  spanID,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), spanContext)

	Info(ctx, "structured message", slog.String("client", "test-client"), slog.Int("count", 2))
	record := decodeRecord(t, buffer.Bytes())

	if record["msg"] != "structured message" {
		t.Fatalf("msg = %v, want structured message", record["msg"])
	}
	if record["client"] != "test-client" {
		t.Fatalf("client = %v, want test-client", record["client"])
	}
	if record["count"] != float64(2) {
		t.Fatalf("count = %v, want 2", record["count"])
	}
	if record["trace_id"] != traceID.String() {
		t.Fatalf("trace_id = %v, want %s", record["trace_id"], traceID.String())
	}

	caller, ok := record["caller"].(string)
	if !ok || !strings.HasPrefix(caller, "log/log_test.go:") {
		t.Fatalf("caller = %v, want log/log_test.go:<line>", record["caller"])
	}
}

func TestInfoWithoutSpanOmitsTraceID(t *testing.T) {
	buffer := useTestLogger(t, slog.LevelInfo)
	Info(context.Background(), "message without trace")
	record := decodeRecord(t, buffer.Bytes())
	if _, found := record["trace_id"]; found {
		t.Fatalf("unexpected trace_id in record: %v", record["trace_id"])
	}
}
