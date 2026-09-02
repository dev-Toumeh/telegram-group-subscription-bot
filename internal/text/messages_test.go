package text

import (
	"strings"
	"testing"
)

func TestEveryBuiltInTextHasEverySupportedLanguage(t *testing.T) {
	for key, values := range buttons {
		for _, lang := range supportedLanguages {
			if strings.TrimSpace(values[lang]) == "" {
				t.Fatalf("button %q is missing %q", key, lang)
			}
		}
	}
	for key, values := range messages {
		for _, lang := range supportedLanguages {
			if strings.TrimSpace(values[lang]) == "" {
				t.Fatalf("message %q is missing %q", key, lang)
			}
		}
	}
}

func TestInvalidVerificationMessageDoesNotShowGiftCodeExample(t *testing.T) {
	message := Message("ar", MessageVerificationCodeInvalid)

	if strings.Contains(message, "A1B2C3D4E5F6G7H8") {
		t.Fatal("verification invalid message should not show the gift-code example")
	}
	if !strings.Contains(message, "1234567890123456") {
		t.Fatal("verification invalid message should show the verification-code example")
	}
}

func TestInvalidGiftCodeMessageDoesNotShowVerificationCodeExample(t *testing.T) {
	message := Message("ar", MessageGiftCodeInvalid)

	if strings.Contains(message, "1234567890123456") {
		t.Fatal("gift-code invalid message should not show the verification-code example")
	}
	if !strings.Contains(message, "A1B2C3D4E5F6G7H8") {
		t.Fatal("gift-code invalid message should show the gift-code example")
	}
}

func TestDefaultLandingPageDescriptionGuidesConfigurationInEveryLanguage(t *testing.T) {
	for _, lang := range supportedLanguages {
		message := Message(string(lang), MessagePromoDescription)
		if !strings.Contains(message, "/admin") {
			t.Fatalf("%s default landing description does not explain configuration: %q", lang, message)
		}
	}
}

func TestWithMenuDividerKeepsLandingPageMarkupWidth(t *testing.T) {
	got := WithMenuDivider("  Custom landing page  ")
	if got != "Custom landing page"+menuDivider {
		t.Fatalf("landing page with divider = %q", got)
	}
}
