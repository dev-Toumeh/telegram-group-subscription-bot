package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	sql *sql.DB
}

type User struct {
	TelegramID   int64
	Username     string
	FirstName    string
	LastName     string
	LanguageCode string
}

type PaymentAttempt struct {
	UserID      int64
	PlanSlug    string
	Status      string
	ReferenceNo string
	Token       string
	Amount      string
	ErrorText   string
}

type PaymentRecord struct {
	UserID      int64
	PlanSlug    string
	ReferenceNo string
	Token       string
	Amount      string
}

type PaymentCodeCache struct {
	Code      string
	CodeType  string
	Status    string
	Token     string
	Amount    string
	ErrorText string
}

func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	db := &DB{sql: conn}
	if err := db.migrate(); err != nil {
		return nil, err
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.sql.Close()
}

func (db *DB) migrate() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			telegram_user_id INTEGER PRIMARY KEY,
			username TEXT NOT NULL DEFAULT '',
			first_name TEXT NOT NULL DEFAULT '',
			last_name TEXT NOT NULL DEFAULT '',
			language_code TEXT NOT NULL DEFAULT 'ar',
			first_started_at TEXT NOT NULL,
			last_started_at TEXT NOT NULL,
			start_count INTEGER NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS starts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			telegram_user_id INTEGER NOT NULL,
			started_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS payment_attempts (
			telegram_user_id INTEGER PRIMARY KEY,
			plan_slug TEXT NOT NULL,
			status TEXT NOT NULL,
			reference_no TEXT NOT NULL DEFAULT '',
			token TEXT NOT NULL DEFAULT '',
			amount TEXT NOT NULL DEFAULT '',
			error_text TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS payments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			telegram_user_id INTEGER NOT NULL,
			plan_slug TEXT NOT NULL,
			reference_no TEXT NOT NULL,
			token TEXT NOT NULL,
			amount TEXT NOT NULL,
			status TEXT NOT NULL,
			paid_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS subscriptions (
			telegram_user_id INTEGER PRIMARY KEY,
			plan_slug TEXT NOT NULL,
			status TEXT NOT NULL,
			starts_at TEXT NOT NULL,
			expires_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS payment_verify_failures (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			telegram_user_id INTEGER NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS payment_invalid_inputs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			telegram_user_id INTEGER NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS payment_redeem_failures (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			telegram_user_id INTEGER NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS payment_code_cache (
			code TEXT PRIMARY KEY,
			code_type TEXT NOT NULL,
			status TEXT NOT NULL,
			token TEXT NOT NULL DEFAULT '',
			amount TEXT NOT NULL DEFAULT '',
			error_text TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
	}

	for _, statement := range statements {
		if _, err := db.sql.Exec(statement); err != nil {
			return err
		}
	}

	if _, err := db.sql.Exec(`
		UPDATE users SET
			start_count = (
				SELECT COUNT(*)
				FROM starts
				WHERE starts.telegram_user_id = users.telegram_user_id
			),
			first_started_at = COALESCE((
				SELECT MIN(started_at)
				FROM starts
				WHERE starts.telegram_user_id = users.telegram_user_id
			), first_started_at),
			last_started_at = COALESCE((
				SELECT MAX(started_at)
				FROM starts
				WHERE starts.telegram_user_id = users.telegram_user_id
			), last_started_at)
	`); err != nil {
		return err
	}

	return nil
}

func (db *DB) SavePaymentAttempt(ctx context.Context, attempt PaymentAttempt) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO payment_attempts (
			telegram_user_id, plan_slug, status, reference_no, token, amount, error_text, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(telegram_user_id) DO UPDATE SET
			plan_slug=excluded.plan_slug,
			status=excluded.status,
			reference_no=excluded.reference_no,
			token=excluded.token,
			amount=excluded.amount,
			error_text=excluded.error_text,
			updated_at=excluded.updated_at
	`, attempt.UserID, attempt.PlanSlug, attempt.Status, attempt.ReferenceNo, attempt.Token, attempt.Amount, attempt.ErrorText, now, now)
	return err
}

func (db *DB) PaymentAttempt(ctx context.Context, userID int64) (PaymentAttempt, error) {
	var attempt PaymentAttempt
	err := db.sql.QueryRowContext(ctx, `
		SELECT telegram_user_id, plan_slug, status, reference_no, token, amount, error_text
		FROM payment_attempts WHERE telegram_user_id=?
	`, userID).Scan(&attempt.UserID, &attempt.PlanSlug, &attempt.Status, &attempt.ReferenceNo, &attempt.Token, &attempt.Amount, &attempt.ErrorText)
	return attempt, err
}

func (db *DB) ClearPaymentAttempt(ctx context.Context, userID int64) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM payment_attempts WHERE telegram_user_id=?`, userID)
	return err
}

func (db *DB) CreatePayment(ctx context.Context, payment PaymentRecord) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO payments (telegram_user_id, plan_slug, reference_no, token, amount, status, paid_at)
		VALUES (?, ?, ?, ?, ?, 'paid', ?)
	`, payment.UserID, payment.PlanSlug, payment.ReferenceNo, payment.Token, payment.Amount, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (db *DB) SavePaymentCodeCache(ctx context.Context, cached PaymentCodeCache) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO payment_code_cache (code, code_type, status, token, amount, error_text, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(code) DO UPDATE SET
			code_type=excluded.code_type,
			status=excluded.status,
			token=excluded.token,
			amount=excluded.amount,
			error_text=excluded.error_text,
			updated_at=excluded.updated_at
	`, cached.Code, cached.CodeType, cached.Status, cached.Token, cached.Amount, cached.ErrorText, now, now)
	return err
}

