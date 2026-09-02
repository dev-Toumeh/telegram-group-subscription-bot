package bot

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"wiki-subscription/internal/db"
)

func TestParseGiftStoreLinksSupportsLegacyAndNamedEntries(t *testing.T) {
	stores, err := parseGiftStoreLinks("https://legacy.example\nBinance Store | https://binance.example/gift")
	if err != nil {
		t.Fatal(err)
	}
	if len(stores) != 2 {
		t.Fatalf("store count = %d, want 2", len(stores))
	}
	if stores[0].Label != "" || stores[0].URL != "https://legacy.example" {
		t.Fatalf("legacy store = %#v", stores[0])
	}
	if stores[1].Label != "Binance Store" || stores[1].URL != "https://binance.example/gift" {
		t.Fatalf("named store = %#v", stores[1])
	}
}

func TestParseGiftStoreLinksRejectsInvalidDuplicateAndExcessEntries(t *testing.T) {
	excess := make([]string, 0, maxGiftStoreLinks+1)
	for index := 0; index <= maxGiftStoreLinks; index++ {
		excess = append(excess, fmt.Sprintf("https://store-%d.example", index))
	}

	for name, value := range map[string]string{
		"empty":     "  ",
		"invalid":   "javascript:alert(1)",
		"duplicate": "https://store.example\nSecond | https://store.example",
		"excess":    strings.Join(excess, "\n"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseGiftStoreLinks(value); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestGiftStoreLinksForDisplayUsesNormalLinksOnePerLine(t *testing.T) {
	value := giftStoreLinksForDisplay("Binance | https://one.example\nhttps://two.example")
	want := "Binance: https://one.example\nhttps://two.example"
	if value != want {
		t.Fatalf("display links = %q, want %q", value, want)
	}
}

func TestAddGiftStoreLinkAppendsAndPersists(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "bot.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	app := &App{db: database, cfg: Config{PlanGiftStoreLinks: map[string]string{
		"1m": "Primary | https://one.example",
	}}}
	if err := app.addGiftStoreLink(context.Background(), "1m", "Backup | https://two.example"); err != nil {
		t.Fatal(err)
	}
	want := "Primary | https://one.example\nBackup | https://two.example"
	if got := app.cfg.PlanGiftStoreLinks["1m"]; got != want {
		t.Fatalf("runtime links = %q, want %q", got, want)
	}
	if got, err := database.Setting(context.Background(), "plan_1m_gift_store_link", ""); err != nil || got != want {
		t.Fatalf("stored links = %q, %v; want %q", got, err, want)
	}
	if err := app.addGiftStoreLink(context.Background(), "1m", "https://two.example"); err == nil {
		t.Fatal("duplicate link was accepted")
	}

	stores, err := app.deleteGiftStoreLink(context.Background(), "1m", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(stores) != 1 || stores[0].URL != "https://two.example" {
		t.Fatalf("links after deletion = %#v", stores)
	}
	if got, err := database.Setting(context.Background(), "plan_1m_gift_store_link", ""); err != nil || got != "Backup | https://two.example" {
		t.Fatalf("stored links after deletion = %q, %v", got, err)
	}

	stores, err = app.deleteGiftStoreLink(context.Background(), "1m", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(stores) != 0 {
		t.Fatalf("links after deleting the last entry = %#v, want none", stores)
	}
	if got, err := database.Setting(context.Background(), "plan_1m_gift_store_link", "missing"); err != nil || got != "" {
		t.Fatalf("stored links after deleting the last entry = %q, %v; want empty", got, err)
	}
}
