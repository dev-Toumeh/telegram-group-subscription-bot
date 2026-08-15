package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	applogging "wiki-subscription/internal/shared/logging"
)

type BinanceClient struct {
	apiKey     string
	apiSecret  string
	baseURL    string
	debugLog   bool
	httpClient *http.Client
}

type VerifyResult struct {
	Valid  bool
	Token  string
	Amount string
}

type RedeemResult struct {
	ReferenceNo string
	Token       string
	Amount      string
}

type BinanceAPIError struct {
	Code    string
	Message string
}

func (e BinanceAPIError) Error() string {
	if e.Code == "" {
		return e.Message
	}
	return e.Code + ": " + e.Message
}

type binanceEnvelope[T any] struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	Success bool   `json:"success"`
}

func NewBinanceClient(apiKey, apiSecret string, debugLog bool) *BinanceClient {
	return &BinanceClient{
		apiKey:     apiKey,
		apiSecret:  apiSecret,
		baseURL:    "https://api.binance.com",
		debugLog:   debugLog,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *BinanceClient) Enabled() bool {
	return c.apiKey != "" && c.apiSecret != ""
}

func (c *BinanceClient) Verify(ctx context.Context, referenceNo string) (VerifyResult, error) {
	applogging.Eventf("[BINANCE] verify request reference=%s", maskCode(referenceNo))
	params := url.Values{}
	params.Set("referenceNo", referenceNo)
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
	params.Set("recvWindow", "5000")

	var envelope binanceEnvelope[struct {
		Valid  bool   `json:"valid"`
		Token  string `json:"token"`
		Amount string `json:"amount"`
	}]

	if err := c.signedRequest(ctx, http.MethodGet, "/sapi/v1/giftcard/verify", params, &envelope); err != nil {
		applogging.Eventf("[BINANCE] verify error reference=%s error=%v", maskCode(referenceNo), err)
		return VerifyResult{}, err
	}
	applogging.Eventf("[BINANCE] verify response reference=%s success=%v code=%s message=%s valid=%v token=%s amount=%s", maskCode(referenceNo), envelope.Success, envelope.Code, envelope.Message, envelope.Data.Valid, envelope.Data.Token, envelope.Data.Amount)
	if !envelope.Success {
		return VerifyResult{}, BinanceAPIError{Code: envelope.Code, Message: envelope.Message}
	}

	return VerifyResult{
		Valid:  envelope.Data.Valid,
		Token:  envelope.Data.Token,
		Amount: envelope.Data.Amount,
	}, nil
}

func (c *BinanceClient) Redeem(ctx context.Context, code, externalUID string) (RedeemResult, error) {
	applogging.Eventf("[BINANCE] redeem request code=%s external_uid=%s", maskCode(code), externalUID)
	params := url.Values{}
	params.Set("code", code)
	params.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))
	params.Set("recvWindow", "5000")
	if externalUID != "" {
		params.Set("externalUid", externalUID)
	}

	var envelope binanceEnvelope[struct {
		ReferenceNo string `json:"referenceNo"`
		Token       string `json:"token"`
		Amount      string `json:"amount"`
	}]

	if err := c.signedRequest(ctx, http.MethodPost, "/sapi/v1/giftcard/redeemCode", params, &envelope); err != nil {
		applogging.Eventf("[BINANCE] redeem error code=%s error=%v", maskCode(code), err)
		return RedeemResult{}, err
	}
	applogging.Eventf("[BINANCE] redeem response code=%s success=%v api_code=%s message=%s reference=%s token=%s amount=%s", maskCode(code), envelope.Success, envelope.Code, envelope.Message, maskCode(envelope.Data.ReferenceNo), envelope.Data.Token, envelope.Data.Amount)
	if !envelope.Success {
		return RedeemResult{}, BinanceAPIError{Code: envelope.Code, Message: envelope.Message}
	}

	return RedeemResult{
		ReferenceNo: envelope.Data.ReferenceNo,
		Token:       envelope.Data.Token,
		Amount:      envelope.Data.Amount,
	}, nil
}

func (c *BinanceClient) signedRequest(ctx context.Context, method, path string, params url.Values, out any) error {
	if !c.Enabled() {
		return fmt.Errorf("Binance API keys are missing")
	}

	query := params.Encode()
	signature := c.sign(query)
	fullURL := c.baseURL + path + "?" + query + "&signature=" + signature
	if c.debugLog {
		applogging.Eventf("[BINANCE] http request method=%s path=%s query=%s", method, path, query)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, nil)
	if err != nil {
		if c.debugLog {
			applogging.Eventf("[BINANCE] http request_build_error method=%s path=%s error=%v", method, path, err)
		}
		return err
	}
	req.Header.Set("X-MBX-APIKEY", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		if c.debugLog {
			applogging.Eventf("[BINANCE] http transport_error method=%s path=%s error=%v", method, path, err)
		}
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		if c.debugLog {
			applogging.Eventf("[BINANCE] http read_body_error method=%s path=%s status=%d error=%v", method, path, resp.StatusCode, err)
		}
		return err
	}
	if c.debugLog {
		applogging.Eventf("[BINANCE] http response method=%s path=%s status=%d body=%s", method, path, resp.StatusCode, limitLogBody(string(body)))
	}
	if resp.StatusCode >= 400 {
		applogging.Eventf("[BINANCE] http error method=%s path=%s status=%d body=%s", method, path, resp.StatusCode, limitLogBody(string(body)))
		return fmt.Errorf("binance http %d: %s", resp.StatusCode, string(body))
	}
	if err := json.Unmarshal(body, out); err != nil {
		if c.debugLog {
			applogging.Eventf("[BINANCE] http decode_error method=%s path=%s status=%d error=%v body=%s", method, path, resp.StatusCode, err, limitLogBody(string(body)))
		}
		return err
	}
	return nil
}

func maskCode(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 6 {
		return "***"
	}
	return value[:4] + "..." + value[len(value)-4:]
}

func limitLogBody(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 500 {
		return value
	}
	return value[:500] + "...[truncated]"
}

func (c *BinanceClient) sign(payload string) string {
	mac := hmac.New(sha256.New, []byte(c.apiSecret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
