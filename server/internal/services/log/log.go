package log

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"

	"go.opentelemetry.io/otel/trace"
)

var Logger *slog.Logger

func getTraceID(ctx context.Context) (string, bool) {
	spanContext := trace.SpanContextFromContext(ctx)
	if spanContext.HasTraceID() {
		return spanContext.TraceID().String(), true
	}

	return "", false
}

func configuredLevel(value string) slog.Level {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func shortenPath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	}
	return strings.Join(parts, "/")
}

func init() {
	Logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: configuredLevel(os.Getenv("LOG_LEVEL")),
	}))
}

func log(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	if !Logger.Enabled(ctx, level) {
		return
	}

	_, file, line, ok := runtime.Caller(2)
	r := slog.NewRecord(time.Now(), level, msg, 0)
	for _, attr := range attrs {
		r.AddAttrs(attr)
	}

	if ok {
		r.AddAttrs(slog.String("caller", fmt.Sprintf("%s:%d", shortenPath(file), line)))
	} else {
		r.AddAttrs(slog.String("caller", "unknown"))
	}

	if traceID, found := getTraceID(ctx); found {
		r.AddAttrs(slog.String("trace_id", traceID))
	}

	_ = Logger.Handler().Handle(ctx, r)
}

func Debug(ctx context.Context, msg string, attrs ...slog.Attr) {
	log(ctx, slog.LevelDebug, msg, attrs...)
}

func Info(ctx context.Context, msg string, attrs ...slog.Attr) {
	log(ctx, slog.LevelInfo, msg, attrs...)
}

func Warn(ctx context.Context, msg string, attrs ...slog.Attr) {
	log(ctx, slog.LevelWarn, msg, attrs...)
}

func Error(ctx context.Context, msg string, attrs ...slog.Attr) {
	log(ctx, slog.LevelError, msg, attrs...)
}
