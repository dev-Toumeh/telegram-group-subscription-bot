package bot

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"

	"wiki-subscription/internal/db"
	paymentflow "wiki-subscription/internal/payment"
	"wiki-subscription/internal/subscription"
	"wiki-subscription/internal/text"
)

type fakeLinks struct{}

func (fakeLinks) SubscriberLink(context.Context, *tgbot.Bot, int64) (string, error) {
	return "https://t.me/+invite", nil
}

func (fakeLinks) RevokeLink(context.Context, *tgbot.Bot, string) error { return nil }

// newPaymentTestApp returns an app whose Telegram messages are captured by sent.
func newPaymentTestApp(t *testing.T) (app *App, sent func() string) {
	t.Helper()
	var mu sync.Mutex
	var requests strings.Builder
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		requests.Write(body)
		mu.Unlock()
		_, _ = io.WriteString(w, `{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"}}}`)
	}))
	t.Cleanup(server.Close)
	client, err := tgbot.New("test-token", tgbot.WithServerURL(server.URL), tgbot.WithSkipGetMe())
	if err != nil {
		t.Fatal(err)
	}
	database, err := db.Open(filepath.Join(t.TempDir(), "bot.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	plans := subscription.NewCatalogWithAllPayments("", "", "", "", "", "", "10", "20", "30", "", "", "")
	app = &App{cfg: Config{OwnerID: 99}, db: database, bot: client, plans: plans}
	app.flow = paymentflow.NewFlowService(database, nil, fakeLinks{}, plans)
	return app, func() string {
		mu.Lock()
		defer mu.Unlock()
		return requests.String()
	}
}

func TestPaymentWithEarlierCommentIsFoundAndCreditedOnce(t *testing.T) {
	ctx := context.Background()
	app, sent := newPaymentTestApp(t)
	for _, order := range [][2]string{{"1m", "paid-code"}, {"3m", "newer-code"}} {
		if _, err := app.openCryptoOrder(ctx, db.MethodUSDT, 1001, order[0], "10", order[1]); err != nil {
			t.Fatal(err)
		}
	}
	method := cryptoMethod{name: db.MethodUSDT, expired: text.MessageUSDTPaymentExpired, notFound: text.MessageUSDTPaymentNotFound, keyboard: usdtPaymentKeyboard,
		find: func(_ context.Context, _, _, comment string, _ time.Time) (paymentflow.TONPayment, bool, error) {
			return paymentflow.TONPayment{TxHash: "tx"}, comment == "paid-code", nil
		},
	}
	cfg := Config{TONReceiveAddress: "address", TONAPIKey: "key", TONAPIBaseURL: "https://ton.example"}

	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			app.checkCryptoPayment(ctx, cfg, 1001, 1001, "en", method)
		}()
	}
	wg.Wait()

	saved, ok, err := app.db.ActiveSubscription(ctx, 1001, time.Now())
	if err != nil || !ok || saved.PlanSlug != "1m" {
		t.Fatalf("subscription = %+v, ok=%v, err=%v; messages: %s", saved, ok, err, sent())
	}
	if limit := time.Now().AddDate(0, 1, 1); paymentflow.ParseRFC3339Time(saved.ExpiresAt).After(limit) {
		t.Fatalf("expiry %s credits the payment twice", saved.ExpiresAt)
	}
	if !strings.Contains(sent(), "https://t.me/+invite") {
		t.Fatalf("customer did not receive the invite: %s", sent())
	}
}

func TestUnsavedPaymentIsReportedToCustomerAndOwner(t *testing.T) {
	app, sent := newPaymentTestApp(t)
	app.reportUnsavedPayment(context.Background(), 1001, 1001, "en", paymentflow.RedeemOutcome{PlanSlug: "1m", Token: "XTR", Amount: "500", Reference: "charge-7"}, nil)
	messages := sent()
	for _, want := range []string{"do not pay again", "charge-7", "1001", "99"} {
		if !strings.Contains(messages, want) {
			t.Errorf("messages do not contain %q: %s", want, messages)
		}
	}
}
