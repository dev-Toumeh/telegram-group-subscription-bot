package db

import (
	"context"
	"database/sql"
	"errors"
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

const telegramStarRewardUSD = 0.013

type RevenueSummary struct {
	DollarTotal           string
	StarsTotal            int
	StarsDollarEquivalent string
	PaymentCount          int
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

// Methods of a CryptoOrder.
const (
	MethodTON  = "TON"
	MethodUSDT = "USDT"
)

// CryptoOrder is a TON or USDT payment request identified by its payment comment.
type CryptoOrder struct {
	Comment   string
	Method    string
	UserID    int64
	PlanSlug  string
	Amount    string
	Status    string
	TxHash    string
	CreatedAt string
	UpdatedAt string
	PaidAt    string
}

type StarsOrder struct {
	UserID                  int64
	PlanSlug                string
	AmountStars             int
	Payload                 string
	Status                  string
	InvoiceMessageID        int
	TelegramPaymentChargeID string
	FailureReason           string
	CreatedAt               string
	UpdatedAt               string
	PaidAt                  string
}

type Subscription struct {
	UserID    int64
	PlanSlug  string
	Status    string
	StartsAt  string
	ExpiresAt string
	UpdatedAt string
}

type RecoveryInvite struct {
	InviteLink string
	UserID     int64
	PlanSlug   string
	ExpiresAt  string
	UsedAt     string
}

type ManualInvite struct {
	InviteLink string
	PlanSlug   string
	CreatedBy  int64
	CreatedAt  string
	UsedBy     int64
	UsedAt     string
}

func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1)

	db := &DB{sql: conn}
	if err := db.configure(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := db.migrate(); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return db, nil
}

func (db *DB) Close() error {
	return db.sql.Close()
}

// Checkpoint writes all pending changes into the main database file, so that
// the file can be copied.
func (db *DB) Checkpoint(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}

func (db *DB) configure() error {
	statements := []string{
		`PRAGMA busy_timeout = 5000;`,
		`PRAGMA journal_mode = WAL;`,
		`PRAGMA synchronous = NORMAL;`,
	}
	for _, statement := range statements {
		if _, err := db.sql.Exec(statement); err != nil {
			return err
		}
	}
	return nil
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
		`CREATE TABLE IF NOT EXISTS ton_orders (
			telegram_user_id INTEGER PRIMARY KEY,
			plan_slug TEXT NOT NULL,
			amount_ton TEXT NOT NULL,
			comment TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL,
			tx_hash TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			paid_at TEXT NOT NULL DEFAULT ''
		);`,
		`CREATE TABLE IF NOT EXISTS usdt_orders (
			telegram_user_id INTEGER PRIMARY KEY,
			plan_slug TEXT NOT NULL,
			amount_usdt TEXT NOT NULL,
			comment TEXT NOT NULL UNIQUE,
			status TEXT NOT NULL,
			tx_hash TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			paid_at TEXT NOT NULL DEFAULT ''
		);`,
		`CREATE TABLE IF NOT EXISTS crypto_orders (
			comment TEXT PRIMARY KEY,
			method TEXT NOT NULL,
			telegram_user_id INTEGER NOT NULL,
			plan_slug TEXT NOT NULL,
			amount TEXT NOT NULL,
			status TEXT NOT NULL,
			tx_hash TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			paid_at TEXT NOT NULL DEFAULT ''
		);`,
		`CREATE INDEX IF NOT EXISTS crypto_orders_by_user ON crypto_orders (telegram_user_id, method, status);`,
		// ton_orders and usdt_orders are only read here, to import orders saved by
		// older releases. Those releases kept the date of a user's first order in
		// created_at, so updated_at is the real order date.
		`INSERT OR IGNORE INTO crypto_orders (comment, method, telegram_user_id, plan_slug, amount, status, tx_hash, created_at, updated_at, paid_at)
			SELECT comment, 'TON', telegram_user_id, plan_slug, amount_ton, status, tx_hash, updated_at, updated_at, paid_at FROM ton_orders;`,
		`INSERT OR IGNORE INTO crypto_orders (comment, method, telegram_user_id, plan_slug, amount, status, tx_hash, created_at, updated_at, paid_at)
			SELECT comment, 'USDT', telegram_user_id, plan_slug, amount_usdt, status, tx_hash, updated_at, updated_at, paid_at FROM usdt_orders;`,
		`CREATE TABLE IF NOT EXISTS stars_orders (
			payload TEXT PRIMARY KEY,
			telegram_user_id INTEGER NOT NULL,
			plan_slug TEXT NOT NULL,
			amount_stars INTEGER NOT NULL,
			status TEXT NOT NULL,
			invoice_message_id INTEGER NOT NULL DEFAULT 0,
			telegram_payment_charge_id TEXT NOT NULL DEFAULT '',
			failure_reason TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL,
			paid_at TEXT NOT NULL DEFAULT ''
		);`,
		`CREATE TABLE IF NOT EXISTS recovery_invites (
			invite_link TEXT PRIMARY KEY,
			telegram_user_id INTEGER NOT NULL,
			plan_slug TEXT NOT NULL,
			expires_at TEXT NOT NULL,
			created_at TEXT NOT NULL,
			used_at TEXT NOT NULL DEFAULT ''
		);`,
		`CREATE TABLE IF NOT EXISTS manual_invites (
			invite_link TEXT PRIMARY KEY,
			plan_slug TEXT NOT NULL,
			created_by INTEGER NOT NULL,
			created_at TEXT NOT NULL,
			used_by INTEGER NOT NULL DEFAULT 0,
			used_at TEXT NOT NULL DEFAULT ''
		);`,
	}

	for _, statement := range statements {
		if _, err := db.sql.Exec(statement); err != nil {
			return err
		}
	}
	for _, migration := range []string{
		`ALTER TABLE stars_orders ADD COLUMN invoice_message_id INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE stars_orders ADD COLUMN failure_reason TEXT NOT NULL DEFAULT ''`,
	} {
		if _, err := db.sql.Exec(migration); err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate column name") {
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

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func (db *DB) CreatePayment(ctx context.Context, payment PaymentRecord) error {
	return insertPayment(ctx, db.sql, payment)
}

func insertPayment(ctx context.Context, target execer, payment PaymentRecord) error {
	_, err := target.ExecContext(ctx, `
		INSERT INTO payments (telegram_user_id, plan_slug, reference_no, token, amount, status, paid_at)
		VALUES (?, ?, ?, ?, ?, 'paid', ?)
	`, payment.UserID, payment.PlanSlug, payment.ReferenceNo, payment.Token, payment.Amount, time.Now().UTC().Format(time.RFC3339))
	return err
}

// ErrOrderNotPayable means the order was already paid, replaced or rejected.
var ErrOrderNotPayable = errors.New("order is not awaiting payment")

// requireOrderClaimed makes marking an order paid succeed only once, so that
// concurrent checks cannot credit one payment twice.
func requireOrderClaimed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	claimed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if claimed == 0 {
		return ErrOrderNotPayable
	}
	return nil
}

// OpenCryptoOrder returns the user's pending order for the same method, plan and
// amount if it was created after reuseSince, so that reopening the payment page
// keeps its comment. Otherwise it saves the given order. Older pending orders
// stay payable.
func (db *DB) OpenCryptoOrder(ctx context.Context, order CryptoOrder, reuseSince time.Time) (CryptoOrder, error) {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return CryptoOrder{}, err
	}
	defer tx.Rollback()

	existing, err := scanCryptoOrder(tx.QueryRowContext(ctx, `
		SELECT `+cryptoOrderColumns+`
		FROM crypto_orders
		WHERE telegram_user_id=? AND method=? AND plan_slug=? AND amount=? AND status='pending' AND created_at > ?
		ORDER BY created_at DESC, rowid DESC
		LIMIT 1
	`, order.UserID, order.Method, order.PlanSlug, order.Amount, reuseSince.UTC().Format(time.RFC3339)))
	if err == nil {
		return existing, nil
	}
	if err != sql.ErrNoRows {
		return CryptoOrder{}, err
	}

	order.Status = "pending"
	order.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	order.UpdatedAt = order.CreatedAt
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO crypto_orders (comment, method, telegram_user_id, plan_slug, amount, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, order.Comment, order.Method, order.UserID, order.PlanSlug, order.Amount, order.Status, order.CreatedAt, order.UpdatedAt); err != nil {
		return CryptoOrder{}, err
	}
	return order, tx.Commit()
}

