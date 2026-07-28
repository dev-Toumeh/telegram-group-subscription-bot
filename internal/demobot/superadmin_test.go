package demobot

import (
	"context"
	"path/filepath"
	"testing"

	"wiki-subscription/internal/db"
)

func TestSaveTemplateValueUsesEnglishAsBaseFallback(t *testing.T) {
	ctx := context.Background()
	database, err := db.Open(filepath.Join(t.TempDir(), "template.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	if err := saveTemplateValue(ctx, database, "promotional_video:en", "english-file-id"); err != nil {
		t.Fatal(err)
	}
	if err := saveTemplateValue(ctx, database, "promotional_video:de", "german-file-id"); err != nil {
		t.Fatal(err)
	}
	base, err := database.Setting(ctx, "promotional_video", "")
	if err != nil || base != "english-file-id" {
		t.Fatalf("base value = %q, err=%v", base, err)
	}
	german, err := database.Setting(ctx, "promotional_video:de", "")
	if err != nil || german != "german-file-id" {
		t.Fatalf("German value = %q, err=%v", german, err)
	}
}
