package bot

import (
	"bytes"
	"context"
	"net/http"
	"strings"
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

func TestSecretRedactingWriter(t *testing.T) {
	const token = "123456:secret-token"
	var output bytes.Buffer
	w := &secretRedactingWriter{
		out:         &output,
		secret:      token,
		replacement: "<BOT_TOKEN>",
	}
	input := "request failed: https://api.telegram.org/bot" + token + "/getUpdates\n"

	written, err := w.Write([]byte(input))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if written != len(input) {
		t.Fatalf("Write() bytes = %d, want %d", written, len(input))
	}
	if strings.Contains(output.String(), token) {
		t.Fatalf("output contains token: %q", output.String())
	}
	if !strings.Contains(output.String(), "<BOT_TOKEN>") {
		t.Fatalf("output = %q, want replacement", output.String())
	}
}

func TestRedactSecretWithEmptySecret(t *testing.T) {
	const input = "ordinary log message"
	if got := redactSecret(input, "", "<BOT_TOKEN>"); got != input {
		t.Fatalf("redactSecret() = %q, want %q", got, input)
	}
}
