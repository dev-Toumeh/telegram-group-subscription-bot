package payment

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"
)

type linkTestClient struct {
	params *tgbot.CreateChatInviteLinkParams
}

func (c linkTestClient) Do(r *http.Request) (*http.Response, error) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return nil, err
	}
	c.params.ChatID = r.FormValue("chat_id")
	c.params.Name = r.FormValue("name")
	c.params.ExpireDate, _ = strconv.Atoi(r.FormValue("expire_date"))
	c.params.MemberLimit, _ = strconv.Atoi(r.FormValue("member_limit"))
	c.params.CreatesJoinRequest, _ = strconv.ParseBool(r.FormValue("creates_join_request"))
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"ok":true,"result":{"invite_link":"https://t.me/+protected"}}`)),
	}, nil
}

func TestSubscriberLinkCreatesUserNamedJoinRequest(t *testing.T) {
	var params tgbot.CreateChatInviteLinkParams
	client, err := tgbot.New(
		"test-token",
		tgbot.WithSkipGetMe(),
		tgbot.WithServerURL("https://telegram.test"),
		tgbot.WithHTTPClient(time.Second, linkTestClient{params: &params}),
	)
	if err != nil {
		t.Fatal(err)
	}
	before := time.Now().Add(23 * time.Hour).Unix()
	link, err := NewLinkService("-100123").SubscriberLink(context.Background(), client, 8166635040)
	if err != nil {
		t.Fatal(err)
	}
	if link != "https://t.me/+protected" {
		t.Fatalf("link = %q", link)
	}
	if !params.CreatesJoinRequest {
		t.Fatal("recovery link must require a join request")
	}
	if params.MemberLimit != 0 {
		t.Fatalf("member limit = %d, want 0 for join-request link", params.MemberLimit)
	}
	if !strings.Contains(params.Name, "8166635040") {
		t.Fatalf("invite name %q does not contain user ID", params.Name)
	}
	if int64(params.ExpireDate) < before {
		t.Fatalf("expire date = %d, want about 24 hours from now", params.ExpireDate)
	}
}