// PendingCryptoOrders lists the user's unpaid orders created after since, newest first.
func (db *DB) PendingCryptoOrders(ctx context.Context, userID int64, method string, since time.Time) ([]CryptoOrder, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT `+cryptoOrderColumns+`
		FROM crypto_orders
		WHERE telegram_user_id=? AND method=? AND status='pending' AND created_at > ?
		ORDER BY created_at DESC, rowid DESC
	`, userID, method, since.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []CryptoOrder
	for rows.Next() {
		order, err := scanCryptoOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, rows.Err()
}

const cryptoOrderColumns = `comment, method, telegram_user_id, plan_slug, amount, status, tx_hash, created_at, updated_at, paid_at`

func scanCryptoOrder(row interface{ Scan(...any) error }) (CryptoOrder, error) {
	var order CryptoOrder
	err := row.Scan(&order.Comment, &order.Method, &order.UserID, &order.PlanSlug, &order.Amount, &order.Status, &order.TxHash, &order.CreatedAt, &order.UpdatedAt, &order.PaidAt)
	return order, err
}

// OrderClaim marks the order behind a payment as paid. It fails with
// ErrOrderNotPayable if that already happened.
type OrderClaim func(ctx context.Context, tx *sql.Tx) error

func ClaimCryptoOrder(comment, txHash string) OrderClaim {
	return func(ctx context.Context, tx *sql.Tx) error {
		now := time.Now().UTC().Format(time.RFC3339)
		return requireOrderClaimed(tx.ExecContext(ctx, `
			UPDATE crypto_orders
			SET status='paid', tx_hash=?, paid_at=?, updated_at=?
			WHERE comment=? AND status='pending'
		`, txHash, now, now, comment))
	}
}

// ClaimStarsOrder accepts any unpaid order: once Telegram reports a successful
// payment, the user was charged whatever state was recorded before.
func ClaimStarsOrder(payload, chargeID string) OrderClaim {
	return func(ctx context.Context, tx *sql.Tx) error {
		now := time.Now().UTC().Format(time.RFC3339)
		return requireOrderClaimed(tx.ExecContext(ctx, `
			UPDATE stars_orders
			SET status='paid', telegram_payment_charge_id=?, failure_reason='', paid_at=?, updated_at=?
			WHERE payload=? AND status<>'paid'
		`, chargeID, now, now, payload))
	}
}

// FulfillPayment claims the order, records the payment and extends the
// subscription in one transaction, so a failure leaves the order unpaid and the
// payment can be confirmed again. claim is nil for payments without an order.
func (db *DB) FulfillPayment(ctx context.Context, payment PaymentRecord, months int, claim OrderClaim, now time.Time) (time.Time, error) {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback()

	if claim != nil {
		if err := claim(ctx, tx); err != nil {
			return time.Time{}, err
		}
	}
	if err := insertPayment(ctx, tx, payment); err != nil {
		return time.Time{}, err
	}
	expiresAt, err := extendSubscription(ctx, tx, payment.UserID, payment.PlanSlug, months, now)
	if err != nil {
		return time.Time{}, err
	}
	return expiresAt, tx.Commit()
}

func (db *DB) SaveStarsOrder(ctx context.Context, order StarsOrder) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO stars_orders (
			payload, telegram_user_id, plan_slug, amount_stars, status, invoice_message_id, telegram_payment_charge_id, failure_reason, created_at, updated_at, paid_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(payload) DO UPDATE SET
			telegram_user_id=excluded.telegram_user_id,
			plan_slug=excluded.plan_slug,
			amount_stars=excluded.amount_stars,
			status=excluded.status,
			invoice_message_id=excluded.invoice_message_id,
			telegram_payment_charge_id=excluded.telegram_payment_charge_id,
			failure_reason=excluded.failure_reason,
			updated_at=excluded.updated_at,
			paid_at=excluded.paid_at
	`, order.Payload, order.UserID, order.PlanSlug, order.AmountStars, order.Status, order.InvoiceMessageID, order.TelegramPaymentChargeID, order.FailureReason, now, now, order.PaidAt)
	return err
}

