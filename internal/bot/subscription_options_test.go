package bot

import "testing"

func TestPriceForDisplay(t *testing.T) {
	if got := priceForDisplay("en", "25", "USDT"); got != "25 USDT" {
		t.Fatalf("configured price = %q", got)
	}
	if got := priceForDisplay("en", "", "USDT"); got != "Not available" {
		t.Fatalf("missing English price = %q", got)
	}
	if got := priceForDisplay("ar", "", "USDT"); got != "غير متاح" {
		t.Fatalf("missing Arabic price = %q", got)
	}
}
