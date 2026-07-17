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
