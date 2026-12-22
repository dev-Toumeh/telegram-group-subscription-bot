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

func TestCredentialMessagesExplainAssignmentWithoutFakeUsername(t *testing.T) {
	for _, key := range []Key{MessageGiftCardCredentialsRequired, MessageUSDTCredentialsRequired} {
		message := Message("en", key)
		if !strings.Contains(message, "this bot") || !strings.Contains(message, "My Bots") {
			t.Fatalf("credential message %q does not explain bot assignment", message)
		}
		if strings.Contains(message, "@botusername") {
			t.Fatalf("credential message contains a fake username: %q", message)
		}
		if strings.Contains(message, "http://") || strings.Contains(message, "https://") {
			t.Fatalf("credential message contains a URL: %q", message)
		}
	}
}

func TestMissingPaymentCredentialMessagesAreMethodSpecific(t *testing.T) {
	if message := Message("en", MessageGiftCardPaymentMissingConfig); !strings.Contains(message, "Gift Card") {
		t.Fatalf("gift-card unavailable message = %q", message)
	}
	if message := Message("en", MessageUSDTPaymentMissingConfig); !strings.Contains(message, "USDT") {
		t.Fatalf("USDT unavailable message = %q", message)
	}
}

func TestWithMenuDividerKeepsLandingPageMarkupWidth(t *testing.T) {
	got := WithMenuDivider("  Custom landing page  ")
	if got != "Custom landing page"+menuDivider {
		t.Fatalf("landing page with divider = %q", got)
	}
}

func TestDefaultLandingPageExplainsHowToReplaceItInEveryLanguage(t *testing.T) {
	for _, lang := range supportedLanguages {
		if message := Message(string(lang), MessagePromoDescription); !strings.Contains(message, "/admin") {
			t.Errorf("%s default landing page text = %q", lang, message)
		}
	}
}
