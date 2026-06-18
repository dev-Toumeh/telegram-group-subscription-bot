package payment

import "testing"

func TestTONToNano(t *testing.T) {
	tests := map[string]string{
		"1":            "1000000000",
		"1.5":          "1500000000",
		"0.000000001":  "1",
		"25.123456789": "25123456789",
	}
	for input, want := range tests {
		got, err := TONToNano(input)
		if err != nil {
			t.Fatalf("TONToNano(%q) error = %v", input, err)
		}
		if got.String() != want {
			t.Fatalf("TONToNano(%q) = %s, want %s", input, got.String(), want)
		}
	}
}

func TestTONToNanoRejectsTooManyDecimals(t *testing.T) {
	if _, err := TONToNano("1.0000000001"); err == nil {
		t.Fatal("TONToNano() error = nil, want error")
	}
}

func TestTONTransferURLIncludesAmountAndComment(t *testing.T) {
	got, err := TONTransferURL("UQTEST", "1.25", "WIKI-123-ABC")
	if err != nil {
		t.Fatalf("TONTransferURL() error = %v", err)
	}
	if got != "ton://transfer/UQTEST?amount=1250000000&text=WIKI-123-ABC" {
		t.Fatalf("TONTransferURL() = %q", got)
	}
}
