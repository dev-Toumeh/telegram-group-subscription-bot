package text

import "testing"

func TestResolveTelegramLanguage(t *testing.T) {
	tests := map[string]string{
		"en-US":  "en",
		"de-DE":  "de",
		"ar":     "ar",
		"es-419": "es",
		"fr-FR":  "fr",
		"it":     "ar",
	}
	for raw, want := range tests {
		if got := ResolveTelegramLanguage(raw, "ar"); got != want {
			t.Fatalf("ResolveTelegramLanguage(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestSupportedLanguageCodes(t *testing.T) {
	want := []string{"en", "de", "ar", "es", "fr"}
	got := SupportedLanguageCodes()
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("supported languages = %#v, want %#v", got, want)
		}
	}
}
