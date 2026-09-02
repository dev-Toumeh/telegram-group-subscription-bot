package bot

import (
	"strings"
	"testing"
)

func TestGiftCardCurrencyLabel(t *testing.T) {
	tests := map[string]string{
		"USDC":           "USDC",
		"USDT":           "USDT",
		"USDT,USDC,USDT": "USDC/USDT",
		"usdc / usdt":    "USDC/USDT",
		"":               "USDC",
	}
	for configured, want := range tests {
		if got := giftCardCurrencyLabel(configured); got != want {
			t.Errorf("giftCardCurrencyLabel(%q) = %q, want %q", configured, got, want)
		}
	}
}

func TestGiftCardPurchaseTextUsesStaticCopyAndRuntimeValues(t *testing.T) {
	app := &App{cfg: Config{GiftStoreLink: "Example | https://store.example/card"}}
	got := app.giftCardPurchaseText("en", "1m", "25", "USDT")

	for _, want := range []string{
		"We only accept Binance USDT gift cards.",
		"Required amount: 25 $",
		"https://store.example/card",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("gift-card text does not contain %q:\n%s", want, got)
		}
	}
}
