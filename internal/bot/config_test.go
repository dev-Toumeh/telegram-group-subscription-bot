package bot

import (
	"context"
	"path/filepath"
	"testing"

	"wiki-subscription/internal/db"
)

func TestLoadConfigIgnoresDatabaseManagedEnvironment(t *testing.T) {
	t.Setenv("BOT_TOKEN", "test-token")
	t.Setenv("OWNER_ID", "123456")

	for _, key := range []string{
		"PLAN_1M_USDC",
		"PLAN_3M_USDC",
		"PLAN_6M_USDC",
		"PLAN_1M_TON",
		"PLAN_3M_TON",
		"PLAN_6M_TON",
		"PLAN_1M_STARS",
		"PLAN_3M_STARS",
		"PLAN_6M_STARS",
		"GIFT_STORE_LINK",
		"PLAN_1M_GIFT_STORE_LINK",
		"PLAN_3M_GIFT_STORE_LINK",
		"PLAN_6M_GIFT_STORE_LINK",
		"PROMO_VIDEO_FILE_ID",
		"VERIFICATION_CODE_IMAGE_FILE_ID",
		"GIFT_CODE_IMAGE_FILE_ID",
	} {
		t.Setenv(key, "legacy-env-value")
	}

	cfg, err := loadConfig()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	values := map[string]string{
		"plan 1m usdc":       cfg.Plan1MUSDC,
		"plan 3m usdc":       cfg.Plan3MUSDC,
		"plan 6m usdc":       cfg.Plan6MUSDC,
		"plan 1m ton":        cfg.Plan1MTON,
		"plan 3m ton":        cfg.Plan3MTON,
		"plan 6m ton":        cfg.Plan6MTON,
		"plan 1m stars":      cfg.Plan1MStars,
		"plan 3m stars":      cfg.Plan3MStars,
		"plan 6m stars":      cfg.Plan6MStars,
		"gift store link":    cfg.GiftStoreLink,
		"promo video":        cfg.PromoVideoFileID,
		"verification image": cfg.VerificationImageID,
		"gift code image":    cfg.GiftCodeImageID,
	}
	for name, value := range values {
		if value != "" {
			t.Errorf("%s loaded from environment: %q", name, value)
		}
	}
	for _, slug := range []string{"1m", "3m", "6m"} {
		if value := cfg.PlanGiftStoreLinks[slug]; value != "" {
			t.Errorf("plan %s gift store link loaded from environment: %q", slug, value)
		}
	}
}

func TestResolveUserLanguageUsesEnglishFallback(t *testing.T) {
	if got := resolveUserLanguage("de-DE"); got != "de" {
		t.Fatalf("supported Telegram language = %q, want de", got)
	}
	if got := resolveUserLanguage("it-IT"); got != "en" {
		t.Fatalf("unsupported Telegram language fallback = %q, want en", got)
	}
	if got := resolveUserLanguage(""); got != "en" {
		t.Fatalf("missing Telegram language fallback = %q, want en", got)
	}
}

func TestLoadRuntimeSettingsUsesOnlyDatabaseValues(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(filepath.Join(t.TempDir(), "bot.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	cfg := Config{
		Plan1MUSDC:       "legacy-env-value",
		Plan1MUSDT:       "legacy-env-value",
		PromoVideoFileID: "legacy-env-value",
		PlanGiftStoreLinks: map[string]string{
			"1m": "legacy-env-value",
		},
	}
	if err := loadRuntimeSettings(ctx, database, &cfg); err != nil {
		t.Fatalf("load empty runtime settings: %v", err)
	}
	if cfg.Plan1MUSDC != "" || cfg.Plan1MUSDT != "" || cfg.PromoVideoFileID != "" || cfg.PlanGiftStoreLinks["1m"] != "" {
		t.Fatalf("missing database settings retained legacy fallbacks: %#v", cfg)
	}

	if err := database.SetSetting(ctx, "plan_1m_usdc", "25"); err != nil {
		t.Fatalf("set plan price: %v", err)
	}
	if err := database.SetSetting(ctx, "plan_1m_usdt", "25"); err != nil {
		t.Fatal(err)
	}
	if err := database.SetSetting(ctx, "promotional_video", "database-video-id"); err != nil {
		t.Fatalf("set promotional video: %v", err)
	}
	if err := loadRuntimeSettings(ctx, database, &cfg); err != nil {
		t.Fatalf("reload runtime settings: %v", err)
	}
	if cfg.Plan1MUSDC != "25" {
		t.Errorf("plan price = %q, want database value", cfg.Plan1MUSDC)
	}
	if cfg.Plan1MUSDT != "25" {
		t.Errorf("plan USDT price = %q, want database value", cfg.Plan1MUSDT)
	}
	if cfg.PromoVideoFileID != "database-video-id" {
		t.Errorf("promotional video = %q, want database value", cfg.PromoVideoFileID)
	}
}

func TestLoadRuntimeSettingsMigratesLegacyGiftStoreLinkWithoutRestoringDeletedPlanLink(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(filepath.Join(t.TempDir(), "bot.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer database.Close()

	if err := database.SetSetting(ctx, "gift_store_link", "https://legacy.example"); err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		PlanGiftStoreLinks: make(map[string]string),
	}
	if err := loadRuntimeSettings(ctx, database, &cfg); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"1m", "3m", "6m"} {
		if got := cfg.PlanGiftStoreLinks[slug]; got != "https://legacy.example" {
			t.Fatalf("plan %s legacy link = %q", slug, got)
		}
	}

	if err := database.SetSetting(ctx, "plan_1m_gift_store_link", ""); err != nil {
		t.Fatal(err)
	}
	if err := loadRuntimeSettings(ctx, database, &cfg); err != nil {
		t.Fatal(err)
	}
	if got := cfg.PlanGiftStoreLinks["1m"]; got != "" {
		t.Fatalf("deleted plan link was restored as %q", got)
	}
	if got := cfg.PlanGiftStoreLinks["3m"]; got != "https://legacy.example" {
		t.Fatalf("untouched plan did not retain legacy link: %q", got)
	}
}
