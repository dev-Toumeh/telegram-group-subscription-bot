package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// USDTJettonMasterAddress is the official USD₮ (USDT) Jetton master contract on TON.
const USDTJettonMasterAddress = "EQCxE6mUtQJKFnGfaROTKOt1lZbDiiX1kCixRv7Nw2Id_sDs"

func USDTToMicro(amount string) (*big.Int, error) { return decimalToUnits(amount, 6, "USDT") }

func decimalToUnits(amount string, decimals int, currency string) (*big.Int, error) {
	amount = strings.TrimSpace(amount)
	parts := strings.Split(amount, ".")
	if amount == "" || len(parts) > 2 || parts[0] == "" {
		return nil, fmt.Errorf("invalid %s amount", currency)
	}
	whole, ok := new(big.Int).SetString(parts[0], 10)
	if !ok || whole.Sign() < 0 {
		return nil, fmt.Errorf("invalid %s amount", currency)
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil)
	result := new(big.Int).Mul(whole, scale)
	if len(parts) == 1 {
		return result, nil
	}
	if len(parts[1]) > decimals {
		return nil, fmt.Errorf("%s amount supports up to %d decimals", currency, decimals)
	}
	frac := parts[1] + strings.Repeat("0", decimals-len(parts[1]))
	fractional, ok := new(big.Int).SetString(frac, 10)
	if !ok {
		return nil, fmt.Errorf("invalid %s amount", currency)
	}
	return result.Add(result, fractional), nil
}

func USDTTransferURL(address, amountUSDT, comment string) (string, error) {
	micro, err := USDTToMicro(amountUSDT)
	if err != nil {
		return "", err
	}
	q := url.Values{}
	q.Set("jetton", USDTJettonMasterAddress)
	q.Set("amount", micro.String())
	q.Set("text", comment)
	return "ton://transfer/" + strings.TrimSpace(address) + "?" + q.Encode(), nil
}

func (c *TONClient) FindUSDTTransfer(ctx context.Context, address, amountUSDT, comment string, since time.Time) (TONPayment, bool, error) {
	expected, err := USDTToMicro(amountUSDT)
	if err != nil {
		return TONPayment{}, false, err
	}
	endpoint, err := url.Parse(c.baseURL + "/jetton/transfers")
	if err != nil {
		return TONPayment{}, false, err
	}
	q := endpoint.Query()
	q.Set("owner_address", address)
	q.Set("jetton_master", USDTJettonMasterAddress)
	q.Set("start_utime", fmt.Sprintf("%d", since.UTC().Unix()))
	q.Set("limit", "50")
	q.Set("sort", "desc")
	endpoint.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return TONPayment{}, false, err
	}
	if c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return TONPayment{}, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return TONPayment{}, false, fmt.Errorf("toncenter http %d", resp.StatusCode)
	}
	var response toncenterV3JettonTransfersResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return TONPayment{}, false, err
	}
	for _, transfer := range response.JettonTransfers {
		if transfer.TransactionNow < since.UTC().Unix() || transfer.TransactionAborted || !tonAddressMatches(transfer.Destination, address, response.AddressBook) || !tonAddressMatches(transfer.JettonMaster, USDTJettonMasterAddress, response.AddressBook) {
			continue
		}
		amount, ok := new(big.Int).SetString(transfer.Amount, 10)
		if !ok || amount.Cmp(expected) < 0 || strings.TrimSpace(jettonComment(transfer.DecodedForwardPayload)) != strings.TrimSpace(comment) {
			continue
		}
		return TONPayment{TxHash: transfer.TransactionHash}, true, nil
	}
	return TONPayment{}, false, nil
}

type toncenterV3JettonTransfersResponse struct {
	JettonTransfers []toncenterV3JettonTransfer   `json:"jetton_transfers"`
	AddressBook     map[string]toncenterV3Address `json:"address_book"`
}

type toncenterV3JettonTransfer struct {
	Amount                string          `json:"amount"`
	Destination           string          `json:"destination"`
	JettonMaster          string          `json:"jetton_master"`
	TransactionHash       string          `json:"transaction_hash"`
	TransactionNow        int64           `json:"transaction_now"`
	TransactionAborted    bool            `json:"transaction_aborted"`
	DecodedForwardPayload json.RawMessage `json:"decoded_forward_payload"`
}

type toncenterV3Address struct {
	UserFriendly string `json:"user_friendly"`
}

func tonAddressMatches(transactionAddress, configuredAddress string, addressBook map[string]toncenterV3Address) bool {
	transactionAddress = strings.TrimSpace(transactionAddress)
	configuredAddress = strings.TrimSpace(configuredAddress)
	if strings.EqualFold(transactionAddress, configuredAddress) {
		return true
	}
	address, ok := addressBook[transactionAddress]
	return ok && strings.TrimSpace(address.UserFriendly) == configuredAddress
}

func jettonComment(raw json.RawMessage) string {
	var object struct {
		Comment string `json:"comment"`
		Text    string `json:"text"`
	}
	if json.Unmarshal(raw, &object) == nil && (object.Comment != "" || object.Text != "") {
		if object.Comment != "" {
			return object.Comment
		}
		return object.Text
	}
	var value string
	if json.Unmarshal(raw, &value) == nil {
		return value
	}
	var bytes []int
	if json.Unmarshal(raw, &bytes) == nil {
		if len(bytes) >= 4 && bytes[0] == 0 && bytes[1] == 0 && bytes[2] == 0 && bytes[3] == 0 {
			bytes = bytes[4:]
		}
		out := make([]byte, 0, len(bytes))
		for _, b := range bytes {
			if b < 0 || b > 255 {
				return ""
			}
			out = append(out, byte(b))
		}
		return string(out)
	}
	return ""
}