func (db *DB) StarsOrderByPayload(ctx context.Context, payload string) (StarsOrder, error) {
	var order StarsOrder
	err := db.sql.QueryRowContext(ctx, `
		SELECT payload, telegram_user_id, plan_slug, amount_stars, status, invoice_message_id, telegram_payment_charge_id, failure_reason, created_at, updated_at, paid_at
		FROM stars_orders
		WHERE payload=?
	`, payload).Scan(&order.Payload, &order.UserID, &order.PlanSlug, &order.AmountStars, &order.Status, &order.InvoiceMessageID, &order.TelegramPaymentChargeID, &order.FailureReason, &order.CreatedAt, &order.UpdatedAt, &order.PaidAt)
	return order, err
}

func (db *DB) MarkStarsOrderInvoiceSent(ctx context.Context, payload string, messageID int) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `UPDATE stars_orders SET status='invoice_sent', invoice_message_id=?, failure_reason='', updated_at=? WHERE payload=? AND status='pending'`, messageID, now, payload)
	return err
}

func (db *DB) MarkStarsOrderPreCheckoutApproved(ctx context.Context, payload string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `UPDATE stars_orders SET status='precheckout_approved', failure_reason='', updated_at=? WHERE payload=? AND status IN ('pending', 'invoice_sent')`, now, payload)
	return err
}

