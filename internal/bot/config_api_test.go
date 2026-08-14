package bot

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type configRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn configRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func configTestClient(handler func(*http.Request) (int, string)) *http.Client {
	return &http.Client{Transport: configRoundTripFunc(func(request *http.Request) (*http.Response, error) {
		status, body := handler(request)
		return &http.Response{
			StatusCode: status,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})}
}

func TestFetchBotConfigAPI(t *testing.T) {
	const token = "instance-secret-token"
	client := configTestClient(func(request *http.Request) (int, string) {
		if request.URL.Path != "/v1/bot-config" {
			t.Errorf("path = %q", request.URL.Path)
		}
		if got := request.Header.Get("Authorization"); got != "Bearer "+token {
			t.Errorf("authorization = %q", got)
		}
		return http.StatusOK, `{"version":1,"platform":{"base_url":"https://bots.example.com","gift_card_credentials_url":"https://bots.example.com/account/gift-card-credentials","telegram_wallet_url":"https://bots.example.com/account/telegram-wallets"},"payments":{"binance_gift_card":{"configured":false},"telegram_wallet":{"configured":false}}}`
	})

	result, err := fetchBotConfigAPIWithClient(context.Background(), client, "http://127.0.0.1:8081", token)
	if err != nil {
		t.Fatal(err)
	}
	if result.Version != 1 || result.Platform.TelegramWalletURL == "" {
		t.Fatalf("unexpected response: %#v", result)
	}
}

func TestFetchBotConfigAPIAcceptsFullEndpoint(t *testing.T) {
	client := configTestClient(func(request *http.Request) (int, string) {
		if request.URL.Path != "/v1/bot-config" {
			t.Errorf("path = %q", request.URL.Path)
		}
		return http.StatusOK, `{"version":1}`
	})

	if _, err := fetchBotConfigAPIWithClient(context.Background(), client, "http://127.0.0.1:8081/v1/bot-config", "token"); err != nil {
		t.Fatal(err)
	}
}

func TestApplyBotConfigAPIOverridesCompleteMethodsIndependently(t *testing.T) {
	cfg := Config{
		BinanceAPIKey:         "local-binance-key",
		BinanceAPISecret:      "local-binance-secret",
		BinanceGiftCurrencies: "USDC",
		TONReceiveAddress:     "local-wallet",
		TONAPIKey:             "local-ton-key",
		TONAPIBaseURL:         "https://local-ton.example/v3",
	}
	applyBotConfigAPI(&cfg, botConfigAPIResponse{
		Version: 1,
		Platform: botConfigPlatformResponse{
			BaseURL:                "https://bots.example.com",
			GiftCardCredentialsURL: "https://bots.example.com/account/gift-card-credentials",
			TelegramWalletURL:      "https://bots.example.com/account/telegram-wallets",
		},
		Payments: botConfigPaymentResponse{
			BinanceGiftCard: &botConfigBinanceResponse{
				Configured: true, SetupURL: "https://bots.example.com/gift-setup",
				MissingCredentialsMessage: "Set up Gift Cards for @RealBot under My Bots.",
				APIKey:                    "api-binance-key", APISecret: "api-binance-secret", Currencies: []string{"USDT", "USDC", "USDT"},
			},
			TelegramWallet: &botConfigWalletResponse{
				Configured: false, SetupURL: "https://bots.example.com/wallet-setup",
				MissingCredentialsMessage: "Set up Telegram Wallet for @RealBot under My Bots.",
			},
		},
	})

	if cfg.BinanceAPIKey != "api-binance-key" || cfg.BinanceAPISecret != "api-binance-secret" || cfg.BinanceGiftCurrencies != "USDT,USDC" {
		t.Fatalf("API Binance config was not applied: %#v", cfg)
	}
	if cfg.TONReceiveAddress != "local-wallet" || cfg.TONAPIKey != "local-ton-key" {
		t.Fatalf("local wallet fallback was not preserved: %#v", cfg)
	}
	if cfg.GiftCardCredentialsURL != "https://bots.example.com/gift-setup" || cfg.TelegramWalletURL != "https://bots.example.com/wallet-setup" {
		t.Fatalf("platform URLs were not applied: %#v", cfg)
	}
	if cfg.GiftCardCredentialsMessage != "Set up Gift Cards for @RealBot under My Bots." || cfg.TelegramWalletMessage != "Set up Telegram Wallet for @RealBot under My Bots." {
		t.Fatalf("API credential messages were not applied: %#v", cfg)
	}
}

func TestApplyBotConfigAPIFallsBackFromIncompleteConfiguredMethods(t *testing.T) {
	cfg := Config{
		BinanceAPIKey:     "local-binance-key",
		BinanceAPISecret:  "local-binance-secret",
		TONReceiveAddress: "local-wallet",
		TONAPIKey:         "local-ton-key",
		TONAPIBaseURL:     "https://toncenter.com/api/v3",
	}
	applyBotConfigAPI(&cfg, botConfigAPIResponse{Version: 1, Payments: botConfigPaymentResponse{
		BinanceGiftCard: &botConfigBinanceResponse{Configured: true, APIKey: "incomplete"},
		TelegramWallet:  &botConfigWalletResponse{Configured: true, ReceiveAddress: "incomplete"},
	}})

	if cfg.BinanceAPIKey != "local-binance-key" || cfg.BinanceAPISecret != "local-binance-secret" {
		t.Fatalf("incomplete API Binance config replaced local fallback: %#v", cfg)
	}
	if cfg.TONReceiveAddress != "local-wallet" || cfg.TONAPIKey != "local-ton-key" {
		t.Fatalf("incomplete API wallet config replaced local fallback: %#v", cfg)
	}
}

func TestApplyBotConfigAPIOverridesCompleteTelegramWallet(t *testing.T) {
	cfg := Config{
		TONReceiveAddress: "local-wallet",
		TONAPIKey:         "local-ton-key",
		TONAPIBaseURL:     "https://local-ton.example/v3",
	}
	applyBotConfigAPI(&cfg, botConfigAPIResponse{Version: 1, Payments: botConfigPaymentResponse{
		BinanceGiftCard: &botConfigBinanceResponse{Configured: false},
		TelegramWallet: &botConfigWalletResponse{
			Configured: true, ReceiveAddress: "api-wallet", APIKey: "api-ton-key", APIBaseURL: "https://toncenter.com/api/v3/",
		},
	}})

	if cfg.TONReceiveAddress != "api-wallet" || cfg.TONAPIKey != "api-ton-key" || cfg.TONAPIBaseURL != "https://toncenter.com/api/v3" {
		t.Fatalf("API wallet config was not applied: %#v", cfg)
	}
}

func TestResolveBotConfigAPIFetchesEachTimeWithoutMutatingLocalFallback(t *testing.T) {
	base := Config{
		BotConfigAPIURL:       "http://127.0.0.1:8081",
		BotConfigAPIToken:     "instance-token",
		BinanceAPIKey:         "local-key",
		BinanceAPISecret:      "local-secret",
		BinanceGiftCurrencies: "USDC",
	}
	calls := 0
	fetch := func(context.Context, string, string) (botConfigAPIResponse, error) {
		calls++
		gift := &botConfigBinanceResponse{Configured: false}
		if calls == 1 {
			gift = &botConfigBinanceResponse{
				Configured: true, APIKey: "managed-key", APISecret: "managed-secret", Currencies: []string{"USDT"},
			}
		}
		return botConfigAPIResponse{Version: 1, Payments: botConfigPaymentResponse{BinanceGiftCard: gift}}, nil
	}

	first := resolveBotConfigAPIWithFetcher(context.Background(), base, fetch)
	second := resolveBotConfigAPIWithFetcher(context.Background(), base, fetch)

	if calls != 2 {
		t.Fatalf("config fetch calls = %d, want 2", calls)
	}
	if first.BinanceAPIKey != "managed-key" || first.BinanceGiftCurrencies != "USDT" {
		t.Fatalf("first request did not use managed credentials: %#v", first)
	}
	if second.BinanceAPIKey != "local-key" || second.BinanceAPISecret != "local-secret" {
		t.Fatalf("second request did not fall back to local credentials: %#v", second)
	}
	if base.BinanceAPIKey != "local-key" || base.BinanceGiftCurrencies != "USDC" {
		t.Fatalf("base configuration was mutated: %#v", base)
	}
}

func TestFetchBotConfigAPIErrorsDoNotExposeSecretsOrBodies(t *testing.T) {
	const token = "do-not-log-this-token"
	const responseSecret = "do-not-log-this-response-secret"
	client := configTestClient(func(*http.Request) (int, string) { return http.StatusUnauthorized, responseSecret })

	_, err := fetchBotConfigAPIWithClient(context.Background(), client, "http://127.0.0.1:8081", token)
	if err == nil {
		t.Fatal("expected HTTP error")
	}
	if strings.Contains(err.Error(), token) || strings.Contains(err.Error(), responseSecret) {
		t.Fatalf("error exposes a secret: %q", err)
	}
}

func TestFetchBotConfigAPIRejectsInvalidResponses(t *testing.T) {
	for name, body := range map[string]string{
		"malformed":     `{`,
		"wrong_version": `{"version":2}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := configTestClient(func(*http.Request) (int, string) { return http.StatusOK, body })
			if _, err := fetchBotConfigAPIWithClient(context.Background(), client, "http://127.0.0.1:8081", "token"); err == nil {
				t.Fatal("expected response validation error")
			}
		})
	}
}

func TestFetchBotConfigAPIRejectsNonLoopbackURL(t *testing.T) {
	client := configTestClient(func(*http.Request) (int, string) {
		t.Fatal("transport must not be called for a non-loopback URL")
		return http.StatusOK, "{}"
	})
	if _, err := fetchBotConfigAPIWithClient(context.Background(), client, "https://platform.example", "token"); err == nil {
		t.Fatal("expected non-loopback URL rejection")
	}
}
