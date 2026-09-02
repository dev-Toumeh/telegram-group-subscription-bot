package paymentvideo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveUsesLanguageThenEnglishFallback(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "gift-card-en.mp4"), "english")
	mustWrite(t, filepath.Join(dir, "gift-card-ar.mp4"), "arabic")
	resolver := New(dir)

	arabic, err := resolver.Resolve(GiftCard, "ar")
	if err != nil || arabic.Language != "ar" || arabic.Fallback {
		t.Fatalf("Arabic asset = %#v, err=%v", arabic, err)
	}
	spanish, err := resolver.Resolve(GiftCard, "es")
	if err != nil || spanish.Language != "en" || !spanish.Fallback {
		t.Fatalf("Spanish fallback = %#v, err=%v", spanish, err)
	}
}

func TestResolveDetectsNewAndChangedFiles(t *testing.T) {
	dir := t.TempDir()
	englishPath := filepath.Join(dir, "usdt-en.mp4")
	mustWrite(t, englishPath, "english")
	resolver := New(dir)

	before, err := resolver.Resolve(USDT, "es")
	if err != nil {
		t.Fatal(err)
	}
	spanishPath := filepath.Join(dir, "usdt-es.mp4")
	mustWrite(t, spanishPath, "spanish-one")
	spanish, err := resolver.Resolve(USDT, "es")
	if err != nil || spanish.Language != "es" || spanish.Fallback {
		t.Fatalf("new Spanish asset = %#v, err=%v", spanish, err)
	}
	mustWrite(t, spanishPath, "spanish-two-longer")
	after, err := resolver.Resolve(USDT, "es")
	if err != nil {
		t.Fatal(err)
	}
	if before.Fingerprint == after.Fingerprint || spanish.Fingerprint == after.Fingerprint {
		t.Fatal("fingerprint did not change with selected file contents")
	}
}

func TestResolveFailsWhenNoVideoExists(t *testing.T) {
	if _, err := New(t.TempDir()).Resolve(GiftCard, "ar"); err == nil {
		t.Fatal("expected missing Arabic and English videos to fail")
	}
}

func mustWrite(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
		t.Fatal(err)
	}
}