func (db *DB) PaymentCodeCache(ctx context.Context, code string) (PaymentCodeCache, error) {
	var cached PaymentCodeCache
	err := db.sql.QueryRowContext(ctx, `
		SELECT code, code_type, status, token, amount, error_text
		FROM payment_code_cache
		WHERE code=?
	`, code).Scan(&cached.Code, &cached.CodeType, &cached.Status, &cached.Token, &cached.Amount, &cached.ErrorText)
	return cached, err
}

func (db *DB) RecordVerifyFailure(ctx context.Context, userID int64) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO payment_verify_failures (telegram_user_id, created_at)
		VALUES (?, ?)
	`, userID, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (db *DB) CountRecentVerifyFailures(ctx context.Context, userID int64, since time.Time) (int, error) {
	var count int
	err := db.sql.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM payment_verify_failures
		WHERE telegram_user_id=? AND created_at >= ?
	`, userID, since.UTC().Format(time.RFC3339)).Scan(&count)
	return count, err
}

func (db *DB) RecordInvalidInput(ctx context.Context, userID int64) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO payment_invalid_inputs (telegram_user_id, created_at)
		VALUES (?, ?)
	`, userID, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (db *DB) CountRecentInvalidInputs(ctx context.Context, userID int64, since time.Time) (int, error) {
	var count int
	err := db.sql.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM payment_invalid_inputs
		WHERE telegram_user_id=? AND created_at >= ?
	`, userID, since.UTC().Format(time.RFC3339)).Scan(&count)
	return count, err
}

func (db *DB) RecordRedeemFailure(ctx context.Context, userID int64) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO payment_redeem_failures (telegram_user_id, created_at)
		VALUES (?, ?)
	`, userID, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (db *DB) CountRecentRedeemFailures(ctx context.Context, userID int64, since time.Time) (int, error) {
	var count int
	err := db.sql.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM payment_redeem_failures
		WHERE telegram_user_id=? AND created_at >= ?
	`, userID, since.UTC().Format(time.RFC3339)).Scan(&count)
	return count, err
}