func (db *DB) MarkStarsOrderFailed(ctx context.Context, payload, reason string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `UPDATE stars_orders SET status='invoice_failed', failure_reason=?, updated_at=? WHERE payload=? AND status='pending'`, reason, now, payload)
	return err
}

func (db *DB) MarkStarsOrderPreCheckoutRejected(ctx context.Context, payload, reason string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `UPDATE stars_orders SET status='precheckout_rejected', failure_reason=?, updated_at=? WHERE payload=? AND status IN ('pending', 'invoice_sent', 'precheckout_approved')`, reason, now, payload)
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
	return upsertSubscription(ctx, db.sql, userID, planSlug, startsAt, expiresAt)
}

func upsertSubscription(ctx context.Context, target execer, userID int64, planSlug string, startsAt, expiresAt time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := target.ExecContext(ctx, `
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

// ExtendSubscription adds a period to the user's subscription and returns the
// new expiry. Remaining time on an active subscription is kept: the new period
// begins when the current one ends. Otherwise it begins now.
func (db *DB) ExtendSubscription(ctx context.Context, userID int64, planSlug string, months int, now time.Time) (time.Time, error) {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback()
	expiresAt, err := extendSubscription(ctx, tx, userID, planSlug, months, now)
	if err != nil {
		return time.Time{}, err
	}
	return expiresAt, tx.Commit()
}

func extendSubscription(ctx context.Context, tx *sql.Tx, userID int64, planSlug string, months int, now time.Time) (time.Time, error) {
	now = now.UTC()
	startsAt, periodStart := now, now
	var currentStart, currentExpiry string
	err := tx.QueryRowContext(ctx, `
		SELECT starts_at, expires_at
		FROM subscriptions
		WHERE telegram_user_id=? AND status='active' AND expires_at > ?
	`, userID, now.Format(time.RFC3339)).Scan(&currentStart, &currentExpiry)
	if err != nil && err != sql.ErrNoRows {
		return time.Time{}, err
	}
	if err == nil {
		if startsAt, err = time.Parse(time.RFC3339, currentStart); err != nil {
			return time.Time{}, err
		}
		if periodStart, err = time.Parse(time.RFC3339, currentExpiry); err != nil {
			return time.Time{}, err
		}
	}

	expiresAt := periodStart.AddDate(0, months, 0)
	return expiresAt, upsertSubscription(ctx, tx, userID, planSlug, startsAt, expiresAt)
}

func (db *DB) ActiveSubscription(ctx context.Context, userID int64, now time.Time) (Subscription, bool, error) {
	var subscription Subscription
	err := db.sql.QueryRowContext(ctx, `
		SELECT telegram_user_id, plan_slug, status, starts_at, expires_at, updated_at
		FROM subscriptions
		WHERE telegram_user_id=? AND status='active' AND expires_at > ?
	`, userID, now.UTC().Format(time.RFC3339)).Scan(
		&subscription.UserID,
		&subscription.PlanSlug,
		&subscription.Status,
		&subscription.StartsAt,
		&subscription.ExpiresAt,
		&subscription.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return Subscription{}, false, nil
	}
	if err != nil {
		return Subscription{}, false, err
	}
	return subscription, true, nil
}

func (db *DB) ExpiredActiveSubscriptions(ctx context.Context, now time.Time) ([]Subscription, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT telegram_user_id, plan_slug, status, starts_at, expires_at, updated_at
		FROM subscriptions
		WHERE status='active' AND expires_at <= ?
		ORDER BY expires_at
	`, now.UTC().Format(time.RFC3339))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Subscription
	for rows.Next() {
		var subscription Subscription
		if err := rows.Scan(
			&subscription.UserID,
			&subscription.PlanSlug,
			&subscription.Status,
			&subscription.StartsAt,
			&subscription.ExpiresAt,
			&subscription.UpdatedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, subscription)
	}
	return result, rows.Err()
}

