package bot

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestNewTelegramHTTPClientUsesIPv4Transport(t *testing.T) {
	client := newTelegramHTTPClient()
	if client.Timeout != telegramPollTimeout+10*time.Second {
		t.Fatalf("client timeout = %s, want %s", client.Timeout, telegramPollTimeout+10*time.Second)
	}

	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport type = %T, want *http.Transport", client.Transport)
	}
	if transport.ResponseHeaderTimeout != telegramPollTimeout+5*time.Second {
		t.Fatalf("response header timeout = %s, want %s", transport.ResponseHeaderTimeout, telegramPollTimeout+5*time.Second)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, err := transport.DialContext(ctx, "tcp", "[::1]:443"); err == nil {
		t.Fatal("IPv6 dial unexpectedly succeeded")
	}
}

func TestRedactSecretWithEmptySecret(t *testing.T) {
	const input = "ordinary log message"
	if got := redactSecret(input, "", "<BOT_TOKEN>"); got != input {
		t.Fatalf("redactSecret() = %q, want %q", got, input)
	}
}