func (db *DB) UpsertSubscription(ctx context.Context, userID int64, planSlug string, startsAt, expiresAt time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO subscriptions (telegram_user_id, plan_slug, status, starts_at, expires_at, updated_at)
		VALUES (?, ?, 'active', ?, ?, ?)
		ON CONFLICT(telegram_user_id) DO UPDATE SET
			plan_slug=excluded.plan_slug,
			status='active',
			starts_at=excluded.starts_at,
			expires_at=excluded.expires_at,
			updated_at=excluded.updated_at
	`, userID, planSlug, startsAt.UTC().Format(time.RFC3339), expiresAt.UTC().Format(time.RFC3339), now)
	return err
}

func (db *DB) SubscriptionStats(ctx context.Context) (active int, expired int, err error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if err = db.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM subscriptions WHERE status='active' AND expires_at > ?`, now).Scan(&active); err != nil {
		return 0, 0, err
	}
	if err = db.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM subscriptions WHERE expires_at <= ? OR status!='active'`, now).Scan(&expired); err != nil {
		return 0, 0, err
	}
	return active, expired, nil
}

func (db *DB) RevenueStats(ctx context.Context) (string, int, error) {
	var total string
	var count int
	if err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(printf('%.8f', SUM(CAST(amount AS REAL))), '0.00000000') FROM payments WHERE status='paid'`).Scan(&total); err != nil {
		return "", 0, err
	}
	if err := db.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments WHERE status='paid'`).Scan(&count); err != nil {
		return "", 0, err
	}
	return total, count, nil
}

func (db *DB) RecentPurchases(ctx context.Context, limit int) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT telegram_user_id, plan_slug, amount, token, paid_at
		FROM payments
		WHERE status='paid'
		ORDER BY id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var userID int64
		var planSlug, amount, token, paidAt string
		if err := rows.Scan(&userID, &planSlug, &amount, &token, &paidAt); err != nil {
			return nil, err
		}
		result = append(result, fmt.Sprintf("%d | %s | %s %s | %s", userID, planSlug, amount, token, paidAt))
	}
	return result, rows.Err()
}

func (db *DB) UpsertUser(ctx context.Context, user User) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO users (
			telegram_user_id, username, first_name, last_name, language_code, first_started_at, last_started_at, start_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, 0)
		ON CONFLICT(telegram_user_id) DO UPDATE SET
			username=excluded.username,
			first_name=excluded.first_name,
			last_name=excluded.last_name,
			language_code=excluded.language_code,
			last_started_at=users.last_started_at,
			start_count=users.start_count
	`, user.TelegramID, user.Username, user.FirstName, user.LastName, user.LanguageCode, now, now)
	return err
}

func (db *DB) RecordStart(ctx context.Context, telegramUserID int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `INSERT INTO starts (telegram_user_id, started_at) VALUES (?, ?)`, telegramUserID, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE users SET
			first_started_at = CASE WHEN start_count = 0 THEN ? ELSE first_started_at END,
			last_started_at = ?,
			start_count = start_count + 1
		WHERE telegram_user_id = ?
	`, now, now, telegramUserID); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) SetDefaultLanguage(ctx context.Context, lang string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO settings (key, value) VALUES ('default_language', ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, strings.ToLower(lang))
	return err
}

func (db *DB) DefaultLanguage(ctx context.Context, fallback string) (string, error) {
	var value string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM settings WHERE key='default_language'`).Scan(&value)
	if err == sql.ErrNoRows {
		return fallback, nil
	}
	return value, err
}

func (db *DB) SetSetting(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value
	`, key, value)
	return err
}

func (db *DB) Setting(ctx context.Context, key, fallback string) (string, error) {
	var value string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM settings WHERE key=?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return fallback, nil
	}
	return value, err
}

func (db *DB) VisitStats(ctx context.Context) (totalStarts int, uniqueUsers int, err error) {
	if err = db.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM starts`).Scan(&totalStarts); err != nil {
		return 0, 0, err
	}
	if err = db.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE start_count > 0`).Scan(&uniqueUsers); err != nil {
		return 0, 0, err
	}
	return totalStarts, uniqueUsers, nil
}

func (db *DB) StartedUsers(ctx context.Context, limit int) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT telegram_user_id, username, first_name, last_name, start_count
		FROM users
		WHERE start_count > 0
		ORDER BY last_started_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var telegramID int64
		var username, firstName, lastName string
		var startCount int
		if err := rows.Scan(&telegramID, &username, &firstName, &lastName, &startCount); err != nil {
			return nil, err
		}
		name := strings.TrimSpace(firstName + " " + lastName)
		if name == "" {
			name = "-"
		}
		if username != "" {
			result = append(result, fmt.Sprintf("%d | @%s | %s | starts:%d", telegramID, username, name, startCount))
			continue
		}
		result = append(result, fmt.Sprintf("%d | %s | starts:%d", telegramID, name, startCount))
	}

	return result, rows.Err()
}
