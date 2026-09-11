package bot

import (
	"errors"
	"strings"
	"testing"
)

func TestStarsPaymentHelpers(t *testing.T) {
	for _, status := range []string{"pending", "invoice_sent", "precheckout_approved"} {
		if !starsOrderAwaitingPayment(status) {
			t.Fatalf("status %q should accept a Stars payment", status)
		}
	}
	for _, status := range []string{"invoice_failed", "precheckout_rejected", "paid"} {
		if starsOrderAwaitingPayment(status) {
			t.Fatalf("status %q should reject a Stars payment", status)
		}
	}

	const token = "123456:secret"
	reason := starsFailureReason(errors.New("request https://api.telegram.org/bot"+token+"/sendInvoice failed"), token)
	if strings.Contains(reason, token) || !strings.Contains(reason, "<BOT_TOKEN>") {
		t.Fatalf("Stars failure reason was not redacted: %q", reason)
	}
	if got := len([]rune(starsFailureReason(errors.New(strings.Repeat("x", 1100)), token))); got != 1000 {
		t.Fatalf("Stars failure reason length = %d, want 1000", got)
	}
}
