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

func TestRevenueStatsSeparatesDollarPaymentsAndStars(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	payments := []struct {
		reference, token, amount, status string
	}{
		{"USDC-1", "USDC", "10", "paid"},
		{"USDT-1", "USDT", "15", "paid"},
		{"XTR-1", "XTR", "5000", "paid"},
		{"PENDING-1", "USDC", "99", "pending"},
	}
	for _, payment := range payments {
		if _, err := database.sql.ExecContext(ctx, `INSERT INTO payments (telegram_user_id, plan_slug, reference_no, token, amount, status, paid_at) VALUES (1, '1m', ?, ?, ?, ?, '')`, payment.reference, payment.token, payment.amount, payment.status); err != nil {
			t.Fatal(err)
		}
	}

	revenue, err := database.RevenueStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if revenue.DollarTotal != "25.00" || revenue.StarsTotal != 5000 || revenue.StarsDollarEquivalent != "65.00" || revenue.PaymentCount != 3 {
		t.Fatalf("revenue = %+v", revenue)
	}
}

func TestStarsOrderRecordsInvoiceLifecycleAndFailures(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)

	if err := database.SaveStarsOrder(ctx, StarsOrder{Payload: "paid-order", UserID: 1001, PlanSlug: "1m", AmountStars: 10, Status: "pending"}); err != nil {
		t.Fatal(err)
	}
	if err := database.MarkStarsOrderInvoiceSent(ctx, "paid-order", 77); err != nil {
		t.Fatal(err)
	}
	if err := database.MarkStarsOrderPreCheckoutApproved(ctx, "paid-order"); err != nil {
		t.Fatal(err)
	}
	if err := database.MarkStarsOrderPaid(ctx, "paid-order", "charge-1"); err != nil {
		t.Fatal(err)
	}
	paid, err := database.StarsOrderByPayload(ctx, "paid-order")
	if err != nil {
		t.Fatal(err)
	}
	if paid.Status != "paid" || paid.InvoiceMessageID != 77 || paid.TelegramPaymentChargeID != "charge-1" || paid.FailureReason != "" {
		t.Fatalf("paid Stars order = %+v", paid)
	}
	if err := database.MarkStarsOrderPreCheckoutRejected(ctx, "paid-order", "duplicate checkout"); err != nil {
		t.Fatal(err)
	}
	paid, err = database.StarsOrderByPayload(ctx, "paid-order")
	if err != nil {
		t.Fatal(err)
	}
	if paid.Status != "paid" || paid.FailureReason != "" {
		t.Fatalf("a late checkout rejection changed a paid Stars order: %+v", paid)
	}

	if err := database.SaveStarsOrder(ctx, StarsOrder{Payload: "failed-order", UserID: 1001, PlanSlug: "1m", AmountStars: 10, Status: "pending"}); err != nil {
		t.Fatal(err)
	}
	if err := database.MarkStarsOrderFailed(ctx, "failed-order", "telegram unavailable"); err != nil {
		t.Fatal(err)
	}
	failed, err := database.StarsOrderByPayload(ctx, "failed-order")
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != "invoice_failed" || failed.FailureReason != "telegram unavailable" {
		t.Fatalf("failed Stars order = %+v", failed)
	}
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

func TestUserLanguageIsStoredPerUser(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)

	if err := database.SetUserLanguage(ctx, 1001, "DE"); err != nil {
		t.Fatal(err)
	}
	if err := database.SetUserLanguage(ctx, 1002, "fr"); err != nil {
		t.Fatal(err)
	}
	for userID, want := range map[int64]string{1001: "de", 1002: "fr", 1003: ""} {
		got, err := database.UserLanguage(ctx, userID)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("user %d language = %q, want %q", userID, got, want)
		}
	}
}

func TestLocalizedSettingUsesRequestedLanguageAndLegacyFallback(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	if err := database.SetSetting(ctx, "description", "legacy"); err != nil {
		t.Fatal(err)
	}
	if err := database.SetLocalizedSetting(ctx, "description", "source", "en", map[string]string{"en": "English", "de": "Deutsch"}); err != nil {
		t.Fatal(err)
	}
	got, err := database.LocalizedSetting(ctx, "description", "de", "fallback")
	if err != nil || got != "Deutsch" {
		t.Fatalf("German localized setting = %q, err=%v", got, err)
	}
	got, err = database.LocalizedSetting(ctx, "description", "fr", "fallback")
	if err != nil || got != "English" {
		t.Fatalf("missing locale fallback = %q, err=%v", got, err)
	}
}

func TestSetLocalizedSettingDoesNotPartiallyWriteInvalidValues(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	if err := database.SetSetting(ctx, "description", "original"); err != nil {
		t.Fatal(err)
	}
	err := database.SetLocalizedSetting(ctx, "description", "replacement", "en", map[string]string{"en": "replacement", "de": ""})
	if err == nil {
		t.Fatal("expected invalid localized setting error")
	}
	got, getErr := database.Setting(ctx, "description", "")
	if getErr != nil || got != "original" {
		t.Fatalf("source after failed transaction = %q, err=%v", got, getErr)
	}
}
