package paymentvideo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLanguageFallbackAndLiveAddition(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gift-card-en.mp4"), []byte("en"), 0o644); err != nil {
		t.Fatal(err)
	}
	resolver := New(dir)
	asset, err := resolver.Resolve(GiftCard, "ar")
	if err != nil || asset.Language != "en" || !asset.Fallback {
		t.Fatalf("fallback=%#v err=%v", asset, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gift-card-ar.mp4"), []byte("ar"), 0o644); err != nil {
		t.Fatal(err)
	}
	asset, err = resolver.Resolve(GiftCard, "ar")
	if err != nil || asset.Language != "ar" || asset.Fallback {
		t.Fatalf("Arabic=%#v err=%v", asset, err)
	}
}

func TestResolveNoVideos(t *testing.T) {
	if _, err := New(t.TempDir()).Resolve(USDT, "fr"); err == nil {
		t.Fatal("expected error")
	}
}
