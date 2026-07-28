package demobot

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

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
