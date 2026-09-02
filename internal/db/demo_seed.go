package db

import (
	"context"
	"fmt"
	"time"
)

const demoSeedVersion = "1"

// SeedDemoData adds stable showcase records to a demo template. Reserved user
// IDs keep these records separate from the real user testing the copied
// session database. The version marker makes seeding safe on every startup.
func (db *DB) SeedDemoData(ctx context.Context) error {
	current, err := db.Setting(ctx, "demo_seed_version", "")
	if err != nil {
		return err
	}
	if current == demoSeedVersion {
		return nil
	}

	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	type demoUser struct {
		id                    int64
		username, first, last string
		language              string
		startCount            int
		firstSeenDaysAgo      int
	}
	users := []demoUser{
		{900100001, "sarah_media", "Sarah", "Miller", "en", 4, 31},
		{900100002, "omar_daily", "Omar", "Khalil", "ar", 3, 27},
		{900100003, "lena_private", "Lena", "Fischer", "de", 2, 24},
		{900100004, "lucia_plus", "Lucia", "Garcia", "es", 3, 20},
		{900100005, "antoine_club", "Antoine", "Martin", "fr", 2, 18},
		{900100006, "mario_vip", "Mario", "Rossi", "en", 1, 14},
		{900100007, "noor_archive", "Noor", "Haddad", "ar", 4, 11},
		{900100008, "alex_media", "Alex", "Johnson", "en", 2, 7},
	}
	for _, user := range users {
		firstSeen := now.AddDate(0, 0, -user.firstSeenDaysAgo)
		lastSeen := now.Add(-time.Duration(user.id%72+2) * time.Hour)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO users (
				telegram_user_id, username, first_name, last_name, language_code,
				first_started_at, last_started_at, start_count
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		`, user.id, user.username, user.first, user.last, user.language, firstSeen.Format(time.RFC3339), lastSeen.Format(time.RFC3339), user.startCount); err != nil {
			return err
		}
		for index := 0; index < user.startCount; index++ {
			startedAt := firstSeen.Add(time.Duration(index+1) * 19 * time.Hour)
			if _, err := tx.ExecContext(ctx, `INSERT INTO starts (telegram_user_id, started_at) VALUES (?, ?)`, user.id, startedAt.Format(time.RFC3339)); err != nil {
				return err
			}
		}
	}

	type demoPayment struct {
		userID      int64
		plan, token string
		amount      string
		daysAgo     int
	}
	payments := []demoPayment{
		{900100001, "1m", "USDC", "10", 29},
		{900100002, "3m", "USDT", "25", 25},
		{900100003, "6m", "USDC", "60", 22},
		{900100004, "1m", "XTR", "1500", 19},
		{900100005, "3m", "USDC", "25", 16},
		{900100006, "1m", "USDT", "10", 13},
		{900100007, "6m", "USDC", "60", 10},
		{900100008, "3m", "XTR", "3500", 7},
		{900100001, "1m", "USDC", "10", 5},
		{900100002, "3m", "USDC", "25", 4},
		{900100004, "6m", "USDT", "60", 2},
		{900100007, "3m", "USDC", "25", 1},
	}
	for index, payment := range payments {
		paidAt := now.AddDate(0, 0, -payment.daysAgo).Add(-time.Duration(index+1) * time.Hour)
		reference := fmt.Sprintf("SGB-SEED-%06d", index+1)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO payments (telegram_user_id, plan_slug, reference_no, token, amount, status, paid_at)
			VALUES (?, ?, ?, ?, ?, 'paid', ?)
		`, payment.userID, payment.plan, reference, payment.token, payment.amount, paidAt.Format(time.RFC3339)); err != nil {
			return err
		}
	}

	type demoSubscription struct {
		userID int64
		plan   string
		active bool
	}
	subscriptions := []demoSubscription{
		{900100001, "1m", false},
		{900100002, "3m", true},
		{900100003, "6m", true},
		{900100004, "1m", false},
		{900100005, "3m", true},
		{900100006, "1m", false},
		{900100007, "6m", true},
		{900100008, "3m", true},
	}
	for index, subscription := range subscriptions {
		startsAt := now.AddDate(0, 0, -(35 - index*3))
		expiresAt := now.AddDate(0, 0, 45+index*5)
		status := "active"
		if !subscription.active {
			status = "expired"
			expiresAt = now.AddDate(0, 0, -(index + 2))
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO subscriptions (telegram_user_id, plan_slug, status, starts_at, expires_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)
		`, subscription.userID, subscription.plan, status, startsAt.Format(time.RFC3339), expiresAt.Format(time.RFC3339), now.Format(time.RFC3339)); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES ('demo_seed_version', ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, demoSeedVersion); err != nil {
		return err
	}
	return tx.Commit()
}
