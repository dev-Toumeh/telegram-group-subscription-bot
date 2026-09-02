package bot

import (
	"errors"
	"strings"
	"testing"

	"wiki-subscription/internal/text"
)

func TestShouldSendEditFallback(t *testing.T) {
	if shouldSendEditFallback(nil) {
		t.Fatal("successful edit should not send a fallback message")
	}
	if shouldSendEditFallback(errors.New("Bad Request: message is not modified")) {
		t.Fatal("unchanged message should not send a duplicate")
	}
	if !shouldSendEditFallback(errors.New("Bad Request: there is no text in the message to edit")) {
		t.Fatal("media-to-text edit error should send the requested markup as a new message")
	}
}

func TestDemoGiftCardInstructionsShowCodesInTheirRelatedSteps(t *testing.T) {
	if generic := text.Message("en", text.MessageSendReferenceFirst); strings.Contains(generic, "1234567890123456") {
		t.Fatalf("verification prompt still contains the generic example: %q", generic)
	}
	message := demoGiftCardInstructions("en")
	if !strings.Contains(message, "<code>"+demoGiftCardVerificationCode+"</code>") {
		t.Fatalf("verification instructions do not contain the copyable verification code: %q", message)
	}
	if strings.Contains(message, demoGiftCardRedemptionCode) {
		t.Fatalf("verification instructions expose the Gift Card code too early: %q", message)
	}
	accepted := text.Message("en", text.MessageDemoVerificationAccepted, "10", demoGiftCardRedemptionCode)
	if !strings.Contains(accepted, "<code>"+demoGiftCardRedemptionCode+"</code>") {
		t.Fatalf("accepted-verification message does not contain the copyable Gift Card code: %q", accepted)
	}
}
