package logging

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestStructuredLoggerRedactsSecrets(t *testing.T) {
	t.Setenv("BOT_TOKEN", "123456:secret-token")
	var output bytes.Buffer
	redactor := newRedactor()
	logger := slog.New(newHandler(&output, slog.LevelDebug, formatJSON, redactor))
	logger.Error("Telegram failed", "event", "telegram_failed", "error", errors.New("request used 123456:secret-token"))
	if strings.Contains(output.String(), "secret-token") || !strings.Contains(output.String(), "<redacted>") {
		t.Fatalf("secret was not redacted: %s", output.String())
	}
}

func TestLegacyLogBecomesStructuredError(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(newHandler(&output, slog.LevelDebug, formatJSON, secretRedactor{})).With("service", "test")
	original := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(original) })

	input := "handler.go:240: [PAYMENT] verify_error user=12 error=provider unavailable\n"
	if _, err := (legacyWriter{}).Write([]byte(input)); err != nil {
		t.Fatal(err)
	}
	logged := output.String()
	for _, marker := range []string{`"level":"ERROR"`, `"event":"verify_error"`, `"component":"payment"`, `"source_location":"handler.go:240"`, `"error":"provider unavailable"`} {
		if !strings.Contains(logged, marker) {
			t.Errorf("structured record is missing %s: %s", marker, logged)
		}
	}
}

func TestLegacyEventCombinesOperationWords(t *testing.T) {
	component, event, details := splitLegacyEvent("[PAYMENT] stars order_error user=12 error=failed")
	if component != "payment" || event != "stars_order_error" || details != "user=12 error=failed" {
		t.Fatalf("component=%q event=%q details=%q", component, event, details)
	}
}

func TestNilErrorDoesNotRaiseSeverity(t *testing.T) {
	if level := legacyLevel("payment", "verify_cache_hit", "user=12 error=<nil>"); level != slog.LevelInfo {
		t.Fatalf("level = %s, want INFO", level)
	}
	if level := legacyLevel("telegram", "outgoing", "method=send status=success error=<nil>"); level != slog.LevelDebug {
		t.Fatalf("Telegram level = %s, want DEBUG", level)
	}
}

func TestLoggerFiltersBelowConfiguredLevel(t *testing.T) {
	var output bytes.Buffer
	handler := newHandler(&output, slog.LevelWarn, formatText, secretRedactor{})
	logger := slog.New(handler)
	logger.Info("hidden")
	logger.Warn("visible")
	if strings.Contains(output.String(), "hidden") || !strings.Contains(output.String(), "visible") {
		t.Fatalf("unexpected level filtering: %s", output.String())
	}
}

func TestMultiHandlerRoutesByLevel(t *testing.T) {
	var infoOutput bytes.Buffer
	var debugOutput bytes.Buffer
	handler := multiHandler{handlers: []slog.Handler{
		newHandler(&infoOutput, slog.LevelInfo, formatJSON, secretRedactor{}),
		newHandler(&debugOutput, slog.LevelDebug, formatJSON, secretRedactor{}),
	}}
	record := slog.NewRecord(time.Now(), slog.LevelDebug, "debug event", 0)
	if err := handler.Handle(context.Background(), record); err != nil {
		t.Fatal(err)
	}
	if infoOutput.Len() != 0 || !strings.Contains(debugOutput.String(), "debug event") {
		t.Fatalf("unexpected routing: info=%q debug=%q", infoOutput.String(), debugOutput.String())
	}
}

func TestPanicSourcePointsToFailure(t *testing.T) {
	source := recoveredPanicSource()
	if !strings.Contains(source, "logging_test.go:") {
		t.Fatalf("panic source = %q", source)
	}
}

func recoveredPanicSource() (source string) {
	defer func() {
		if recover() != nil {
			source = panicSource()
		}
	}()
	panic("test failure")
}
