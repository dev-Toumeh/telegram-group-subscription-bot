package payment

import (
	"context"
	"fmt"
	"time"

	tgbot "github.com/go-telegram/bot"
)

const inviteLinkTTL = 24 * time.Hour

type LinkService struct {
	channelID string
}

func NewLinkService(channelID string) *LinkService {
	return &LinkService{channelID: channelID}
}

func (s *LinkService) SubscriberLink(ctx context.Context, client *tgbot.Bot, userID int64) (string, error) {
	if s.channelID == "" {
		return "", fmt.Errorf("PRIVATE_CHANNEL_ID is required")
	}

	now := time.Now()
	invite, err := client.CreateChatInviteLink(ctx, &tgbot.CreateChatInviteLinkParams{
		ChatID:             s.channelID,
		Name:               fmt.Sprintf("recovery-%d-%d", userID, now.Unix()),
		ExpireDate:         int(now.Add(inviteLinkTTL).Unix()),
		CreatesJoinRequest: true,
	})
	if err != nil {
		return "", err
	}

	return invite.InviteLink, nil
}

func (s *LinkService) RevokeLink(ctx context.Context, client *tgbot.Bot, inviteLink string) error {
	if s.channelID == "" {
		return fmt.Errorf("PRIVATE_CHANNEL_ID is required")
	}
	_, err := client.RevokeChatInviteLink(ctx, &tgbot.RevokeChatInviteLinkParams{
		ChatID:     s.channelID,
		InviteLink: inviteLink,
	})
	return err
}
