package bot

import (
	"testing"

	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/subscription"
)

func TestPaymentCredentialConfiguration(t *testing.T) {
	app := &App{cfg: Config{
		BinanceAPIKey:     "binance-key",
		BinanceAPISecret:  "binance-secret",
		TONReceiveAddress: "wallet-address",
		TONAPIKey:         "ton-api-key",
	}}
	if !app.giftCardCredentialsConfigured() {
		t.Fatal("complete Gift Card credentials reported as unavailable")
	}
	if !app.usdtCredentialsConfigured() {
		t.Fatal("complete USDT credentials reported as unavailable")
	}

	app.cfg.BinanceAPISecret = ""
	app.cfg.TONAPIKey = ""
	if app.giftCardCredentialsConfigured() {
		t.Fatal("incomplete Gift Card credentials reported as configured")
	}
	if app.usdtCredentialsConfigured() {
		t.Fatal("incomplete USDT credentials reported as configured")
	}
}

func TestBotPlatformURL(t *testing.T) {
	app := &App{cfg: Config{BotPlatformBaseURL: "https://platform.example/"}}
	if got := app.botPlatformURL("/account/telegram-wallets"); got != "https://platform.example/account/telegram-wallets" {
		t.Fatalf("botPlatformURL() = %q", got)
	}

	app.cfg.BotPlatformBaseURL = ""
	if got := app.botPlatformURL("/account/gift-card-credentials"); got != "" {
		t.Fatalf("botPlatformURL() without an initialized base URL = %q, want empty", got)
	}

	app.cfg.BotPlatformBaseURL = "not-a-real-url"
	if got := app.botPlatformURL("/account/telegram-wallets"); got != "" {
		t.Fatalf("botPlatformURL() with an invalid URL = %q, want empty", got)
	}
}

func TestPaymentCredentialsKeyboardOmitsSetupButtonWithoutValidURL(t *testing.T) {
	markup := paymentCredentialsKeyboard("en", "", "1m").(*models.InlineKeyboardMarkup)
	if len(markup.InlineKeyboard) != 1 || markup.InlineKeyboard[0][0].CallbackData != "admin:subscription:plan:1m" {
		t.Fatalf("keyboard without setup URL = %#v", markup.InlineKeyboard)
	}
}

func TestCredentialURLsPreferConfigurationAPIValues(t *testing.T) {
	app := &App{cfg: Config{
		BotPlatformBaseURL:     "https://fallback.example",
		GiftCardCredentialsURL: "https://platform.example/gift-card-setup",
		TelegramWalletURL:      "https://platform.example/wallet-setup",
	}}
	if got := app.giftCardCredentialsURL(); got != "https://platform.example/gift-card-setup" {
		t.Fatalf("gift card URL = %q", got)
	}
	if got := app.telegramWalletURL(); got != "https://platform.example/wallet-setup" {
		t.Fatalf("wallet URL = %q", got)
	}
}

func TestUSDTPaymentRequiresCompleteWalletCredentials(t *testing.T) {
	app := &App{
		cfg:   Config{TONReceiveAddress: "wallet-only"},
		plans: subscription.NewCatalogWithAllPayments("", "", "", "", "", "", "25", "", "", "", "", ""),
	}
	if app.usdtPaymentEnabled("1m") {
		t.Fatal("USDT payment enabled without a TON API key")
	}
	app.cfg.TONAPIKey = "ton-key"
	if !app.usdtPaymentEnabled("1m") {
		t.Fatal("USDT payment disabled with complete wallet credentials and price")
	}
}

func TestCredentialMessagesPreferConfigurationAPIValues(t *testing.T) {
	app := &App{cfg: Config{
		GiftCardCredentialsMessage: "Set up Gift Cards for @RealBot under My Bots.",
		TelegramWalletMessage:      "Set up Telegram Wallet for @RealBot under My Bots.",
	}}
	if got := app.giftCardCredentialsMessage("de"); got != "⚠️ Set up Gift Cards for @RealBot under My Bots." {
		t.Fatalf("gift-card message = %q", got)
	}
	if got := app.telegramWalletCredentialsMessage("ar"); got != "⚠️ Set up Telegram Wallet for @RealBot under My Bots." {
		t.Fatalf("wallet message = %q", got)
	}
}
