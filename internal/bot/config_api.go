package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	applogging "wiki-subscription/internal/shared/logging"
)

const (
	botConfigAPIVersion      = 1
	botConfigRequestTimeout  = 3 * time.Second
	botConfigMaxResponseSize = 64 << 10
)

type botConfigAPIResponse struct {
	Version  int                       `json:"version"`
	Bot      botConfigBotResponse      `json:"bot"`
	Platform botConfigPlatformResponse `json:"platform"`
	Payments botConfigPaymentResponse  `json:"payments"`
}

type botConfigBotResponse struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

type botConfigPlatformResponse struct {
	BaseURL                string `json:"base_url"`
	ManageBotURL           string `json:"manage_bot_url"`
	GiftCardCredentialsURL string `json:"gift_card_credentials_url"`
	TelegramWalletURL      string `json:"telegram_wallet_url"`
}

type botConfigPaymentResponse struct {
	BinanceGiftCard *botConfigBinanceResponse `json:"binance_gift_card"`
	TelegramWallet  *botConfigWalletResponse  `json:"telegram_wallet"`
}

type botConfigBinanceResponse struct {
	Supported                 bool     `json:"supported"`
	Configured                bool     `json:"configured"`
	SetupURL                  string   `json:"setup_url"`
	MissingCredentialsMessage string   `json:"missing_credentials_message"`
	APIKey                    string   `json:"api_key"`
	APISecret                 string   `json:"api_secret"`
	Currencies                []string `json:"currencies"`
}

type botConfigWalletResponse struct {
	Supported                 bool   `json:"supported"`
	Configured                bool   `json:"configured"`
	SetupURL                  string `json:"setup_url"`
	MissingCredentialsMessage string `json:"missing_credentials_message"`
	ReceiveAddress            string `json:"receive_address"`
	APIKey                    string `json:"api_key"`
	APIBaseURL                string `json:"api_base_url"`
}

func resolveBotConfigAPI(ctx context.Context, base Config) Config {
	return resolveBotConfigAPIWithFetcher(ctx, base, fetchBotConfigAPI)
}

type botConfigFetcher func(context.Context, string, string) (botConfigAPIResponse, error)

func resolveBotConfigAPIWithFetcher(ctx context.Context, base Config, fetch botConfigFetcher) Config {
	cfg := base
	apiURL := strings.TrimSpace(cfg.BotConfigAPIURL)
	token := strings.TrimSpace(cfg.BotConfigAPIToken)
	if apiURL == "" && token == "" {
		return cfg
	}
	if apiURL == "" || token == "" {
		applogging.Eventf("[BOT_CONFIG] invalid_bootstrap_config using_local_payment_credentials=true")
		return cfg
	}

	result, err := fetch(ctx, apiURL, token)
	if err != nil {
		applogging.Eventf("[BOT_CONFIG] request_failed using_local_payment_credentials=true error=%v", err)
		return cfg
	}
	applyBotConfigAPI(&cfg, result)
	return cfg
}

func fetchBotConfigAPI(ctx context.Context, baseURL, token string) (botConfigAPIResponse, error) {
	client := &http.Client{
		Timeout: botConfigRequestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return fmt.Errorf("redirects are not allowed")
		},
	}
	return fetchBotConfigAPIWithClient(ctx, client, baseURL, token)
}

