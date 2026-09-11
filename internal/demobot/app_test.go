package demobot

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"

	normalbot "wiki-subscription/internal/bot"
	"wiki-subscription/internal/db"
)

func TestManagerCreatesIsolatedAndExpiredSessions(t *testing.T) {
	root := t.TempDir()
	template := filepath.Join(root, "template.db")
	if err := ensureTemplate(context.Background(), template); err != nil {
		t.Fatal(err)
	}
	m := &manager{cfg: config{Token: "123456:test-token", ChannelID: "-1001", TemplatePath: template, SessionsDir: filepath.Join(root, "sessions"), SessionTTL: time.Minute, Plans: map[string]string{"1m": "10", "3m": "20", "6m": "30"}}, sessions: map[int64]*session{}, newRuntime: func(context.Context, normalbot.DemoRuntimeOptions) (*normalbot.App, error) { return nil, nil }}
	if err := os.MkdirAll(m.cfg.SessionsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	first, err := m.forUser(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.forUser(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if first.dbPath == second.dbPath {
		t.Fatal("expected separate databases")
	}

	expired := m.expired(first.createdAt.Add(2 * time.Minute))
	if len(expired) != 2 {
		t.Fatalf("expired sessions = %d, want 2", len(expired))
	}
	for _, s := range expired {
		if s.runtime != nil {
			_ = s.runtime.CloseDemoRuntime()
		}
		_ = s.db.Close()
		_ = os.Remove(s.dbPath)
	}
}

func TestLoadConfigUsesSharedEnvironmentAndDemoDefaults(t *testing.T) {
	t.Setenv("BOT_TOKEN", "123456:test-token")
	t.Setenv("OWNER_ID", "123456")
	t.Setenv("PRIVATE_CHANNEL_ID", "-100123456")
	for _, key := range []string{"DEMO_TEMPLATE_DB_PATH", "DEMO_SESSIONS_DIR", "DEMO_SESSION_TTL", "DEMO_PLAN_1M", "DEMO_PLAN_3M", "DEMO_PLAN_6M"} {
		t.Setenv(key, "")
	}

	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ChannelID != "-100123456" {
		t.Fatalf("channel = %q", cfg.ChannelID)
	}
	if cfg.TemplatePath != "./data/demo-template.db" || cfg.SessionsDir != "./data/demo-sessions" {
		t.Fatalf("session paths = (%q, %q)", cfg.TemplatePath, cfg.SessionsDir)
	}
	if cfg.SessionTTL != 30*time.Minute {
		t.Fatalf("session TTL = %s", cfg.SessionTTL)
	}
	if cfg.Plans["1m"] != "10" || cfg.Plans["3m"] != "20" || cfg.Plans["6m"] != "30" {
		t.Fatalf("default plans = %#v", cfg.Plans)
	}
}

func TestUSDTPaymentUsesDemoConfirmationCallbacks(t *testing.T) {
	keyboard, ok := usdtDemoKeyboard("en", "3m").(*models.InlineKeyboardMarkup)
	if !ok {
		t.Fatal("USDT demo keyboard is not inline")
	}
	if got := keyboard.InlineKeyboard[0][0].CallbackData; got != "demo:usdt:wallet:3m" {
		t.Fatalf("wallet callback = %q", got)
	}
	if got := keyboard.InlineKeyboard[1][0].CallbackData; got != "demo:confirm:usdt:3m" {
		t.Fatalf("check callback = %q", got)
	}
	if got := keyboard.InlineKeyboard[2][0].CallbackData; got != "menu:main" {
		t.Fatalf("menu callback = %q", got)
	}
}

func TestUSDTPaymentTextShowsDummyTransferData(t *testing.T) {
	message := usdtDemoPaymentText("en", "3m", "20", 1234)
	for _, value := range []string{
		"💵 USDT payment on TON",
		"🗓️ Subscribe 3 Months",
		"Amount: 20 USDT",
		"Send USDT on the TON network to the following address:",
		"<code>UQBA7D0VvGQ5MzDnKj8nF3pYx6tR2cW9aH4sL1eJ0uI5oPkQ</code>",
		"<code>SGB-1234-",
	} {
		if !strings.Contains(message, value) {
			t.Fatalf("USDT demo payment text is missing %q: %q", value, message)
		}
	}
	if strings.Contains(message, "DEMO") || strings.Contains(message, "No real wallet transfer") {
		t.Fatalf("USDT demo payment text exposes demo wording: %q", message)
	}
}

func TestStarsDemoCheckoutLooksLikePaymentAndUsesInternalConfirmation(t *testing.T) {
	message := starsDemoPaymentText("en", "1m", "10")
	for _, value := range []string{"⭐ <b>", "Subscribe 1 Month", "Amount: <b>10 ⭐</b>"} {
		if !strings.Contains(message, value) {
			t.Fatalf("Stars demo checkout is missing %q: %q", value, message)
		}
	}
	keyboard, ok := starsDemoKeyboard("en", "1m", "10").(*models.InlineKeyboardMarkup)
	if !ok {
		t.Fatal("Stars demo keyboard is not inline")
	}
	if got := keyboard.InlineKeyboard[0][0].Text; got != "⭐ Pay 10 Stars" {
		t.Fatalf("Stars payment button = %q", got)
	}
	if got := keyboard.InlineKeyboard[0][0].CallbackData; got != "demo:confirm:stars:1m" {
		t.Fatalf("Stars confirmation callback = %q", got)
	}
	if len(keyboard.InlineKeyboard) != 1 {
		t.Fatalf("Stars demo checkout has %d button rows, want only the payment button", len(keyboard.InlineKeyboard))
	}
}

func TestTemplateUpdatesApplyOnlyToNewSessions(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	template := filepath.Join(root, "template.db")
	if err := ensureTemplate(ctx, template); err != nil {
		t.Fatal(err)
	}
	templateDB, err := db.Open(template)
	if err != nil {
		t.Fatal(err)
	}
	if err := templateDB.SetSetting(ctx, "landing_page_description:en", "first"); err != nil {
		t.Fatal(err)
	}
	if err := templateDB.Checkpoint(ctx); err != nil {
		t.Fatal(err)
	}
	if err := templateDB.Close(); err != nil {
		t.Fatal(err)
	}

	m := &manager{cfg: config{TemplatePath: template, SessionsDir: filepath.Join(root, "sessions"), SessionTTL: time.Minute}, sessions: map[int64]*session{}, newRuntime: func(context.Context, normalbot.DemoRuntimeOptions) (*normalbot.App, error) { return nil, nil }}
	if err := os.MkdirAll(m.cfg.SessionsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	first, err := m.forUser(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}

	templateDB, err = db.Open(template)
	if err != nil {
		t.Fatal(err)
	}
	if err := templateDB.SetSetting(ctx, "landing_page_description:en", "second"); err != nil {
		t.Fatal(err)
	}
	if err := templateDB.Checkpoint(ctx); err != nil {
		t.Fatal(err)
	}
	if err := templateDB.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := m.forUser(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}

	value, err := first.db.Setting(ctx, "landing_page_description:en", "")
	if err != nil || value != "first" {
		t.Fatalf("first session value = %q, err=%v", value, err)
	}
	value, err = second.db.Setting(ctx, "landing_page_description:en", "")
	if err != nil || value != "second" {
		t.Fatalf("second session value = %q, err=%v", value, err)
	}
}
