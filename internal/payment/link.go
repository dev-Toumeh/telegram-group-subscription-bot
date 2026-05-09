package payment

import (
	"context"
	"fmt"
	"time"

	tgbot "github.com/go-telegram/bot"
)

type LinkService struct {
	channelID string
}

func NewLinkService(channelID string) *LinkService {
	return &LinkService{channelID: channelID}
}

func (s *LinkService) Link(ctx context.Context, client *tgbot.Bot) (string, error) {
	if s.channelID == "" {
		return "", fmt.Errorf("PRIVATE_CHANNEL_ID is required")
	}

	invite, err := client.CreateChatInviteLink(ctx, &tgbot.CreateChatInviteLinkParams{
		ChatID:      s.channelID,
		Name:        fmt.Sprintf("subscription-%d", time.Now().Unix()),
		MemberLimit: 1,
	})
	if err != nil {
		return "", err
	}

	return invite.InviteLink, nil
}
