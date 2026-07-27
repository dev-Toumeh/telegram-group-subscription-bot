package payment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const tonNano = 1_000_000_000

type TONClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type TONPayment struct {
	TxHash string
}

func NewTONClient(baseURL, apiKey string) *TONClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://toncenter.com/api/v3"
	}
	return &TONClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func NewTONComment(userID int64) (string, error) {
	var bytes [3]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("WIKI-%d-%s", userID, strings.ToUpper(hex.EncodeToString(bytes[:]))), nil
}

func TONTransferURL(address, amountTON, comment string) (string, error) {
	nano, err := TONToNano(amountTON)
	if err != nil {
		return "", err
	}
	query := url.Values{}
	query.Set("amount", nano.String())
	query.Set("text", comment)
	return "ton://transfer/" + strings.TrimSpace(address) + "?" + query.Encode(), nil
}

func TONToNano(amount string) (*big.Int, error) {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return nil, fmt.Errorf("TON amount is required")
	}
	parts := strings.Split(amount, ".")
	if len(parts) > 2 || parts[0] == "" {
		return nil, fmt.Errorf("invalid TON amount")
	}
	whole, ok := new(big.Int).SetString(parts[0], 10)
	if !ok || whole.Sign() < 0 {
		return nil, fmt.Errorf("invalid TON amount")
	}
	result := new(big.Int).Mul(whole, big.NewInt(tonNano))
	if len(parts) == 1 {
		return result, nil
	}
	frac := parts[1]
	if len(frac) > 9 {
		return nil, fmt.Errorf("TON amount supports up to 9 decimals")
	}
	frac += strings.Repeat("0", 9-len(frac))
	fractional, ok := new(big.Int).SetString(frac, 10)
	if !ok {
		return nil, fmt.Errorf("invalid TON amount")
	}
	return result.Add(result, fractional), nil
}

func (c *TONClient) FindPayment(ctx context.Context, address, amountTON, comment string, since time.Time) (TONPayment, bool, error) {
	expectedNano, err := TONToNano(amountTON)
	if err != nil {
		return TONPayment{}, false, err
	}
	endpoint, err := url.Parse(c.baseURL + "/transactions")
	if err != nil {
		return TONPayment{}, false, err
	}
	query := endpoint.Query()
	query.Set("account", address)
	query.Set("start_utime", fmt.Sprintf("%d", since.UTC().Unix()))
	query.Set("limit", "50")
	query.Set("sort", "desc")
	endpoint.RawQuery = query.Encode()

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

	var response toncenterV3TransactionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return TONPayment{}, false, err
	}

	for _, tx := range response.Transactions {
		if tx.Now < since.UTC().Unix() {
			continue
		}
		if tx.InMsg == nil || !tonAddressMatches(tx.InMsg.Destination, address, response.AddressBook) {
			continue
		}
		valueNano, ok := new(big.Int).SetString(tx.InMsg.Value, 10)
		if !ok || valueNano.Cmp(expectedNano) < 0 {
			continue
		}
		if tx.InMsg.MessageContent == nil || tx.InMsg.MessageContent.Decoded == nil ||
			tx.InMsg.MessageContent.Decoded.Type != "text_comment" ||
			strings.TrimSpace(tx.InMsg.MessageContent.Decoded.Comment) != strings.TrimSpace(comment) {
			continue
		}
		return TONPayment{TxHash: tx.Hash}, true, nil
	}

	return TONPayment{}, false, nil
}

type toncenterV3TransactionsResponse struct {
	Transactions []toncenterV3Transaction      `json:"transactions"`
	AddressBook  map[string]toncenterV3Address `json:"address_book"`
}

type toncenterV3Address struct {
	UserFriendly string `json:"user_friendly"`
}

type toncenterV3Transaction struct {
	Hash  string                  `json:"hash"`
	Now   int64                   `json:"now"`
	InMsg *toncenterV3MessageItem `json:"in_msg"`
}

type toncenterV3MessageItem struct {
	Destination    string                     `json:"destination"`
	Value          string                     `json:"value"`
	MessageContent *toncenterV3MessageContent `json:"message_content"`
}

type toncenterV3MessageContent struct {
	Decoded *toncenterV3DecodedMessage `json:"decoded"`
}

type toncenterV3DecodedMessage struct {
	Type    string `json:"type"`
	Comment string `json:"comment"`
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

func ParseRFC3339Time(value string) time.Time {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Now().UTC().Add(-24 * time.Hour)
	}
	return parsed
}
