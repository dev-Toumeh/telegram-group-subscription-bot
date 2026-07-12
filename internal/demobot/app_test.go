package demobot

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestManagerCreatesIsolatedAndExpiredSessions(t *testing.T) {
	root := t.TempDir()
	template := filepath.Join(root, "template.db")
	if err := ensureTemplate(context.Background(), template); err != nil {
		t.Fatal(err)
	}
	m := &manager{cfg: config{TemplatePath: template, SessionsDir: filepath.Join(root, "sessions"), SessionTTL: time.Minute}, sessions: map[int64]*session{}}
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
		_ = s.db.Close()
		_ = os.Remove(s.dbPath)
	}
}
