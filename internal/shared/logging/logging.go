package logging

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

const (
	formatText = "text"
	formatJSON = "json"
)

// Configure installs the process-wide structured logger and bridges existing
// standard-library log calls into the same output contract.
func Configure(service string) error {
	level, err := parseLevel(os.Getenv("LOG_LEVEL"))
	if err != nil {
		return err
	}
	format := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_FORMAT")))
	if format == "" {
		format = formatText
		if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
			format = formatJSON
		}
	}
	if format != formatText && format != formatJSON {
		return errors.New("LOG_FORMAT must be text or json")
	}
	service = strings.TrimSpace(service)
	if service == "" {
		return errors.New("log service name is required")
	}
	redactor := newRedactor()
	logger := slog.New(newHandler(os.Stdout, level, format, redactor)).With("service", service)
	if environment := strings.TrimSpace(os.Getenv("APP_ENV")); environment != "" {
		logger = logger.With("environment", environment)
	}
	slog.SetDefault(logger)
	log.SetFlags(log.Lshortfile)
	log.SetOutput(legacyWriter{})
	return nil
}

func newHandler(output io.Writer, level slog.Level, format string, redactor secretRedactor) slog.Handler {
	options := &slog.HandlerOptions{AddSource: true, Level: level, ReplaceAttr: redactor.replaceAttr}
	if format == formatJSON {
		return slog.NewJSONHandler(output, options)
	}
	return slog.NewTextHandler(output, options)
}

type legacyWriter struct{}

func (legacyWriter) Write(content []byte) (int, error) {
	source, message := splitLegacySource(strings.TrimSpace(string(content)))
	if err := writeEvent(source, message); err != nil {
		return 0, err
	}
	return len(content), nil
}

// Eventf converts the bot's existing component/event format into a structured
// slog record while preserving the actual calling file and line.
func Eventf(format string, args ...any) {
	_, file, line, ok := runtime.Caller(1)
	source := "unknown"
	if ok {
		source = fmt.Sprintf("%s:%d", filepath.Base(file), line)
	}
	_ = writeEvent(source, fmt.Sprintf(format, args...))
}

func writeEvent(source, message string) error {
	component, event, details := splitLegacyEvent(message)
	level := legacyLevel(component, event, details)
	attributes := []slog.Attr{
		slog.String("event", event),
		slog.String("component", component),
		slog.String("source_location", source),
	}
	if details != "" {
		attributes = append(attributes, slog.String("details", details))
	}
	if level >= slog.LevelError {
		if reason := legacyError(details); reason != "" {
			attributes = append(attributes, slog.String("error", reason))
		}
	}
	record := slog.NewRecord(time.Now(), level, strings.ReplaceAll(event, "_", " "), 0)
	record.AddAttrs(attributes...)
	ctx := context.Background()
	handler := slog.Default().Handler()
	if !handler.Enabled(ctx, level) {
		return nil
	}
	if err := handler.Handle(ctx, record); err != nil {
		return err
	}
	return nil
}

func splitLegacySource(value string) (string, string) {
	separator := strings.Index(value, ": ")
	if separator < 0 {
		return "unknown", value
	}
	return strings.TrimSpace(value[:separator]), strings.TrimSpace(value[separator+2:])
}

func splitLegacyEvent(value string) (component, event, details string) {
	component = "application"
	if strings.HasPrefix(value, "[") {
		if end := strings.Index(value, "]"); end > 1 {
			component = strings.ToLower(strings.TrimSpace(value[1:end]))
			value = strings.TrimSpace(value[end+1:])
		}
	}
	fields := strings.Fields(value)
	eventFields := make([]string, 0, 2)
	detailStart := 0
	for index, field := range fields {
		if strings.Contains(field, "=") {
			detailStart = index
			break
		}
		eventFields = append(eventFields, field)
		detailStart = index + 1
	}
	if len(eventFields) == 0 && len(fields) > 0 {
		key, fieldValue, found := strings.Cut(fields[0], "=")
		if found && key == "kind" && fieldValue != "" {
			event = fieldValue
		} else if found {
			event = key
		}
	} else {
		event = strings.Join(eventFields, "_")
	}
	if event == "" {
		event = "legacy_log"
	}
	if detailStart < len(fields) {
		details = strings.Join(fields[detailStart:], " ")
	}
	return component, event, details
}