func (db *DB) MarkSubscriptionExpired(ctx context.Context, userID int64) error {
	_, err := db.sql.ExecContext(ctx, `
		UPDATE subscriptions
		SET status='expired', updated_at=?
		WHERE telegram_user_id=? AND status='active'
	`, time.Now().UTC().Format(time.RFC3339), userID)
	return err
}

func (db *DB) SaveRecoveryInvite(ctx context.Context, inviteLink string, userID int64, planSlug string, expiresAt time.Time) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO recovery_invites (invite_link, telegram_user_id, plan_slug, expires_at, created_at, used_at)
		VALUES (?, ?, ?, ?, ?, '')
		ON CONFLICT(invite_link) DO UPDATE SET
			telegram_user_id=excluded.telegram_user_id,
			plan_slug=excluded.plan_slug,
			expires_at=excluded.expires_at,
			created_at=excluded.created_at,
			used_at=''
	`, inviteLink, userID, planSlug, expiresAt.UTC().Format(time.RFC3339), now)
	return err
}

func (db *DB) RecoveryInvite(ctx context.Context, inviteLink string) (RecoveryInvite, bool, error) {
	var invite RecoveryInvite
	err := db.sql.QueryRowContext(ctx, `
		SELECT invite_link, telegram_user_id, plan_slug, expires_at, used_at
		FROM recovery_invites
		WHERE invite_link=?
	`, inviteLink).Scan(&invite.InviteLink, &invite.UserID, &invite.PlanSlug, &invite.ExpiresAt, &invite.UsedAt)
	if err == sql.ErrNoRows {
		return RecoveryInvite{}, false, nil
	}
	if err != nil {
		return RecoveryInvite{}, false, err
	}
	return invite, true, nil
}

func (db *DB) MarkRecoveryInviteUsed(ctx context.Context, inviteLink string) error {
	_, err := db.sql.ExecContext(ctx, `
		UPDATE recovery_invites
		SET used_at=?
		WHERE invite_link=?
	`, time.Now().UTC().Format(time.RFC3339), inviteLink)
	return err
}

func (db *DB) UnusedRecoveryInvites(ctx context.Context, userID int64) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `
		SELECT invite_link
		FROM recovery_invites
		WHERE telegram_user_id=? AND used_at=''
		ORDER BY created_at
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []string
	for rows.Next() {
		var link string
		if err := rows.Scan(&link); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, rows.Err()
}

func (db *DB) SaveManualInvite(ctx context.Context, inviteLink string, planSlug string, createdBy int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := db.sql.ExecContext(ctx, `
		INSERT INTO manual_invites (invite_link, plan_slug, created_by, created_at, used_by, used_at)
		VALUES (?, ?, ?, ?, 0, '')
		ON CONFLICT(invite_link) DO UPDATE SET
			plan_slug=excluded.plan_slug,
			created_by=excluded.created_by,
			created_at=excluded.created_at,
			used_by=0,
			used_at=''
	`, inviteLink, planSlug, createdBy, now)
	return err
}

