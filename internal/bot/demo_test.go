package bot

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/db"
)

func TestRealBotCannotUseDemoFeatures(t *testing.T) {
	for key, value := range map[string]string{
		"BOT_TOKEN": "123456:token", "OWNER_ID": "99", "DEMO_MODE": "true", "BOT_MODE": "demo", "DEMO": "1", "DEMO_SESSION_TTL": "30m",
	} {
		t.Setenv(key, value)
	}
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DemoMode {
		t.Fatal("environment enabled demo mode in the real bot")
	}

	ctx := context.Background()
	app, _ := newPaymentTestApp(t)
	if app.isAdmin(&models.User{ID: 1001}) {
		t.Error("customer is admin")
	}
	if _, err := app.ConfirmDemoUSDTPayment(ctx, 1001, 1001, "1m"); err == nil {
		t.Error("simulated USDT payment was accepted")
	}
	if _, err := app.ConfirmDemoStarsPayment(ctx, 1001, 1001, "1m"); err == nil {
		t.Error("simulated Stars payment was accepted")
	}
	for _, status := range []string{"awaiting_reference", "awaiting_code"} {
		for _, code := range []string{demoGiftCardVerificationCode, demoGiftCardRedemptionCode} {
			if app.handleDemoGiftCardInput(ctx, 1001, 1001, "en", code, db.PaymentAttempt{UserID: 1001, PlanSlug: "1m", Status: status}) {
				t.Errorf("demo gift card code %s was accepted in state %s", code, status)
			}
		}
	}
	if app.giftCardCredentialsConfigured() || app.usdtPaymentEnabled("1m") {
		t.Error("payment methods are enabled without credentials")
	}
	if _, ok, err := app.db.ActiveSubscription(ctx, 1001, time.Now()); err != nil || ok {
		t.Fatalf("customer has a subscription = %v, err=%v", ok, err)
	}
}

func TestDemoPaymentsActivateSubscription(t *testing.T) {
	ctx := context.Background()
	send := func(app *App, value string) {
		app.handleMessage(ctx, app.bot, &models.Update{Message: &models.Message{
			Text: value, Chat: models.Chat{ID: 1001}, From: &models.User{ID: 1001, LanguageCode: "en"},
		}})
	}
	tests := map[string]func(*App) error{
		"USDT":  func(app *App) error { _, err := app.ConfirmDemoUSDTPayment(ctx, 1001, 1001, "1m"); return err },
		"Stars": func(app *App) error { _, err := app.ConfirmDemoStarsPayment(ctx, 1001, 1001, "1m"); return err },
		"Gift card": func(app *App) error {
			if _, err := app.flow.Start(ctx, 1001, "1m"); err != nil {
				return err
			}
			send(app, demoGiftCardVerificationCode)
			send(app, demoGiftCardRedemptionCode)
			return nil
		},
	}
	for name, pay := range tests {
		t.Run(name, func(t *testing.T) {
			app, sent := newPaymentTestApp(t)
			app.cfg.DemoMode = true
			app.cfg.OwnerID = 0
			app.plans.SetAmount("1m", "10")
			app.plans.SetStarsAmount("1m", "10")
			if err := pay(app); err != nil {
				t.Fatal(err)
			}
			if _, ok, err := app.db.ActiveSubscription(ctx, 1001, time.Now()); err != nil || !ok {
				t.Fatalf("subscription active = %v, err=%v; messages: %s", ok, err, sent())
			}
			if !strings.Contains(sent(), "https://t.me/+invite") {
				t.Fatalf("invite was not sent: %s", sent())
			}
		})
	}
}

func TestDemoSettingsUseDefaultsAndTemplateValues(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(filepath.Join(t.TempDir(), "session.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	for key, value := range map[string]string{"plan_3m_usdt": "25", "promotional_video:de": "german", "promotional_video:en": "english"} {
		if err := database.SetSetting(ctx, key, value); err != nil {
			t.Fatal(err)
		}
	}
	app := &App{db: database, cfg: Config{DemoMode: true, PlanGiftStoreLinks: map[string]string{}, LocalizedPromoVideos: map[string]string{}}}
	if err := loadDemoSettings(ctx, database, &app.cfg, DemoRuntimeOptions{Plan1M: "10", Plan3M: "20", Plan6M: "30"}); err != nil {
		t.Fatal(err)
	}
	if app.cfg.Plan1MUSDC != "10" || app.cfg.Plan3MUSDT != "25" || app.cfg.Plan6MStars != "30" {
		t.Fatalf("prices = %q, %q, %q", app.cfg.Plan1MUSDC, app.cfg.Plan3MUSDT, app.cfg.Plan6MStars)
	}
	stores, err := parseGiftStoreLinks(app.cfg.PlanGiftStoreLinks["1m"])
	if err != nil || len(stores) != 7 {
		t.Fatalf("default stores = %d, err=%v", len(stores), err)
	}
	if app.promoVideo("de") != "german" || app.promoVideo("fr") != "english" {
		t.Fatalf("promo videos = %q, %q", app.promoVideo("de"), app.promoVideo("fr"))
	}
	if !strings.Contains(app.landingPageDescription(ctx, "en"), "/admin") {
		t.Fatal("demo landing page does not explain how to customize it")
	}
}

func TestDemoGiftCardCodesAreShownInTheirSteps(t *testing.T) {
	message := demoGiftCardInstructions("en")
	if !strings.Contains(message, "<code>"+demoGiftCardVerificationCode+"</code>") || strings.Contains(message, demoGiftCardRedemptionCode) {
		t.Fatalf("verification instructions = %q", message)
	}
}