func legacyLevel(component, event, details string) slog.Level {
	value := strings.ToLower(component + " " + event + " " + details)
	reason := legacyError(details)
	if component == "telegram_raw" || component == "telegram" {
		if strings.Contains(strings.ToLower(details), "status=warning") {
			return slog.LevelWarn
		}
		if reason == "" || reason == "<nil>" {
			return slog.LevelDebug
		}
		return slog.LevelError
	}
	if reason != "" && reason != "<nil>" {
		return slog.LevelError
	}
	for _, marker := range []string{"_error", "failed", "failure", "fatal", "panic"} {
		if strings.Contains(value, marker) {
			return slog.LevelError
		}
	}
	for _, marker := range []string{"invalid", "missing", "incomplete", "unavailable", "fallback", "disabled", "blocked", "reject"} {
		if strings.Contains(value, marker) {
			return slog.LevelWarn
		}
	}
	return slog.LevelInfo
}

func legacyError(details string) string {
	if index := strings.Index(details, "error="); index >= 0 {
		return strings.Trim(strings.TrimSpace(details[index+len("error="):]), "\"")
	}
	return ""
}

func parseLevel(value string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, errors.New("LOG_LEVEL must be debug, info, warn, or error")
	}
}

// DebugEnabled reports whether verbose Telegram and payment diagnostics should
// be enabled with the logger.
func DebugEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("LOG_LEVEL")), "debug")
}

type secretRedactor struct {
	values []string
}

func newRedactor() secretRedactor {
	keys := []string{"BOT_TOKEN", "BOT_CONFIG_API_TOKEN", "BINANCE_API_KEY", "BINANCE_API_SECRET", "TON_API_KEY"}
	redactor := secretRedactor{}
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); len(value) >= 8 {
			redactor.values = append(redactor.values, value)
		}
	}
	return redactor
}

func (redactor secretRedactor) replaceAttr(_ []string, attr slog.Attr) slog.Attr {
	switch attr.Value.Kind() {
	case slog.KindString:
		attr.Value = slog.StringValue(redactor.redact(attr.Value.String()))
	case slog.KindAny:
		if err, ok := attr.Value.Any().(error); ok {
			attr.Value = slog.StringValue(redactor.redact(err.Error()))
		}
	}
	return attr
}

func (redactor secretRedactor) redact(value string) string {
	for _, secret := range redactor.values {
		value = strings.ReplaceAll(value, secret, "<redacted>")
	}
	return value
}

// LogPanic records a concise panic at normal levels and includes the full stack
// only when debug logging is enabled.
func LogPanic(component string, recovered any) {
	attributes := []slog.Attr{
		slog.String("event", "process_panic"),
		slog.String("component", component),
		slog.Any("panic", recovered),
		slog.String("error_source", panicSource()),
	}
	if slog.Default().Enabled(context.Background(), slog.LevelDebug) {
		attributes = append(attributes, slog.String("stack", string(debug.Stack())))
	}
	slog.LogAttrs(context.Background(), slog.LevelError, "process panicked", attributes...)
}

func panicSource() string {
	callers := make([]uintptr, 32)
	count := runtime.Callers(3, callers)
	frames := runtime.CallersFrames(callers[:count])
	panicFrameSeen := false
	for {
		frame, more := frames.Next()
		if frame.Function == "runtime.gopanic" {
			panicFrameSeen = true
		} else if panicFrameSeen && !strings.HasPrefix(frame.Function, "runtime.") {
			return fmt.Sprintf("%s:%d", frame.File, frame.Line)
		}
		if !more {
			break
		}
	}
	return "unknown"
}
