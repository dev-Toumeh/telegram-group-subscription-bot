package demobot

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/go-telegram/bot/models"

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

func TestNormalCommandCancelsPendingSuperadminInputAndContinues(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "template.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ownerID := int64(1234)
	if err := database.SetSetting(ctx, superadminPendingTextKey(ownerID), "landing_page_description:en"); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}

	app := &App{cfg: config{OwnerID: ownerID, TemplatePath: path}}
	consumed := app.handleSuperadminMessage(ctx, &models.Update{Message: &models.Message{
		Text: "/user",
		Chat: models.Chat{ID: ownerID},
		From: &models.User{ID: ownerID},
	}})
	if consumed {
		t.Fatal("normal command was consumed by pending superadmin input")
	}

	database, err = db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if pending, err := database.Setting(ctx, superadminPendingTextKey(ownerID), "missing"); err != nil || pending != "" {
		t.Fatalf("pending text = %q, err=%v", pending, err)
	}
}