func (db *DB) ManualInvite(ctx context.Context, inviteLink string) (ManualInvite, bool, error) {
	var invite ManualInvite
	err := db.sql.QueryRowContext(ctx, `
		SELECT invite_link, plan_slug, created_by, created_at, used_by, used_at
		FROM manual_invites
		WHERE invite_link=?
	`, inviteLink).Scan(&invite.InviteLink, &invite.PlanSlug, &invite.CreatedBy, &invite.CreatedAt, &invite.UsedBy, &invite.UsedAt)
	if err == sql.ErrNoRows {
		return ManualInvite{}, false, nil
	}
	if err != nil {
		return ManualInvite{}, false, err
	}
	return invite, true, nil
}

func (db *DB) MarkManualInviteUsed(ctx context.Context, inviteLink string, userID int64) error {
	_, err := db.sql.ExecContext(ctx, `
		UPDATE manual_invites
		SET used_by=?, used_at=?
		WHERE invite_link=? AND used_by=0
	`, userID, time.Now().UTC().Format(time.RFC3339), inviteLink)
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

func (db *DB) RevenueStats(ctx context.Context) (RevenueSummary, error) {
	var summary RevenueSummary
	if err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(printf('%.2f', SUM(CAST(amount AS REAL))), '0.00') FROM payments WHERE status='paid' AND token IN ('USDC', 'USDT')`).Scan(&summary.DollarTotal); err != nil {
		return RevenueSummary{}, err
	}
	if err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(SUM(CAST(amount AS INTEGER)), 0) FROM payments WHERE status='paid' AND token='XTR'`).Scan(&summary.StarsTotal); err != nil {
		return RevenueSummary{}, err
	}
	if err := db.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM payments WHERE status='paid'`).Scan(&summary.PaymentCount); err != nil {
		return RevenueSummary{}, err
	}
	summary.StarsDollarEquivalent = fmt.Sprintf("%.2f", float64(summary.StarsTotal)*telegramStarRewardUSD)
	return summary, nil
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

func (db *DB) UserLanguage(ctx context.Context, telegramUserID int64) (string, error) {
	var value string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM settings WHERE key=?`, fmt.Sprintf("user_language:%d", telegramUserID)).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

func (db *DB) SetUserLanguage(ctx context.Context, telegramUserID int64, lang string) error {
	return db.SetSetting(ctx, fmt.Sprintf("user_language:%d", telegramUserID), strings.ToLower(strings.TrimSpace(lang)))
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

func (db *DB) LocalizedSetting(ctx context.Context, key, lang, fallback string) (string, error) {
	value, err := db.Setting(ctx, key+":"+strings.ToLower(strings.TrimSpace(lang)), "")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(value) != "" {
		return value, nil
	}
	return db.Setting(ctx, key, fallback)
}

func (db *DB) HasCompleteLocalizedSetting(ctx context.Context, key string, languages []string) (bool, error) {
	for _, lang := range languages {
		value, err := db.Setting(ctx, key+":"+strings.ToLower(strings.TrimSpace(lang)), "")
		if err != nil {
			return false, err
		}
		if strings.TrimSpace(value) == "" {
			return false, nil
		}
	}
	return true, nil
}

func (db *DB) SetLocalizedSetting(ctx context.Context, key, source, detectedLanguage string, values map[string]string) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	write := func(settingKey, value string) error {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO settings (key, value) VALUES (?, ?)
			ON CONFLICT(key) DO UPDATE SET value=excluded.value
		`, settingKey, value)
		return err
	}
	if err := write(key, source); err != nil {
		return err
	}
	if err := write(key+":source_language", strings.ToLower(strings.TrimSpace(detectedLanguage))); err != nil {
		return err
	}
	for lang, value := range values {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("localized setting %s:%s is empty", key, lang)
		}
		if err := write(key+":"+strings.ToLower(strings.TrimSpace(lang)), value); err != nil {
			return err
		}
	}
	return tx.Commit()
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
