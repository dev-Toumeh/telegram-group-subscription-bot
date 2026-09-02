package payment

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (fn roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestUSDTToMicro(t *testing.T) {
	got, err := USDTToMicro("12.345678")
	if err != nil || got.String() != "12345678" {
		t.Fatalf("USDTToMicro() = %v, %v", got, err)
	}
	if _, err := USDTToMicro("1.0000001"); err == nil {
		t.Fatal("USDTToMicro accepted more than six decimals")
	}
}

func TestFindUSDTTransferMatchesOfficialContract(t *testing.T) {
	client := NewTONClient("https://example.test/api/v3", "key")
	client.httpClient = &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path != "/api/v3/jetton/transfers" || req.URL.Query().Get("jetton_master") != USDTJettonMasterAddress {
			t.Fatalf("unexpected request: %s", req.URL.String())
		}
		body := `{"jetton_transfers":[{"amount":"25000000","destination":"0:receive","jetton_master":"` + USDTJettonMasterAddress + `","transaction_hash":"usdt-hash","transaction_now":1700000000,"decoded_forward_payload":[0,0,0,0,87,73,75,73,45,49]}],"address_book":{"0:receive":{"user_friendly":"UQ_RECEIVE"}}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	payment, found, err := client.FindUSDTTransfer(context.Background(), "UQ_RECEIVE", "25", "WIKI-1", time.Unix(1699999000, 0))
	if err != nil || !found || payment.TxHash != "usdt-hash" {
		t.Fatalf("FindUSDTTransfer() = (%+v, %v, %v)", payment, found, err)
	}
}
