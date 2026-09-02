package payment

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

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

func TestNewTONCommentUsesSGBPrefix(t *testing.T) {
	comment, err := NewTONComment(123)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(comment, "SGB-123-") {
		t.Fatalf("comment = %q", comment)
	}
}

func TestTONTransferURLIncludesAmountAndComment(t *testing.T) {
	got, err := TONTransferURL("UQTEST", "1.25", "SubscribeGroupBot-123-ABC")
	if err != nil {
		t.Fatalf("TONTransferURL() error = %v", err)
	}
	if got != "ton://transfer/UQTEST?amount=1250000000&text=SubscribeGroupBot-123-ABC" {
		t.Fatalf("TONTransferURL() = %q", got)
	}
}

func TestTONClientFindPaymentUsesV3AndMatchesTextComment(t *testing.T) {
	since := time.Unix(1_700_000_000, 0).UTC()
	client := NewTONClient("https://toncenter.example/api/v3", "test-key")
	client.httpClient = &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/v3/transactions" {
			t.Fatalf("path = %q, want /api/v3/transactions", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("account") != "UQ_RECEIVE" || query.Get("start_utime") != "1700000000" || query.Get("limit") != "50" || query.Get("sort") != "desc" {
			t.Fatalf("unexpected query: %s", r.URL.RawQuery)
		}
		if got := r.Header.Get("X-API-Key"); got != "test-key" {
			t.Fatalf("X-API-Key = %q", got)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{
			"address_book":{"0:RECEIVE":{"user_friendly":"UQ_RECEIVE"}},
			"transactions": [
				{"hash":"too-old","now":1699999999,"in_msg":{"destination":"0:RECEIVE","value":"2000000000","message_content":{"decoded":{"type":"text_comment","comment":"SubscribeGroupBot-123-ABC"}}}},
				{"hash":"payment-hash","now":1700000001,"in_msg":{"destination":"0:RECEIVE","value":"1500000000","message_content":{"decoded":{"type":"text_comment","comment":"SubscribeGroupBot-123-ABC"}}}}
			]
		}`)),
		}, nil
	})}
	payment, found, err := client.FindPayment(context.Background(), "UQ_RECEIVE", "1.5", "SubscribeGroupBot-123-ABC", since)
	if err != nil {
		t.Fatalf("FindPayment() error = %v", err)
	}
	if !found || payment.TxHash != "payment-hash" {
		t.Fatalf("FindPayment() = (%+v, %v), want payment-hash, true", payment, found)
	}
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNewTONClientDefaultsToV3(t *testing.T) {
	if got := NewTONClient("", "").baseURL; got != "https://toncenter.com/api/v3" {
		t.Fatalf("default base URL = %q", got)
	}
}
