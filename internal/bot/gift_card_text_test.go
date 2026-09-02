package bot

import (
	"strings"
	"testing"
)

func TestGiftCardPurchaseTextUsesStaticDemoCopy(t *testing.T) {
	app := &App{cfg: Config{GiftStoreLink: "Example | https://store.example/card"}}
	got := app.giftCardPurchaseText("en", "1m", "25")

	for _, want := range []string{
		"We only accept Binance USDC gift cards.",
		"Required amount: 25 $",
		"https://store.example/card",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("gift-card text does not contain %q:\n%s", want, got)
		}
	}
}
