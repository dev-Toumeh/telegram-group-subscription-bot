package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestActiveSubscriptionReturnsOnlyUnexpiredActiveSubscription(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	now := time.Date(2026, 6, 14, 12, 0, 0, 0, time.UTC)

	if err := database.UpsertSubscription(ctx, 1001, "1m", now.AddDate(0, 0, -5), now.AddDate(0, 0, 5)); err != nil {
		t.Fatal(err)
	}
	subscription, ok, err := database.ActiveSubscription(ctx, 1001, now)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("active subscription not found")
	}
	if subscription.UserID != 1001 || subscription.PlanSlug != "1m" {
		t.Fatalf("subscription = %+v", subscription)
	}

	if err := database.UpsertSubscription(ctx, 1002, "1m", now.AddDate(0, 0, -10), now.AddDate(0, 0, -1)); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := database.ActiveSubscription(ctx, 1002, now); err != nil {
		t.Fatal(err)
	} else if ok {
		t.Fatal("expired subscription returned as active")
	}
}

func TestRecoveryInviteIsBoundToUserAndTracksUse(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	expiresAt := time.Now().UTC().AddDate(0, 6, 0)
	link := "https://t.me/+recovery-test"

	if err := database.SaveRecoveryInvite(ctx, link, 1001, "6m", expiresAt); err != nil {
		t.Fatal(err)
	}
	invite, ok, err := database.RecoveryInvite(ctx, link)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("recovery invite not found")
	}
	if invite.UserID != 1001 || invite.PlanSlug != "6m" || invite.UsedAt != "" {
		t.Fatalf("recovery invite = %+v", invite)
	}

	if err := database.MarkRecoveryInviteUsed(ctx, link); err != nil {
		t.Fatal(err)
	}
	invite, ok, err = database.RecoveryInvite(ctx, link)
	if err != nil || !ok {
		t.Fatalf("used recovery invite lookup: ok=%v err=%v", ok, err)
	}
	if invite.UsedAt == "" {
		t.Fatal("used recovery invite has empty used_at")
	}
}
