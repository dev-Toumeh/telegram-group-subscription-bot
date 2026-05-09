package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func openDBForTest(t *testing.T) *DB {
	t.Helper()
	database, err := Open(filepath.Join(t.TempDir(), "bot.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestVisitStatsCountOnlyRecordedStarts(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)

	user := User{TelegramID: 1001, Username: "mario", FirstName: "Mario", LanguageCode: "ar"}
	if err := database.UpsertUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	total, unique, err := database.VisitStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 || unique != 0 {
		t.Fatalf("stats before /start = total %d unique %d, want 0/0", total, unique)
	}

	if err := database.RecordStart(ctx, user.TelegramID); err != nil {
		t.Fatal(err)
	}
	if err := database.UpsertUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	total, unique, err = database.VisitStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || unique != 1 {
		t.Fatalf("stats after one /start = total %d unique %d, want 1/1", total, unique)
	}

	users, err := database.StartedUsers(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || !strings.Contains(users[0], "starts:1") {
		t.Fatalf("started users after metadata update = %#v, want starts:1", users)
	}

	if err := database.RecordStart(ctx, user.TelegramID); err != nil {
		t.Fatal(err)
	}
	total, unique, err = database.VisitStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || unique != 1 {
		t.Fatalf("stats after second /start = total %d unique %d, want 2/1", total, unique)
	}
}
