package db

import (
	"context"
	"errors"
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
	if _, err := database.FulfillPayment(ctx, PaymentRecord{UserID: 1001, PlanSlug: "1m", Token: "XTR", Amount: "10"}, 1, ClaimStarsOrder("paid-order", "charge-1"), time.Now()); err != nil {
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
	if err != nil || got != "source" {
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

func TestExtendSubscription(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	extend := func(slug string, months int, at, want time.Time) {
		t.Helper()
		got, err := database.ExtendSubscription(ctx, 1001, slug, months, at)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Equal(want) {
			t.Fatalf("expiry = %s, want %s", got, want)
		}
		saved, ok, err := database.ActiveSubscription(ctx, 1001, at)
		if err != nil || !ok || saved.ExpiresAt != want.Format(time.RFC3339) || saved.PlanSlug != slug {
			t.Fatalf("saved subscription = %+v, ok=%v, err=%v", saved, ok, err)
		}
	}

	extend("6m", 6, now, now.AddDate(0, 6, 0))
	// An early renewal keeps the remaining time.
	extend("1m", 1, now.AddDate(0, 1, 0), now.AddDate(0, 7, 0))
	// A lapsed subscription restarts from the payment date.
	later := now.AddDate(1, 0, 0)
	extend("3m", 3, later, later.AddDate(0, 3, 0))
}

func openOrder(t *testing.T, database *DB, comment, slug string) CryptoOrder {
	t.Helper()
	order, err := database.OpenCryptoOrder(context.Background(), CryptoOrder{Comment: comment, Method: MethodUSDT, UserID: 1001, PlanSlug: slug, Amount: "10"}, time.Now().Add(-12*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return order
}

func TestReopeningCryptoOrderKeepsCommentAndEarlierOrders(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	openOrder(t, database, "first", "1m")
	if got := openOrder(t, database, "second", "1m"); got.Comment != "first" {
		t.Fatalf("reopened comment = %q, want first", got.Comment)
	}
	if got := openOrder(t, database, "other-plan", "3m"); got.Comment != "other-plan" {
		t.Fatalf("other plan comment = %q", got.Comment)
	}
	orders, err := database.PendingCryptoOrders(ctx, 1001, MethodUSDT, time.Now().Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 2 || orders[0].Comment != "other-plan" || orders[1].Comment != "first" {
		t.Fatalf("pending orders = %+v", orders)
	}

	lastMonth := time.Now().UTC().AddDate(0, -1, 0).Format(time.RFC3339)
	if _, err := database.sql.ExecContext(ctx, `UPDATE crypto_orders SET created_at=?`, lastMonth); err != nil {
		t.Fatal(err)
	}
	renewal := openOrder(t, database, "renewal", "1m")
	createdAt, err := time.Parse(time.RFC3339, renewal.CreatedAt)
	if err != nil || renewal.Comment != "renewal" || time.Since(createdAt) > time.Hour {
		t.Fatalf("renewal = %+v, err=%v", renewal, err)
	}
}

func TestOrdersFromOlderReleasesAreImported(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "bot.db")
	database, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	firstOrder := time.Now().UTC().AddDate(0, -1, 0).Format(time.RFC3339)
	if _, err := database.sql.ExecContext(ctx, `INSERT INTO usdt_orders (telegram_user_id, plan_slug, amount_usdt, comment, status, created_at, updated_at) VALUES (1001, '1m', '10', 'legacy', 'pending', ?, ?)`, firstOrder, now); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := database.Close(); err != nil {
			t.Fatal(err)
		}
		if database, err = Open(path); err != nil {
			t.Fatal(err)
		}
	}
	defer database.Close()
	orders, err := database.PendingCryptoOrders(ctx, 1001, MethodUSDT, time.Now().Add(-24*time.Hour))
	if err != nil || len(orders) != 1 || orders[0].Comment != "legacy" || orders[0].Amount != "10" {
		t.Fatalf("imported orders = %+v, err=%v", orders, err)
	}
}

func TestOrderIsFulfilledOnlyOnce(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	openOrder(t, database, "code", "1m")
	if err := database.SaveStarsOrder(ctx, StarsOrder{UserID: 1001, PlanSlug: "1m", AmountStars: 10, Payload: "code", Status: "precheckout_rejected"}); err != nil {
		t.Fatal(err)
	}
	for method, claim := range map[string]OrderClaim{
		"USDT":  ClaimCryptoOrder("code", "tx"),
		"Stars": ClaimStarsOrder("code", "charge"),
	} {
		results := make(chan error, 2)
		for range 2 {
			go func() {
				_, err := database.FulfillPayment(ctx, PaymentRecord{UserID: 1001, PlanSlug: "1m", Amount: "10"}, 1, claim, time.Now())
				results <- err
			}()
		}
		first, second := <-results, <-results
		if first != nil {
			first, second = second, first
		}
		if first != nil || !errors.Is(second, ErrOrderNotPayable) {
			t.Errorf("%s results = %v, %v; want one success and one ErrOrderNotPayable", method, first, second)
		}
	}
	var payments int
	if err := database.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments`).Scan(&payments); err != nil || payments != 2 {
		t.Fatalf("payments = %d, err=%v; want one per order", payments, err)
	}
}

func TestFailedFulfillmentCanBeRepeated(t *testing.T) {
	ctx := context.Background()
	database := openDBForTest(t)
	openOrder(t, database, "code", "1m")
	if _, err := database.sql.ExecContext(ctx, `CREATE TRIGGER fail BEFORE INSERT ON subscriptions BEGIN SELECT RAISE(ABORT, 'disk problem'); END`); err != nil {
		t.Fatal(err)
	}
	fulfill := func() error {
		_, err := database.FulfillPayment(ctx, PaymentRecord{UserID: 1001, PlanSlug: "1m", Token: "USDT", Amount: "10"}, 1, ClaimCryptoOrder("code", "tx"), time.Now())
		return err
	}
	if err := fulfill(); err == nil || errors.Is(err, ErrOrderNotPayable) {
		t.Fatalf("first attempt error = %v, want the save failure", err)
	}
	revenue, err := database.RevenueStats(ctx)
	if err != nil || revenue.PaymentCount != 0 {
		t.Fatalf("payments after failure = %d, err=%v", revenue.PaymentCount, err)
	}
	if _, err := database.sql.ExecContext(ctx, `DROP TRIGGER fail`); err != nil {
		t.Fatal(err)
	}
	if err := fulfill(); err != nil {
		t.Fatalf("second attempt error = %v", err)
	}
	if _, ok, err := database.ActiveSubscription(ctx, 1001, time.Now()); err != nil || !ok {
		t.Fatalf("subscription active = %v, err=%v", ok, err)
	}
}
