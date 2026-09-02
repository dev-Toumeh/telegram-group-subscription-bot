package bot

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"wiki-subscription/internal/db"
	"wiki-subscription/internal/text"
	descriptiontranslation "wiki-subscription/internal/translation"
)

type fakeDescriptionTranslator struct {
	result descriptiontranslation.Result
	err    error
}

func (f *fakeDescriptionTranslator) Translate(context.Context, string, []string) (descriptiontranslation.Result, error) {
	return f.result, f.err
}

func (f *fakeDescriptionTranslator) Close() error { return nil }

func localizedDescriptionTestApp(t *testing.T, translator descriptiontranslation.Service) *App {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "bot.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return &App{db: database, translator: translator}
}

func TestSaveLocalizedDescriptionStoresEveryLanguage(t *testing.T) {
	values := map[string]string{"en": "Hello", "de": "Hallo", "ar": "مرحبا", "es": "Hola", "fr": "Bonjour"}
	app := localizedDescriptionTestApp(t, &fakeDescriptionTranslator{result: descriptiontranslation.Result{DetectedLanguage: "en", Values: values}})

	if err := app.saveLocalizedDescription(context.Background(), "landing_page_description", "Hello"); err != nil {
		t.Fatal(err)
	}
	for lang, want := range values {
		got, err := app.db.LocalizedSetting(context.Background(), "landing_page_description", lang, "")
		if err != nil || got != want {
			t.Fatalf("%s value = %q, err=%v, want %q", lang, got, err, want)
		}
	}
}

func TestSaveLocalizedDescriptionTranslationFailureStoresSourceForEveryLanguage(t *testing.T) {
	app := localizedDescriptionTestApp(t, &fakeDescriptionTranslator{err: errors.New("service down")})
	if err := app.db.SetSetting(context.Background(), "landing_page_description", "previous"); err != nil {
		t.Fatal(err)
	}
	if err := app.saveLocalizedDescription(context.Background(), "landing_page_description", "replacement"); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "de", "ar", "es", "fr"} {
		got, err := app.db.LocalizedSetting(context.Background(), "landing_page_description", lang, "")
		if err != nil || got != "replacement" {
			t.Fatalf("%s value = %q, err=%v, want replacement", lang, got, err)
		}
	}
}

func TestSaveLocalizedDescriptionWithoutTranslatorStoresSourceForEveryLanguage(t *testing.T) {
	app := localizedDescriptionTestApp(t, nil)
	if err := app.saveLocalizedDescription(context.Background(), "landing_page_description", "Same everywhere"); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "de", "ar", "es", "fr"} {
		got, err := app.db.LocalizedSetting(context.Background(), "landing_page_description", lang, "")
		if err != nil || got != "Same everywhere" {
			t.Fatalf("%s value = %q, err=%v", lang, got, err)
		}
	}
}

func TestLandingPageDescriptionUsesLocalizedDefaultUntilCustomized(t *testing.T) {
	app := localizedDescriptionTestApp(t, nil)
	ctx := context.Background()

	if got, want := app.landingPageDescription(ctx, "de"), text.Message("de", text.MessagePromoDescription); got != want {
		t.Fatalf("default landing page description = %q, want %q", got, want)
	}
	if err := app.db.SetSetting(ctx, "landing_page_description:de", "  Benutzerdefinierter Text  "); err != nil {
		t.Fatal(err)
	}
	if got := app.landingPageDescription(ctx, "de"); got != "Benutzerdefinierter Text" {
		t.Fatalf("custom landing page description = %q", got)
	}
}
