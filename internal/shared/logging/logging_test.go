package logging

import (
	"bytes"
	"errors"
	"log"
	"log/slog"
	"os"
	"strings"
	"testing"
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

func TestExpectedTelegramFallbackIsWarning(t *testing.T) {
	details := `method=EditMessageText(html) status=warning error="bad request: there is no text in the message to edit"`
	if level := legacyLevel("telegram", "outgoing", details); level != slog.LevelWarn {
		t.Fatalf("Telegram fallback level = %s, want WARN", level)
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

func TestLegacyEventRespectsConfiguredLevel(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(newHandler(&output, slog.LevelWarn, formatJSON, secretRedactor{}))
	original := slog.Default()
	slog.SetDefault(logger)
	t.Cleanup(func() { slog.SetDefault(original) })

	if err := writeEvent("app.go:1", "[APP] starting bot status=ready"); err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Fatalf("INFO event bypassed WARN filter: %s", output.String())
	}
}

func TestConfigureDoesNotCreateLogFiles(t *testing.T) {
	originalDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(originalDirectory) })
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("LOG_FORMAT", "json")
	original := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(original)
		log.SetOutput(os.Stderr)
	})
	if err := Configure("test"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("logs"); !os.IsNotExist(err) {
		t.Fatalf("logger created a logs directory: %v", err)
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