func fetchBotConfigAPIWithClient(ctx context.Context, client *http.Client, baseURL, token string) (botConfigAPIResponse, error) {
	endpoint, err := botConfigEndpoint(baseURL)
	if err != nil {
		return botConfigAPIResponse{}, fmt.Errorf("invalid API URL")
	}

	requestCtx, cancel := context.WithTimeout(ctx, botConfigRequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return botConfigAPIResponse{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	response, err := client.Do(req)
	if err != nil {
		return botConfigAPIResponse{}, fmt.Errorf("request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return botConfigAPIResponse{}, fmt.Errorf("unexpected HTTP status %d", response.StatusCode)
	}

	limited := io.LimitReader(response.Body, botConfigMaxResponseSize+1)
	body, err := io.ReadAll(limited)
	if err != nil {
		return botConfigAPIResponse{}, fmt.Errorf("read response: %w", err)
	}
	if len(body) > botConfigMaxResponseSize {
		return botConfigAPIResponse{}, fmt.Errorf("response exceeds size limit")
	}
	var result botConfigAPIResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return botConfigAPIResponse{}, fmt.Errorf("decode response")
	}
	if result.Version != botConfigAPIVersion {
		return botConfigAPIResponse{}, fmt.Errorf("unsupported response version %d", result.Version)
	}
	return result, nil
}

func botConfigEndpoint(value string) (*url.URL, error) {
	endpoint, err := url.Parse(strings.TrimSpace(value))
	if err != nil || endpoint.Scheme != "http" || endpoint.Host == "" || !isLoopbackHost(endpoint.Hostname()) || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return nil, fmt.Errorf("invalid API URL")
	}

	switch strings.TrimRight(endpoint.Path, "/") {
	case "":
		endpoint.Path = "/v1/bot-config"
	case "/v1/bot-config":
		endpoint.Path = "/v1/bot-config"
	default:
		return nil, fmt.Errorf("invalid API URL path")
	}
	return endpoint, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(strings.TrimSpace(host), "localhost") {
		return true
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	return ip != nil && ip.IsLoopback()
}

func applyBotConfigAPI(cfg *Config, result botConfigAPIResponse) {
	applyPlatformLinks(cfg, result.Platform)

	if gift := result.Payments.BinanceGiftCard; gift == nil {
		applogging.Eventf("[BOT_CONFIG] gift_card_response_missing using_local_credentials=true")
	} else if gift.Configured {
		currencies := normalizedConfigCurrencies(gift.Currencies)
		if strings.TrimSpace(gift.APIKey) == "" || strings.TrimSpace(gift.APISecret) == "" || currencies == "" {
			applogging.Eventf("[BOT_CONFIG] gift_card_response_incomplete using_local_credentials=true")
		} else {
			cfg.BinanceAPIKey = strings.TrimSpace(gift.APIKey)
			cfg.BinanceAPISecret = strings.TrimSpace(gift.APISecret)
			cfg.BinanceGiftCurrencies = currencies
			applogging.Eventf("[BOT_CONFIG] gift_card_source=api configured=true")
		}
	} else {
		applogging.Eventf("[BOT_CONFIG] gift_card_source=local api_configured=false local_configured=%v", localGiftCardCredentialsConfigured(*cfg))
	}
	if gift := result.Payments.BinanceGiftCard; gift != nil {
		if validHTTPURL(gift.SetupURL) {
			cfg.GiftCardCredentialsURL = strings.TrimSpace(gift.SetupURL)
		}
		if strings.TrimSpace(gift.MissingCredentialsMessage) != "" {
			cfg.GiftCardCredentialsMessage = strings.TrimSpace(gift.MissingCredentialsMessage)
		}
	}

	if wallet := result.Payments.TelegramWallet; wallet == nil {
		applogging.Eventf("[BOT_CONFIG] telegram_wallet_response_missing using_local_credentials=true")
	} else if wallet.Configured {
		if strings.TrimSpace(wallet.ReceiveAddress) == "" || strings.TrimSpace(wallet.APIKey) == "" || !validHTTPURL(wallet.APIBaseURL) {
			applogging.Eventf("[BOT_CONFIG] telegram_wallet_response_incomplete using_local_credentials=true")
		} else {
			cfg.TONReceiveAddress = strings.TrimSpace(wallet.ReceiveAddress)
			cfg.TONAPIKey = strings.TrimSpace(wallet.APIKey)
			cfg.TONAPIBaseURL = strings.TrimRight(strings.TrimSpace(wallet.APIBaseURL), "/")
			applogging.Eventf("[BOT_CONFIG] telegram_wallet_source=api configured=true")
		}
	} else {
		applogging.Eventf("[BOT_CONFIG] telegram_wallet_source=local api_configured=false local_configured=%v", localUSDTCredentialsConfigured(*cfg))
	}
	if wallet := result.Payments.TelegramWallet; wallet != nil {
		if validHTTPURL(wallet.SetupURL) {
			cfg.TelegramWalletURL = strings.TrimSpace(wallet.SetupURL)
		}
		if strings.TrimSpace(wallet.MissingCredentialsMessage) != "" {
			cfg.TelegramWalletMessage = strings.TrimSpace(wallet.MissingCredentialsMessage)
		}
	}
}

func applyPlatformLinks(cfg *Config, platform botConfigPlatformResponse) {
	if validHTTPURL(platform.BaseURL) {
		cfg.BotPlatformBaseURL = strings.TrimRight(strings.TrimSpace(platform.BaseURL), "/")
	}
	if validHTTPURL(platform.GiftCardCredentialsURL) {
		cfg.GiftCardCredentialsURL = strings.TrimSpace(platform.GiftCardCredentialsURL)
	} else {
		applogging.Eventf("[BOT_CONFIG] gift_card_credentials_url_invalid using_local_url=true")
	}
	if validHTTPURL(platform.TelegramWalletURL) {
		cfg.TelegramWalletURL = strings.TrimSpace(platform.TelegramWalletURL)
	} else {
		applogging.Eventf("[BOT_CONFIG] telegram_wallet_url_invalid using_local_url=true")
	}
}

func normalizedConfigCurrencies(values []string) string {
	seen := make(map[string]bool)
	var result []string
	for _, value := range values {
		value = strings.ToUpper(strings.TrimSpace(value))
		if (value == "USDC" || value == "USDT") && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return strings.Join(result, ",")
}

func validHTTPURL(value string) bool {
	parsed, err := url.Parse(strings.TrimSpace(value))
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

func localGiftCardCredentialsConfigured(cfg Config) bool {
	return strings.TrimSpace(cfg.BinanceAPIKey) != "" && strings.TrimSpace(cfg.BinanceAPISecret) != ""
}

func localUSDTCredentialsConfigured(cfg Config) bool {
	return strings.TrimSpace(cfg.TONReceiveAddress) != "" && strings.TrimSpace(cfg.TONAPIKey) != ""
}
