package bot

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/db"
	paymentflow "wiki-subscription/internal/payment"
	"wiki-subscription/internal/paymentvideo"
	applogging "wiki-subscription/internal/shared/logging"
	"wiki-subscription/internal/text"
)

func (a *App) handleMessage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.ChatJoinRequest != nil {
		a.handleChatJoinRequest(ctx, update.ChatJoinRequest)
		return
	}
	if a.logMembershipUpdate(ctx, update) {
		return
	}
	if update.PreCheckoutQuery != nil {
		a.handleStarsPreCheckout(ctx, b, update)
		return
	}
	if update.Message != nil && update.Message.SuccessfulPayment != nil {
		a.handleStarsSuccessfulPayment(ctx, update)
		return
	}
	if update.Message == nil || update.Message.From == nil {
		return
	}
	a.logMessageMembership(update.Message)
	a.logIncomingMessage(update)

	user := update.Message.From
	lang := a.langFor(ctx, user)
	_ = a.db.UpsertUser(ctx, db.User{
		TelegramID:   user.ID,
		Username:     user.Username,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		LanguageCode: lang,
	})

	command := strings.TrimSpace(update.Message.Text)
	switch command {
	case "/start", "/user":
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		if !a.isAdmin(user) {
			_ = a.db.RecordStart(ctx, user.ID)
		}
		a.sendPromo(ctx, update.Message.Chat.ID, user.ID, lang)
		return
	case "/admin":
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		_ = a.clearAdminPending(ctx, user.ID)
		if !a.isAdmin(user) {
			a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAdminOnly), nil)
			return
		}
		a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAdminMenu), adminKeyboard(lang))
		return
	case "/test":
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		a.sendPromo(ctx, update.Message.Chat.ID, user.ID, lang)
		return
	}

	if attempt, err := a.flow.Attempt(ctx, user.ID); err == nil {
		switch attempt.Status {
		case "awaiting_reference":
			lang := a.langFor(ctx, user)
			value := strings.TrimSpace(update.Message.Text)
			if _, err := paymentflow.ValidateGiftCode(value); err == nil {
				if a.sendKnownReferenceFailure(ctx, update.Message.Chat.ID, lang, attempt) {
					return
				}
				a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageGiftCodeBeforeVerify), codePromptKeyboard(lang))
				return
			}

			cfg := a.paymentConfig(ctx)
			plan, result, err := a.paymentFlow(cfg).HandleReference(ctx, user.ID, value)
			if err != nil {
				switch {
				case errors.Is(err, paymentflow.ErrVerifyLimitHit):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerifyLimitHit), backToMainMenuKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrInvalidLimitHit):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageInvalidLimitHit), backToMainMenuKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrInvalidGiftCodePattern):
					a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerificationCodeInvalid), codePromptKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrUnsupportedToken):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageUnsupportedToken, result.Token, giftCardCurrencyLabel(cfg.BinanceGiftCurrencies)), backToMainMenuKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrAmountTooLow):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAmountTooLow, result.Amount, result.Token, plan.AmountUSDC), backToMainMenuKeyboard(lang))
					return
				}
				a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageReferenceInvalid), codePromptKeyboard(lang))
				return
			}
			a.sendGiftCodeHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessagePromptSendCode, result.Token, result.Amount, result.Token), backToMainMenuKeyboard(lang))
			return
		case "awaiting_code_prompt":
			lang := a.langFor(ctx, user)
			value := strings.TrimSpace(update.Message.Text)
			if _, err := paymentflow.ValidateGiftCode(value); err != nil {
				a.sendGiftCodeHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageGiftCodeInvalid), backToMainMenuKeyboard(lang))
				return
			}
			if err := a.flow.EnableCodeEntry(ctx, user.ID); err != nil {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
				return
			}
			a.handleGiftCode(ctx, update.Message.Chat.ID, user.ID, lang, value)
			return
		case "awaiting_code":
			lang := a.langFor(ctx, user)
			value := strings.TrimSpace(update.Message.Text)
			if paymentflow.IsNumericVerificationCode(value) {
				cfg := a.paymentConfig(ctx)
				plan, result, err := a.paymentFlow(cfg).HandleVerificationCode(ctx, user.ID, value)
				if err != nil {
					switch {
					case errors.Is(err, paymentflow.ErrVerifyLimitHit):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerifyLimitHit), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrInvalidLimitHit):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageInvalidLimitHit), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrUnsupportedToken):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageUnsupportedToken, result.Token, giftCardCurrencyLabel(cfg.BinanceGiftCurrencies)), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrAmountTooLow):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAmountTooLow, result.Amount, result.Token, plan.AmountUSDC), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrInvalidGiftCodePattern):
						a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerificationCodeInvalid), codePromptKeyboard(lang))
					default:
						a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageReferenceInvalid), codePromptKeyboard(lang))
					}
					return
				}
				a.sendGiftCodeHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageSendRedeemCode, result.Token, result.Amount, result.Token), backToMainMenuKeyboard(lang))
				return
			}
			a.handleGiftCode(ctx, update.Message.Chat.ID, user.ID, lang, value)
			return
		}
	}

	if a.isAdmin(user) {
		if pending, _ := a.pendingTextKey(ctx, user.ID); pending != "" {
			value := strings.TrimSpace(update.Message.Text)
			if err := a.savePendingTextSetting(ctx, pending, value); err != nil {
				message := err.Error()
				if isLocalizedDescriptionKey(pending) {
					message = text.Message(lang, text.MessageDescriptionTranslationFailed)
				} else if isGiftStoreLinksKey(pending) {
					message = text.Message(lang, text.MessageInvalidGiftStoreLinks)
				}
				a.sendText(ctx, update.Message.Chat.ID, message, adminReturnKeyboard(lang))
				return
			}
			_ = a.setPendingTextKey(ctx, user.ID, "")
			if slug, ok := giftStoreLinkAddSlug(pending); ok {
				a.sendApprovalMarkup(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageSubscriptionOptionSaved), 4*time.Second)
				a.sendText(ctx, update.Message.Chat.ID, a.giftStoreLinksManagementText(lang, slug), giftStoreLinksKeyboard(lang, slug, a.giftStoreLinks(slug)))
				return
			}
			if slug, ok := planSubscriptionOptionSlug(pending); ok {
				approval := text.Message(lang, text.MessageSubscriptionOptionSaved)
				if isLocalizedDescriptionKey(pending) {
					approval = text.Message(lang, text.MessageDescriptionTranslated)
				}
				a.sendApprovalMarkup(ctx, update.Message.Chat.ID, approval, 4*time.Second)
				a.sendText(ctx, update.Message.Chat.ID, a.planSubscriptionOptionsText(lang, slug), planSubscriptionOptionsKeyboard(lang, slug))
				return
			}
			if pending == "landing_page_description" {
				a.sendApprovalMarkup(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageDescriptionTranslated), 4*time.Second)
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageLandingPageTitle), landingPageKeyboard(lang))
				return
			}
			a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageSubscriptionOptionSaved), adminReturnKeyboard(lang))
			return
		}

		if pending, _ := a.pendingImageKey(ctx, user.ID); pending != "" {
			if len(update.Message.Photo) == 0 {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageExpectedImage), cancelAdminFlowKeyboard(lang))
				return
			}
			fileID := update.Message.Photo[len(update.Message.Photo)-1].FileID
			if err := a.setImageSetting(ctx, pending, fileID); err != nil {
				a.sendText(ctx, update.Message.Chat.ID, fmt.Sprintf("error: %v", err), cancelAdminFlowKeyboard(lang))
				return
			}
			_ = a.setPendingImageKey(ctx, user.ID, "")
			if pending == "verification_code_image" {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageImageSavedVerification), guidedImagesKeyboard(lang))
			} else {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageImageSavedGiftCode), guidedImagesKeyboard(lang))
			}
			return
		}

		if pending, _ := a.pendingVideoKey(ctx, user.ID); pending != "" {
			if update.Message.Video == nil {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageExpectedVideo), cancelAdminFlowKeyboard(lang))
				return
			}
			if err := a.setMediaSetting(ctx, pending, update.Message.Video.FileID); err != nil {
				a.sendText(ctx, update.Message.Chat.ID, fmt.Sprintf("error: %v", err), cancelAdminFlowKeyboard(lang))
				return
			}
			_ = a.setPendingVideoKey(ctx, user.ID, "")
			if pending == "promotional_video" {
				a.sendApprovalMarkup(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVideoSavedPromo), 4*time.Second)
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageLandingPageTitle), landingPageKeyboard(lang))
			}
			return
		}
	}

}

func (a *App) handleChatJoinRequest(ctx context.Context, request *models.ChatJoinRequest) {
	inviteLink := ""
	if request.InviteLink != nil {
		inviteLink = strings.TrimSpace(request.InviteLink.InviteLink)
	}
	if inviteLink == "" {
		applogging.Eventf("[MEMBERSHIP] join_request ignored user=%d username=%s chat=%d reason=no_invite_link", request.From.ID, request.From.Username, request.Chat.ID)
		return
	}
	recovery, ok, err := a.db.RecoveryInvite(ctx, inviteLink)
	if err != nil {
		applogging.Eventf("[MEMBERSHIP] join_request recovery_lookup_error user=%d username=%s chat=%d invite=%q error=%v", request.From.ID, request.From.Username, request.Chat.ID, inviteLink, err)
		return
	}
	if !ok {
		_, declineErr := a.bot.DeclineChatJoinRequest(ctx, &tgbot.DeclineChatJoinRequestParams{
			ChatID: request.Chat.ID,
			UserID: request.From.ID,
		})
		applogging.Eventf("[MEMBERSHIP] join_request declined user=%d username=%s chat=%d invite=%q reason=not_recovery error=%v", request.From.ID, request.From.Username, request.Chat.ID, inviteLink, declineErr)
		return
	}
	if recovery.UsedAt != "" || request.From.ID != recovery.UserID {
		_, declineErr := a.bot.DeclineChatJoinRequest(ctx, &tgbot.DeclineChatJoinRequestParams{
			ChatID: request.Chat.ID,
			UserID: request.From.ID,
		})
		applogging.Eventf("[MEMBERSHIP] recovery_decline user=%d username=%s target=%d plan=%s chat=%d invite=%q used=%v error=%v", request.From.ID, request.From.Username, recovery.UserID, recovery.PlanSlug, request.Chat.ID, inviteLink, recovery.UsedAt != "", declineErr)
		return
	}
	if _, ok, err := a.db.ActiveSubscription(ctx, request.From.ID, time.Now().UTC()); !a.isAdmin(&request.From) && (err != nil || !ok) {
		_, declineErr := a.bot.DeclineChatJoinRequest(ctx, &tgbot.DeclineChatJoinRequestParams{
			ChatID: request.Chat.ID,
			UserID: request.From.ID,
		})
		applogging.Eventf("[MEMBERSHIP] recovery_decline user=%d username=%s plan=%s chat=%d invite=%q reason=inactive active_error=%v decline_error=%v", request.From.ID, request.From.Username, recovery.PlanSlug, request.Chat.ID, inviteLink, err, declineErr)
		return
	}
	_, approveErr := a.bot.ApproveChatJoinRequest(ctx, &tgbot.ApproveChatJoinRequestParams{
		ChatID: request.Chat.ID,
		UserID: request.From.ID,
	})
	if approveErr != nil {
		applogging.Eventf("[MEMBERSHIP] recovery_approve_error user=%d username=%s plan=%s chat=%d invite=%q error=%v", request.From.ID, request.From.Username, recovery.PlanSlug, request.Chat.ID, inviteLink, approveErr)
		return
	}
	if err := a.db.MarkRecoveryInviteUsed(ctx, inviteLink); err != nil {
		applogging.Eventf("[MEMBERSHIP] recovery_mark_used_error user=%d invite=%q error=%v", request.From.ID, inviteLink, err)
	}
	_, revokeErr := a.bot.RevokeChatInviteLink(ctx, &tgbot.RevokeChatInviteLinkParams{
		ChatID:     request.Chat.ID,
		InviteLink: inviteLink,
	})
	applogging.Eventf("[MEMBERSHIP] recovery_approved user=%d username=%s plan=%s chat=%d invite=%q revoke_error=%v", request.From.ID, request.From.Username, recovery.PlanSlug, request.Chat.ID, inviteLink, revokeErr)
}

func (a *App) isPrivateChannelMember(ctx context.Context, userID int64) (bool, error) {
	if strings.TrimSpace(a.cfg.PrivateChannelID) == "" {
		return false, nil
	}
	member, err := a.bot.GetChatMember(ctx, &tgbot.GetChatMemberParams{
		ChatID: a.cfg.PrivateChannelID,
		UserID: userID,
	})
	if err != nil {
		return false, err
	}
	if member == nil {
		return false, nil
	}
	switch member.Type {
	case models.ChatMemberTypeOwner, models.ChatMemberTypeAdministrator, models.ChatMemberTypeMember:
		return true, nil
	case models.ChatMemberTypeRestricted:
		return member.Restricted != nil && member.Restricted.IsMember, nil
	default:
		return false, nil
	}
}

func (a *App) hasActiveSubscription(ctx context.Context, userID int64) bool {
	_, ok, err := a.db.ActiveSubscription(ctx, userID, time.Now().UTC())
	if err != nil {
		applogging.Eventf("[SUBSCRIPTION] menu_active_lookup_error user=%d error=%v", userID, err)
		return false
	}
	return ok
}

func (a *App) showSubscriptionPanel(ctx context.Context, chatID int64, messageID int, userID int64, lang string) {
	subscription, ok, err := a.db.ActiveSubscription(ctx, userID, time.Now().UTC())
	if err != nil {
		applogging.Eventf("[SUBSCRIPTION] active_lookup_error user=%d error=%v", userID, err)
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageSubscriptionStatusError), backToMainMenuKeyboard(lang))
		return
	}
	if !ok {
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageNoActiveSubscription), backToMainMenuKeyboard(lang))
		return
	}
	expiresAt := paymentflow.ParseRFC3339Time(subscription.ExpiresAt)
	inside, err := a.isPrivateChannelMember(ctx, userID)
	if err != nil {
		applogging.Eventf("[SUBSCRIPTION] status_membership_check_error user=%d plan=%s expires=%s error=%v", userID, subscription.PlanSlug, subscription.ExpiresAt, err)
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageSubscriptionStatusError), backToMainMenuKeyboard(lang))
		return
	}
	status := membershipStatusLabel(lang, inside)
	markup := manageSubscriptionKeyboard(lang)
	if inside {
		link, linkErr := a.replaceSubscriberInvite(ctx, userID, subscription.PlanSlug, expiresAt)
		if linkErr != nil {
			applogging.Eventf("[SUBSCRIPTION] status_open_link_error user=%d plan=%s expires=%s error=%v", userID, subscription.PlanSlug, subscription.ExpiresAt, linkErr)
			markup = backToMainMenuKeyboard(lang)
		} else {
			markup = openPrivateChannelKeyboard(lang, link)
		}
	}
	a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageManageSubscription, expiresAt.Format("2006-01-02"), status), markup)
	applogging.Eventf("[SUBSCRIPTION] status user=%d plan=%s expires=%s inside=%v", userID, subscription.PlanSlug, subscription.ExpiresAt, inside)
}

func (a *App) requestSubscriptionJoinLink(ctx context.Context, chatID int64, messageID int, userID int64, lang string) {
	subscription, ok, err := a.db.ActiveSubscription(ctx, userID, time.Now().UTC())
	if err != nil {
		applogging.Eventf("[SUBSCRIPTION] recovery_lookup_error user=%d error=%v", userID, err)
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageSubscriptionStatusError), backToMainMenuKeyboard(lang))
		return
	}
	if !ok {
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageNoActiveSubscription), backToMainMenuKeyboard(lang))
		return
	}
	expiresAt := paymentflow.ParseRFC3339Time(subscription.ExpiresAt)
	inside, err := a.isPrivateChannelMember(ctx, userID)
	if err != nil {
		applogging.Eventf("[SUBSCRIPTION] recovery_membership_check_error user=%d plan=%s expires=%s error=%v", userID, subscription.PlanSlug, subscription.ExpiresAt, err)
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageSubscriptionStatusError), backToMainMenuKeyboard(lang))
		return
	}
	if inside {
		link, err := a.replaceSubscriberInvite(ctx, userID, subscription.PlanSlug, expiresAt)
		if err != nil {
			applogging.Eventf("[SUBSCRIPTION] open_channel_link_error user=%d plan=%s expires=%s error=%v", userID, subscription.PlanSlug, subscription.ExpiresAt, err)
			a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageInviteLinkFailed, expiresAt.Format("2006-01-02")), backToMainMenuKeyboard(lang))
			return
		}
		applogging.Eventf("[SUBSCRIPTION] open_channel_link user=%d plan=%s expires=%s", userID, subscription.PlanSlug, subscription.ExpiresAt)
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageSubscriptionAlreadyInside), openPrivateChannelKeyboard(lang, link))
		return
	}
	if _, err := a.bot.UnbanChatMember(ctx, &tgbot.UnbanChatMemberParams{
		ChatID:       a.cfg.PrivateChannelID,
		UserID:       userID,
		OnlyIfBanned: true,
	}); err != nil {
		applogging.Eventf("[SUBSCRIPTION] active_recovery_unban_error user=%d plan=%s expires=%s error=%v", userID, subscription.PlanSlug, subscription.ExpiresAt, err)
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageInviteLinkFailed, expiresAt.Format("2006-01-02")), backToMainMenuKeyboard(lang))
		return
	}
	link, err := a.replaceSubscriberInvite(ctx, userID, subscription.PlanSlug, expiresAt)
	if err != nil {
		applogging.Eventf("[SUBSCRIPTION] active_invite_error user=%d plan=%s expires=%s error=%v", userID, subscription.PlanSlug, subscription.ExpiresAt, err)
		a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageInviteLinkFailed, expiresAt.Format("2006-01-02")), backToMainMenuKeyboard(lang))
		return
	}
	applogging.Eventf("[SUBSCRIPTION] active_invite user=%d plan=%s expires=%s", userID, subscription.PlanSlug, subscription.ExpiresAt)
	a.replaceSubscriberSurface(ctx, chatID, messageID, text.Message(lang, text.MessageActiveSubscriptionLink, link, expiresAt.Format("2006-01-02")), backToMainMenuKeyboard(lang))
}

func (a *App) replaceSubscriberInvite(ctx context.Context, userID int64, planSlug string, expiresAt time.Time) (string, error) {
	if err := a.revokeUnusedSubscriberInvites(ctx, userID); err != nil {
		return "", err
	}
	link, err := a.payment.SubscriberLink(ctx, a.bot, userID)
	if err != nil {
		return "", err
	}
	if err := a.db.SaveRecoveryInvite(ctx, link, userID, planSlug, expiresAt); err != nil {
		revokeErr := a.payment.RevokeLink(ctx, a.bot, link)
		return "", fmt.Errorf("save subscriber invite: %w (revoke error: %v)", err, revokeErr)
	}
	return link, nil
}

func (a *App) revokeUnusedSubscriberInvites(ctx context.Context, userID int64) error {
	links, err := a.db.UnusedRecoveryInvites(ctx, userID)
	if err != nil {
		return err
	}
	for _, link := range links {
		if err := a.payment.RevokeLink(ctx, a.bot, link); err != nil {
			return err
		}
		if err := a.db.MarkRecoveryInviteUsed(ctx, link); err != nil {
			return err
		}
		applogging.Eventf("[SUBSCRIPTION] invite_revoked user=%d invite=%q", userID, link)
	}
	return nil
}

func (a *App) logMembershipUpdate(ctx context.Context, update *models.Update) bool {
	if update.ChatMember != nil {
		a.logChatMemberUpdated("chat_member", update.ChatMember)
		a.handleManualInviteMembership(ctx, update.ChatMember)
		return true
	}
	if update.MyChatMember != nil {
		a.logChatMemberUpdated("my_chat_member", update.MyChatMember)
		return true
	}
	return false
}

func (a *App) handleManualInviteMembership(ctx context.Context, event *models.ChatMemberUpdated) {
	if event.InviteLink == nil || strings.TrimSpace(event.InviteLink.InviteLink) == "" || !isJoinedMember(event.OldChatMember, event.NewChatMember) {
		return
	}
	expectedChatID, err := strconv.ParseInt(strings.TrimSpace(a.cfg.PrivateChannelID), 10, 64)
	if err != nil || event.Chat.ID != expectedChatID {
		return
	}
	user := chatMemberUser(event.NewChatMember)
	if user == nil {
		return
	}
	inviteLink := strings.TrimSpace(event.InviteLink.InviteLink)
	invite, ok, err := a.db.ManualInvite(ctx, inviteLink)
	if err != nil {
		applogging.Eventf("[MANUAL_INVITE] lookup_error user=%d invite=%q error=%v", user.ID, inviteLink, err)
		return
	}
	if !ok || invite.UsedBy != 0 || invite.UsedAt != "" {
		return
	}
	plan, ok := a.plans.Get(invite.PlanSlug)
	if !ok {
		applogging.Eventf("[MANUAL_INVITE] unknown_plan user=%d invite=%q plan=%s", user.ID, inviteLink, invite.PlanSlug)
		return
	}
	expiresAt, err := a.db.ExtendSubscription(ctx, user.ID, invite.PlanSlug, plan.Months, time.Now())
	if err != nil {
		applogging.Eventf("[MANUAL_INVITE] subscription_error user=%d invite=%q plan=%s error=%v", user.ID, inviteLink, invite.PlanSlug, err)
		return
	}
	if err := a.db.MarkManualInviteUsed(ctx, inviteLink, user.ID); err != nil {
		applogging.Eventf("[MANUAL_INVITE] mark_used_error user=%d invite=%q plan=%s error=%v", user.ID, inviteLink, invite.PlanSlug, err)
		return
	}
	applogging.Eventf("[MANUAL_INVITE] subscription_created user=%d username=%s plan=%s invite=%q expires=%s", user.ID, user.Username, invite.PlanSlug, inviteLink, expiresAt.Format(time.RFC3339))
}

func isJoinedMember(oldMember, newMember models.ChatMember) bool {
	return !chatMemberInside(oldMember) && chatMemberInside(newMember)
}

func chatMemberInside(member models.ChatMember) bool {
	switch member.Type {
	case models.ChatMemberTypeOwner, models.ChatMemberTypeAdministrator, models.ChatMemberTypeMember:
		return true
	case models.ChatMemberTypeRestricted:
		return member.Restricted != nil && member.Restricted.IsMember
	default:
		return false
	}
}

func (a *App) logChatMemberUpdated(kind string, event *models.ChatMemberUpdated) {
	user := chatMemberUser(event.NewChatMember)
	if user == nil {
		user = chatMemberUser(event.OldChatMember)
	}
	userID := int64(0)
	username := ""
	if user != nil {
		userID = user.ID
		username = user.Username
	}
	inviteName := ""
	inviteLink := ""
	if event.InviteLink != nil {
		inviteName = event.InviteLink.Name
		inviteLink = event.InviteLink.InviteLink
	}
	applogging.Eventf(
		"[MEMBERSHIP] kind=%s chat=%d chat_type=%s chat_title=%q actor=%d actor_username=%s user=%d username=%s old=%s new=%s invite_name=%q invite_link=%q via_join_request=%v",
		kind,
		event.Chat.ID,
		event.Chat.Type,
		event.Chat.Title,
		event.From.ID,
		event.From.Username,
		userID,
		username,
		event.OldChatMember.Type,
		event.NewChatMember.Type,
		inviteName,
		inviteLink,
		event.ViaJoinRequest,
	)
}

func (a *App) logMessageMembership(message *models.Message) {
	for _, user := range message.NewChatMembers {
		applogging.Eventf("[MEMBERSHIP] kind=message_join chat=%d chat_type=%s chat_title=%q actor=%d actor_username=%s user=%d username=%s", message.Chat.ID, message.Chat.Type, message.Chat.Title, message.From.ID, message.From.Username, user.ID, user.Username)
	}
	if message.LeftChatMember != nil {
		user := message.LeftChatMember
		applogging.Eventf("[MEMBERSHIP] kind=message_left chat=%d chat_type=%s chat_title=%q actor=%d actor_username=%s user=%d username=%s", message.Chat.ID, message.Chat.Type, message.Chat.Title, message.From.ID, message.From.Username, user.ID, user.Username)
	}
}

func chatMemberUser(member models.ChatMember) *models.User {
	switch member.Type {
	case models.ChatMemberTypeOwner:
		if member.Owner == nil {
			return nil
		}
		return member.Owner.User
	case models.ChatMemberTypeAdministrator:
		if member.Administrator == nil {
			return nil
		}
		return &member.Administrator.User
	case models.ChatMemberTypeMember:
		if member.Member == nil {
			return nil
		}
		return member.Member.User
	case models.ChatMemberTypeRestricted:
		if member.Restricted == nil {
			return nil
		}
		return member.Restricted.User
	case models.ChatMemberTypeLeft:
		if member.Left == nil {
			return nil
		}
		return member.Left.User
	case models.ChatMemberTypeBanned:
		if member.Banned == nil {
			return nil
		}
		return member.Banned.User
	default:
		return nil
	}
}

func (a *App) handleGiftCode(ctx context.Context, chatID int64, userID int64, lang, value string) {
	cfg := a.paymentConfig(ctx)
	outcome, err := a.paymentFlow(cfg).HandleCode(ctx, userID, value, a.bot)
	if err != nil {
		if errors.Is(err, paymentflow.ErrRedeemLimitHit) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemLimitHit), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrInvalidLimitHit) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInvalidLimitHit), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrInvalidGiftCodePattern) {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageGiftCodeInvalid), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrUnsupportedToken) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageUnsupportedToken, outcome.Token, giftCardCurrencyLabel(cfg.BinanceGiftCurrencies)), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrAmountTooLow) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageAmountTooLow, outcome.Amount, outcome.Token, outcome.RequiredAmount), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrInviteLink) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
			return
		}
		a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageRedeemFailed), backToMainMenuKeyboard(lang))
		return
	}
	a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
}

func (a *App) handleMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "menu")

	user := &update.CallbackQuery.From
	lang := a.langFor(ctx, user)
	data := update.CallbackQuery.Data
	switch {
	case data == "menu:main":
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		a.replaceWithPromo(ctx, update.CallbackQuery.Message.Message.Chat.ID, update.CallbackQuery.Message.Message.ID, user.ID, lang)
	case data == "menu:subscription":
		a.showSubscriptionPanel(ctx, update.CallbackQuery.Message.Message.Chat.ID, update.CallbackQuery.Message.Message.ID, user.ID, lang)
	case data == "menu:subscription:join" || data == "menu:subscription:open":
		a.requestSubscriptionJoinLink(ctx, update.CallbackQuery.Message.Message.Chat.ID, update.CallbackQuery.Message.Message.ID, user.ID, lang)
	case data == "menu:settings":
		a.replaceSubscriberSurface(ctx, update.CallbackQuery.Message.Message.Chat.ID, update.CallbackQuery.Message.Message.ID, text.Message(lang, text.MessageSettingsTitle), userSettingsKeyboard(lang))
	case data == "menu:settings:language":
		a.replaceSubscriberSurface(ctx, update.CallbackQuery.Message.Message.Chat.ID, update.CallbackQuery.Message.Message.ID, text.Message(lang, text.MessageLanguagesTitle), userLanguageKeyboard(lang))
	case strings.HasPrefix(data, "menu:settings:language:"):
		selected := strings.TrimPrefix(data, "menu:settings:language:")
		if text.IsSupported(selected) {
			if err := a.db.SetUserLanguage(ctx, user.ID, selected); err != nil {
				applogging.Eventf("[LANGUAGE] save_error user=%d language=%s error=%v", user.ID, selected, err)
			} else {
				lang = selected
				a.replaceSubscriberSurface(ctx, update.CallbackQuery.Message.Message.Chat.ID, update.CallbackQuery.Message.Message.ID, text.Message(lang, text.MessageLanguageUpdated), userSettingsKeyboard(lang))
			}
		}
	}

	_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "", err)
}

func (a *App) sendPromo(ctx context.Context, chatID int64, userID int64, lang string) {
	description := text.WithMenuDivider(a.landingPageDescription(ctx, lang))
	markup := planKeyboard(lang, a.hasActiveSubscription(ctx, userID))
	if a.cfg.PromoVideoFileID != "" {
		_, err := a.bot.SendVideo(ctx, &tgbot.SendVideoParams{
			ChatID:      chatID,
			Video:       &models.InputFileString{Data: a.cfg.PromoVideoFileID},
			Caption:     description,
			ReplyMarkup: markup,
		})
		a.logTelegram("SendVideo(promo)", chatID, 0, description, markup, err)
		return
	}

	a.sendText(ctx, chatID, text.Message(lang, text.MessagePromoVideoMissing)+"\n\n"+description, markup)
}

func (a *App) replaceWithPromo(ctx context.Context, chatID int64, messageID int, userID int64, lang string) {
	description := text.WithMenuDivider(a.landingPageDescription(ctx, lang))
	markup := planKeyboard(lang, a.hasActiveSubscription(ctx, userID))
	if a.cfg.PromoVideoFileID != "" {
		_, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{
			ChatID:    chatID,
			MessageID: messageID,
			Media: &models.InputMediaVideo{
				Media:   a.cfg.PromoVideoFileID,
				Caption: description,
			},
			ReplyMarkup: markup,
		})
		a.logTelegram("EditMessageMedia(promo)", chatID, messageID, description, markup, err)
		return
	}

	value := text.Message(lang, text.MessagePromoVideoMissing) + "\n\n" + description
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(promo)", chatID, messageID, value, markup, err)
}

func (a *App) replaceSubscriberSurface(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	if strings.TrimSpace(a.cfg.PromoVideoFileID) != "" {
		_, err := a.bot.EditMessageCaption(ctx, &tgbot.EditMessageCaptionParams{
			ChatID:      chatID,
			MessageID:   messageID,
			Caption:     value,
			ReplyMarkup: markup,
		})
		a.logTelegram("EditMessageCaption(subscription)", chatID, messageID, value, markup, err)
		if err == nil {
			return
		}
		if !strings.Contains(strings.ToLower(err.Error()), "no caption") {
			return
		}
	}
	a.replaceText(ctx, chatID, messageID, value, markup)
}

func membershipStatusLabel(lang string, inside bool) string {
	if lang == string(text.EN) {
		if inside {
			return "Inside the channel"
		}
		return "Outside the channel"
	}
	if inside {
		return "داخل القناة"
	}
	return "خارج القناة"
}

func (a *App) replaceWithPurchase(ctx context.Context, chatID int64, messageID int, lang, planSlug, caption string) {
	markup := paymentKeyboard(lang)
	if a.replaceWithPaymentVideo(ctx, chatID, messageID, paymentvideo.GiftCard, lang, caption, markup, "") {
		return
	}
	a.replacePaymentTextFallback(ctx, chatID, messageID, caption, markup, "")
}

func (a *App) replacePaymentMethod(ctx context.Context, chatID int64, messageID int, lang, planSlug, caption string, admin bool) {
	cfg := a.paymentConfig(ctx)
	markup := paymentMethodKeyboardOptions(lang, planSlug, admin, a.giftCardCredentialsConfigured(cfg), a.usdtPaymentEnabled(planSlug, cfg))
	videoFileID := strings.TrimSpace(a.cfg.PromoVideoFileID)
	if videoFileID != "" {
		_, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{
			ChatID:    chatID,
			MessageID: messageID,
			Media: &models.InputMediaVideo{
				Media:   videoFileID,
				Caption: caption,
			},
			ReplyMarkup: markup,
		})
		a.logTelegram("EditMessageMedia(payment_method)", chatID, messageID, caption, markup, err)
		return
	}

	value := text.Message(lang, text.MessagePromoVideoMissing) + "\n\n" + caption
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(payment_method)", chatID, messageID, value, markup, err)
}

func (a *App) replaceText(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText", chatID, messageID, value, markup, err)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "no text") {
		a.sendText(ctx, chatID, value, markup)
	}
}

func (a *App) replaceSourceText(ctx context.Context, chatID int64, source *models.Message, value string, markup models.ReplyMarkup) {
	if source == nil || strings.TrimSpace(source.Text) == "" {
		a.sendText(ctx, chatID, value, markup)
		return
	}
	a.replaceText(ctx, chatID, source.ID, value, markup)
}

func (a *App) replaceSourceHTMLText(ctx context.Context, chatID int64, source *models.Message, value string, markup models.ReplyMarkup) {
	if source == nil || strings.TrimSpace(source.Text) == "" {
		a.sendHTMLText(ctx, chatID, value, markup)
		return
	}
	a.replaceHTMLText(ctx, chatID, source.ID, value, markup)
}

func (a *App) replaceHTMLText(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(html)", chatID, messageID, value, markup, err)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "no text") {
		_, sendErr := a.bot.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:      chatID,
			Text:        value,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: markup,
		})
		a.logTelegram("SendMessage(html)", chatID, 0, value, markup, sendErr)
	}
}

func (a *App) sendHTMLText(ctx context.Context, chatID int64, value string, markup models.ReplyMarkup) {
	_, err := a.bot.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      chatID,
		Text:        value,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: markup,
	})
	a.logTelegram("SendMessage(html)", chatID, 0, value, markup, err)
}

func (a *App) sendText(ctx context.Context, chatID int64, value string, markup models.ReplyMarkup) {
	_, err := a.bot.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      chatID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("SendMessage", chatID, 0, value, markup, err)
}

func (a *App) sendApprovalMarkup(ctx context.Context, chatID int64, value string, disappearAfter time.Duration) {
	message := "✅ " + value
	sent, err := a.bot.SendMessage(ctx, &tgbot.SendMessageParams{ChatID: chatID, Text: message})
	a.logTelegram("SendMessage(approval)", chatID, 0, message, nil, err)
	if err != nil || disappearAfter == 0 {
		return
	}
	go func(messageID int) {
		timer := time.NewTimer(disappearAfter)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			_, deleteErr := a.bot.DeleteMessage(context.Background(), &tgbot.DeleteMessageParams{ChatID: chatID, MessageID: messageID})
			a.logTelegram("DeleteMessage(approval)", chatID, messageID, "", nil, deleteErr)
		}
	}(sent.ID)
}

func (a *App) replaceAdminText(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(admin)", chatID, messageID, value, markup, err)
}

func (a *App) replaceAdminHTMLText(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(admin_html)", chatID, messageID, value, markup, err)
}

func (a *App) sendVerificationHelp(ctx context.Context, chatID int64, value string, markup models.ReplyMarkup) {
	a.sendImageText(ctx, chatID, a.cfg.VerificationImageID, value, markup)
}

func (a *App) sendGiftCodeHelp(ctx context.Context, chatID int64, value string, markup models.ReplyMarkup) {
	a.sendImageText(ctx, chatID, a.cfg.GiftCodeImageID, value, markup)
}

func (a *App) sendImageText(ctx context.Context, chatID int64, imageFileID, value string, markup models.ReplyMarkup) {
	if strings.TrimSpace(imageFileID) == "" {
		a.sendText(ctx, chatID, value, markup)
		return
	}

	_, err := a.bot.SendPhoto(ctx, &tgbot.SendPhotoParams{
		ChatID:      chatID,
		Photo:       &models.InputFileString{Data: imageFileID},
		Caption:     value,
		ReplyMarkup: markup,
	})
	a.logTelegram("SendPhoto", chatID, 0, value, markup, err)
}

func (a *App) replaceWithVerificationHelp(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	imageFileID := strings.TrimSpace(a.cfg.VerificationImageID)
	if imageFileID != "" {
		_, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{
			ChatID:    chatID,
			MessageID: messageID,
			Media: &models.InputMediaPhoto{
				Media:   imageFileID,
				Caption: value,
			},
			ReplyMarkup: markup,
		})
		a.logTelegram("EditMessageMedia(verification)", chatID, messageID, value, markup, err)
		return
	}

	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(verification)", chatID, messageID, value, markup, err)
}

func (a *App) handlePlan(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "plan")

	user := &update.CallbackQuery.From
	lang := a.langFor(ctx, user)
	chatID := update.CallbackQuery.Message.Message.Chat.ID
	messageID := update.CallbackQuery.Message.Message.ID
	_ = a.setPendingTextKey(ctx, user.ID, "")
	_ = a.setPendingVideoKey(ctx, user.ID, "")
	slug := strings.TrimPrefix(update.CallbackQuery.Data, "plan:")
	plan, ok := a.plans.Get(slug)
	if !ok {
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
	} else {
		a.replacePaymentMethod(ctx, chatID, messageID, lang, slug, text.Message(lang, text.MessageChoosePaymentMethod, planLabel(lang, slug), emptyDash(plan.AmountUSDC), emptyDash(plan.AmountUSDT), emptyDash(plan.AmountStars)), a.isAdmin(user))
	}
	_, answerErr := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "", answerErr)
}

func (a *App) handlePaymentCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "payment")

	user := &update.CallbackQuery.From
	lang := a.langFor(ctx, user)
	chatID := update.CallbackQuery.Message.Message.Chat.ID

	switch {
	case strings.HasPrefix(update.CallbackQuery.Data, "payment:gift_card:"):
		slug := strings.TrimPrefix(update.CallbackQuery.Data, "payment:gift_card:")
		cfg := a.paymentConfig(ctx)
		if !a.giftCardCredentialsConfigured(cfg) {
			a.replaceText(ctx, chatID, update.CallbackQuery.Message.Message.ID, text.Message(lang, text.MessageGiftCardPaymentMissingConfig), paymentMethodKeyboardOptions(lang, slug, a.isAdmin(user), false, a.usdtPaymentEnabled(slug, cfg)))
			break
		}
		plan, err := a.paymentFlow(cfg).Start(ctx, user.ID, slug)
		if err != nil {
			if strings.Contains(err.Error(), "plan amount missing") {
				a.sendText(ctx, chatID, text.Message(lang, text.MessagePlanAmountMissing), nil)
			} else {
				a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
			}
		} else {
			a.replaceWithPurchase(ctx, chatID, update.CallbackQuery.Message.Message.ID, lang, slug, a.giftCardPurchaseText(lang, slug, plan.AmountUSDC, cfg.BinanceGiftCurrencies))
		}
	case strings.HasPrefix(update.CallbackQuery.Data, "payment:ton:"):
		slug := strings.TrimPrefix(update.CallbackQuery.Data, "payment:ton:")
		if !a.isAdmin(user) {
			cfg := a.paymentConfig(ctx)
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentMethodComingSoon), paymentMethodKeyboardOptions(lang, slug, false, a.giftCardCredentialsConfigured(cfg), a.usdtPaymentEnabled(slug, cfg)))
			break
		}
		a.startTONPayment(ctx, chatID, update.CallbackQuery.Message.Message, user.ID, lang, slug)
	case strings.HasPrefix(update.CallbackQuery.Data, "payment:usdt:"):
		slug := strings.TrimPrefix(update.CallbackQuery.Data, "payment:usdt:")
		a.startUSDTPayment(ctx, chatID, update.CallbackQuery.Message.Message, user.ID, lang, slug)
	case strings.HasPrefix(update.CallbackQuery.Data, "payment:stars:"):
		slug := strings.TrimPrefix(update.CallbackQuery.Data, "payment:stars:")
		a.startStarsPayment(ctx, chatID, user.ID, lang, slug, a.isAdmin(user))
	case update.CallbackQuery.Data == "payment:ton_check":
		if !a.isAdmin(user) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentMethodComingSoon), backToMainMenuKeyboard(lang))
			break
		}
		a.checkTONPayment(ctx, chatID, user.ID, lang)
	case update.CallbackQuery.Data == "payment:usdt_check":
		a.checkUSDTPayment(ctx, chatID, user.ID, lang)
	case update.CallbackQuery.Data == "payment:send_code", update.CallbackQuery.Data == "payment:start_code":
		attempt, err := a.flow.Attempt(ctx, user.ID)
		if err != nil {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
		} else if attempt.Status == "awaiting_reference" {
			if a.sendKnownReferenceFailure(ctx, chatID, lang, attempt) {
				break
			}
			a.sendVerificationHelp(ctx, chatID, text.Message(lang, text.MessageSendReferenceFirst), codePromptKeyboard(lang))
		} else if attempt.Status == "awaiting_code" {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
		} else if err := a.flow.EnableCodeEntry(ctx, user.ID); err != nil {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
		} else {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
		}
	case update.CallbackQuery.Data == "payment:skip_verification":
		attempt, err := a.flow.Attempt(ctx, user.ID)
		if err != nil {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
		} else if attempt.Status == "awaiting_reference" {
			if a.sendKnownReferenceFailure(ctx, chatID, lang, attempt) {
				break
			}
			if err := a.flow.EnableCodeEntryFromReference(ctx, user.ID); err != nil {
				a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
			} else {
				a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
			}
		} else if attempt.Status == "awaiting_code" {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
		}
	}

	_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "", err)
}

func (a *App) startStarsPayment(ctx context.Context, chatID int64, userID int64, lang, slug string, admin bool) {
	plan, ok := a.plans.Get(slug)
	if !ok || strings.TrimSpace(plan.AmountStars) == "" {
		cfg := a.paymentConfig(ctx)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageStarsPaymentMissingConfig), paymentMethodKeyboardOptions(lang, slug, admin, a.giftCardCredentialsConfigured(cfg), a.usdtPaymentEnabled(slug, cfg)))
		return
	}
	starsAmount, err := strconv.Atoi(strings.TrimSpace(plan.AmountStars))
	if err != nil || starsAmount <= 0 {
		cfg := a.paymentConfig(ctx)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageStarsPaymentMissingConfig), paymentMethodKeyboardOptions(lang, slug, admin, a.giftCardCredentialsConfigured(cfg), a.usdtPaymentEnabled(slug, cfg)))
		return
	}
	payload := fmt.Sprintf("stars:%d:%s:%d", userID, slug, time.Now().UTC().UnixNano())
	if err := a.db.SaveStarsOrder(ctx, db.StarsOrder{
		UserID:      userID,
		PlanSlug:    slug,
		AmountStars: starsAmount,
		Payload:     payload,
		Status:      "pending",
	}); err != nil {
		applogging.Eventf("[PAYMENT] stars order_error user=%d plan=%s amount=%d error=%v", userID, slug, starsAmount, err)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	_ = a.db.ClearPaymentAttempt(ctx, userID)
	applogging.Eventf("[PAYMENT] stars start user=%d plan=%s amount=%d payload=%s", userID, slug, starsAmount, payload)
	invoice, err := a.bot.SendInvoice(ctx, &tgbot.SendInvoiceParams{
		ChatID:        chatID,
		Title:         text.Message(lang, text.MessageStarsInvoiceTitle, planLabel(lang, slug)),
		Description:   text.Message(lang, text.MessageStarsInvoiceDescription),
		Payload:       payload,
		ProviderToken: "",
		Currency:      "XTR",
		Prices: []models.LabeledPrice{
			{Label: planLabel(lang, slug), Amount: starsAmount},
		},
	})
	a.logTelegram("SendInvoice(stars)", chatID, 0, payload, nil, err)
	if err != nil {
		reason := starsFailureReason(err, a.cfg.Token)
		if stateErr := a.db.MarkStarsOrderFailed(ctx, payload, reason); stateErr != nil {
			applogging.Eventf("[PAYMENT] stars invoice_failure_state_error user=%d plan=%s payload=%s error=%v", userID, slug, payload, stateErr)
		}
		applogging.Eventf("[PAYMENT] stars invoice_failed user=%d plan=%s amount=%d payload=%s error=%s", userID, slug, starsAmount, payload, reason)
		cfg := a.paymentConfig(ctx)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), paymentMethodKeyboardOptions(lang, slug, admin, a.giftCardCredentialsConfigured(cfg), a.usdtPaymentEnabled(slug, cfg)))
		return
	}
	if invoice == nil {
		const reason = "telegram returned an empty invoice response"
		if stateErr := a.db.MarkStarsOrderFailed(ctx, payload, reason); stateErr != nil {
			applogging.Eventf("[PAYMENT] stars invoice_failure_state_error user=%d plan=%s payload=%s error=%v", userID, slug, payload, stateErr)
		}
		applogging.Eventf("[PAYMENT] stars invoice_failed user=%d plan=%s amount=%d payload=%s error=%s", userID, slug, starsAmount, payload, reason)
		cfg := a.paymentConfig(ctx)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), paymentMethodKeyboardOptions(lang, slug, admin, a.giftCardCredentialsConfigured(cfg), a.usdtPaymentEnabled(slug, cfg)))
		return
	}
	if stateErr := a.db.MarkStarsOrderInvoiceSent(ctx, payload, invoice.ID); stateErr != nil {
		applogging.Eventf("[PAYMENT] stars invoice_sent_state_error user=%d plan=%s payload=%s message=%d error=%v", userID, slug, payload, invoice.ID, stateErr)
	}
	applogging.Eventf("[PAYMENT] stars invoice_sent user=%d plan=%s amount=%d payload=%s message=%d", userID, slug, starsAmount, payload, invoice.ID)
}

func (a *App) handleStarsPreCheckout(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	query := update.PreCheckoutQuery
	lang := a.langFor(ctx, query.From)
	fail := func(reason string) {
		applogging.Eventf("[PAYMENT] stars precheckout_reject payload=%s reason=%s", query.InvoicePayload, reason)
		if stateErr := a.db.MarkStarsOrderPreCheckoutRejected(ctx, query.InvoicePayload, reason); stateErr != nil {
			applogging.Eventf("[PAYMENT] stars precheckout_reject_state_error payload=%s error=%v", query.InvoicePayload, stateErr)
		}
		_, err := b.AnswerPreCheckoutQuery(ctx, &tgbot.AnswerPreCheckoutQueryParams{
			PreCheckoutQueryID: query.ID,
			OK:                 false,
			ErrorMessage:       text.Message(lang, text.MessageStarsPreCheckoutFailed),
		})
		a.logCallbackAnswer("AnswerPreCheckoutQuery", query.ID, text.Message(lang, text.MessageStarsPreCheckoutFailed), err)
	}

	order, err := a.db.StarsOrderByPayload(ctx, query.InvoicePayload)
	if err != nil {
		fail("order_not_found")
		return
	}
	if !starsOrderAwaitingPayment(order.Status) {
		fail("order_not_pending")
		return
	}
	if query.From == nil || order.UserID != query.From.ID {
		fail("user_mismatch")
		return
	}
	if query.Currency != "XTR" || order.AmountStars != query.TotalAmount {
		fail("amount_mismatch")
		return
	}
	applogging.Eventf("[PAYMENT] stars precheckout_ok user=%d plan=%s amount=%d payload=%s", order.UserID, order.PlanSlug, order.AmountStars, order.Payload)
	_, answerErr := b.AnswerPreCheckoutQuery(ctx, &tgbot.AnswerPreCheckoutQueryParams{
		PreCheckoutQueryID: query.ID,
		OK:                 true,
	})
	a.logCallbackAnswer("AnswerPreCheckoutQuery", query.ID, "", answerErr)
	if answerErr != nil {
		reason := "answer_failed: " + starsFailureReason(answerErr, a.cfg.Token)
		if stateErr := a.db.MarkStarsOrderPreCheckoutRejected(ctx, order.Payload, reason); stateErr != nil {
			applogging.Eventf("[PAYMENT] stars precheckout_answer_state_error payload=%s error=%v", order.Payload, stateErr)
		}
		return
	}
	if stateErr := a.db.MarkStarsOrderPreCheckoutApproved(ctx, order.Payload); stateErr != nil {
		applogging.Eventf("[PAYMENT] stars precheckout_state_error user=%d plan=%s payload=%s error=%v", order.UserID, order.PlanSlug, order.Payload, stateErr)
		return
	}
	applogging.Eventf("[PAYMENT] stars precheckout_approved user=%d plan=%s amount=%d payload=%s", order.UserID, order.PlanSlug, order.AmountStars, order.Payload)
}

func (a *App) handleStarsSuccessfulPayment(ctx context.Context, update *models.Update) {
	payment := update.Message.SuccessfulPayment
	lang := a.langFor(ctx, update.Message.From)
	chatID := update.Message.Chat.ID
	order, err := a.db.StarsOrderByPayload(ctx, payment.InvoicePayload)
	if err != nil || !starsOrderAwaitingPayment(order.Status) {
		applogging.Eventf("[PAYMENT] stars success_unknown payload=%s error=%v", payment.InvoicePayload, err)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	if payment.Currency != "XTR" || payment.TotalAmount != order.AmountStars {
		applogging.Eventf("[PAYMENT] stars success_mismatch user=%d plan=%s expected=%d got=%d currency=%s payload=%s", order.UserID, order.PlanSlug, order.AmountStars, payment.TotalAmount, payment.Currency, payment.InvoicePayload)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	if err := a.db.MarkStarsOrderPaid(ctx, order.Payload, payment.TelegramPaymentChargeID); err != nil {
		if errors.Is(err, db.ErrOrderNotPayable) {
			applogging.Eventf("[PAYMENT] stars already_processed user=%d plan=%s payload=%s", order.UserID, order.PlanSlug, order.Payload)
			return
		}
		applogging.Eventf("[PAYMENT] stars mark_paid_error user=%d plan=%s payload=%s error=%v", order.UserID, order.PlanSlug, order.Payload, err)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	outcome, err := a.flow.ConfirmExternalPayment(ctx, order.UserID, order.PlanSlug, payment.TelegramPaymentChargeID, "XTR", strconv.Itoa(order.AmountStars), a.bot)
	if err != nil {
		if errors.Is(err, paymentflow.ErrInviteLink) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
			return
		}
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	applogging.Eventf("[PAYMENT] stars success user=%d plan=%s amount=%d charge_id=%s", order.UserID, order.PlanSlug, order.AmountStars, payment.TelegramPaymentChargeID)
	a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
}

func starsOrderAwaitingPayment(status string) bool {
	return status == "pending" || status == "invoice_sent" || status == "precheckout_approved"
}

func starsFailureReason(err error, botToken string) string {
	if err == nil {
		return ""
	}
	reason := redactSecret(err.Error(), botToken, "<BOT_TOKEN>")
	const maxLength = 1000
	runes := []rune(reason)
	if len(runes) > maxLength {
		reason = string(runes[:maxLength])
	}
	return reason
}

func (a *App) startTONPayment(ctx context.Context, chatID int64, source *models.Message, userID int64, lang, slug string) {
	cfg := a.paymentConfig(ctx)
	plan, ok := a.plans.Get(slug)
	if !ok || strings.TrimSpace(plan.AmountTON) == "" || strings.TrimSpace(cfg.TONReceiveAddress) == "" {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessageTONPaymentMissingConfig), paymentMethodKeyboardOptions(lang, slug, true, a.giftCardCredentialsConfigured(cfg), a.usdtPaymentEnabled(slug, cfg)))
		return
	}
	comment, err := paymentflow.NewTONComment(userID)
	if err != nil {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	if _, err := paymentflow.TONToNano(plan.AmountTON); err != nil {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	_ = a.db.ClearPaymentAttempt(ctx, userID)
	if err := a.db.SaveTONOrder(ctx, db.TONOrder{
		UserID:    userID,
		PlanSlug:  slug,
		AmountTON: plan.AmountTON,
		Comment:   comment,
		Status:    "pending",
	}); err != nil {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	applogging.Eventf("[PAYMENT] ton start user=%d plan=%s amount=%s comment=%s", userID, slug, plan.AmountTON, comment)
	walletURL := "https://t.me/wallet"
	a.replaceSourceHTMLText(ctx, chatID, source, text.Message(lang, text.MessageTONPaymentInstructions, planLabel(lang, slug), plan.AmountTON, html.EscapeString(cfg.TONReceiveAddress), html.EscapeString(comment)), tonPaymentKeyboard(lang, walletURL))
}

func (a *App) checkTONPayment(ctx context.Context, chatID int64, userID int64, lang string) {
	cfg := a.paymentConfig(ctx)
	order, err := a.db.TONOrder(ctx, userID)
	if err != nil || order.Status != "pending" {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageTONPaymentExpired), backToMainMenuKeyboard(lang))
		return
	}
	createdAt := paymentflow.ParseRFC3339Time(order.CreatedAt)
	if time.Since(createdAt) > 24*time.Hour {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageTONPaymentExpired), backToMainMenuKeyboard(lang))
		return
	}
	if !a.usdtCredentialsConfigured(cfg) {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageTONPaymentMissingConfig), backToMainMenuKeyboard(lang))
		return
	}
	payment, found, err := a.tonClient(cfg).FindPayment(ctx, cfg.TONReceiveAddress, order.AmountTON, order.Comment, createdAt.Add(-5*time.Minute))
	if err != nil {
		applogging.Eventf("[PAYMENT] ton check_error user=%d plan=%s amount=%s comment=%s error=%v", userID, order.PlanSlug, order.AmountTON, order.Comment, err)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), tonPaymentKeyboard(lang, ""))
		return
	}
	if !found {
		applogging.Eventf("[PAYMENT] ton not_found user=%d plan=%s amount=%s comment=%s", userID, order.PlanSlug, order.AmountTON, order.Comment)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageTONPaymentNotFound), tonPaymentKeyboard(lang, ""))
		return
	}
	if err := a.db.MarkTONOrderPaid(ctx, userID, order.Comment, payment.TxHash); err != nil {
		if errors.Is(err, db.ErrOrderNotPayable) {
			applogging.Eventf("[PAYMENT] ton already_processed user=%d plan=%s tx=%s", userID, order.PlanSlug, payment.TxHash)
			return
		}
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	outcome, err := a.flow.ConfirmExternalPayment(ctx, userID, order.PlanSlug, payment.TxHash, "TON", order.AmountTON, a.bot)
	if err != nil {
		if errors.Is(err, paymentflow.ErrInviteLink) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
			return
		}
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
}

func (a *App) startUSDTPayment(ctx context.Context, chatID int64, source *models.Message, userID int64, lang, slug string) {
	cfg := a.paymentConfig(ctx)
	plan, ok := a.plans.Get(slug)
	if !ok || !a.usdtPaymentEnabled(slug, cfg) {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessageUSDTPaymentMissingConfig), paymentMethodKeyboardOptions(lang, slug, userID == a.cfg.OwnerID, a.giftCardCredentialsConfigured(cfg), false))
		return
	}
	comment, err := paymentflow.NewTONComment(userID)
	if err != nil {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	if _, err := paymentflow.USDTToMicro(plan.AmountUSDT); err != nil {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	_ = a.db.ClearPaymentAttempt(ctx, userID)
	if err := a.db.SaveUSDTOrder(ctx, db.USDTOrder{UserID: userID, PlanSlug: slug, AmountUSDT: plan.AmountUSDT, Comment: comment, Status: "pending"}); err != nil {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	walletURL, err := paymentflow.USDTTransferURL(cfg.TONReceiveAddress, plan.AmountUSDT, comment)
	if err != nil {
		a.replaceSourceText(ctx, chatID, source, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	applogging.Eventf("[PAYMENT] usdt start user=%d plan=%s amount=%s comment=%s", userID, slug, plan.AmountUSDT, comment)
	value := text.Message(lang, text.MessageUSDTPaymentInstructions, planLabel(lang, slug), plan.AmountUSDT, html.EscapeString(cfg.TONReceiveAddress), html.EscapeString(comment))
	markup := usdtPaymentKeyboard(lang, walletURL)
	if !a.replaceWithPaymentVideo(ctx, chatID, source.ID, paymentvideo.USDT, lang, value, markup, models.ParseModeHTML) {
		a.replacePaymentTextFallback(ctx, chatID, source.ID, value, markup, models.ParseModeHTML)
	}
}

func (a *App) checkUSDTPayment(ctx context.Context, chatID int64, userID int64, lang string) {
	cfg := a.paymentConfig(ctx)
	order, err := a.db.USDTOrder(ctx, userID)
	if err != nil || order.Status != "pending" {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageUSDTPaymentExpired), backToMainMenuKeyboard(lang))
		return
	}
	createdAt := paymentflow.ParseRFC3339Time(order.CreatedAt)
	if time.Since(createdAt) > 24*time.Hour {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageUSDTPaymentExpired), backToMainMenuKeyboard(lang))
		return
	}
	if !a.usdtCredentialsConfigured(cfg) {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageUSDTPaymentMissingConfig), backToMainMenuKeyboard(lang))
		return
	}
	payment, found, err := a.tonClient(cfg).FindUSDTTransfer(ctx, cfg.TONReceiveAddress, order.AmountUSDT, order.Comment, createdAt.Add(-5*time.Minute))
	if err != nil {
		applogging.Eventf("[PAYMENT] usdt check_error user=%d plan=%s error=%v", userID, order.PlanSlug, err)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), usdtPaymentKeyboard(lang, ""))
		return
	}
	if !found {
		applogging.Eventf("[PAYMENT] usdt not_found user=%d plan=%s", userID, order.PlanSlug)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageUSDTPaymentNotFound), usdtPaymentKeyboard(lang, ""))
		return
	}
	if err := a.db.MarkUSDTOrderPaid(ctx, userID, order.Comment, payment.TxHash); err != nil {
		if errors.Is(err, db.ErrOrderNotPayable) {
			applogging.Eventf("[PAYMENT] usdt already_processed user=%d plan=%s tx=%s", userID, order.PlanSlug, payment.TxHash)
			return
		}
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	outcome, err := a.flow.ConfirmExternalPayment(ctx, userID, order.PlanSlug, payment.TxHash, "USDT", order.AmountUSDT, a.bot)
	if err != nil {
		if errors.Is(err, paymentflow.ErrInviteLink) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
			return
		}
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	applogging.Eventf("[PAYMENT] usdt paid user=%d plan=%s amount=%s tx=%s", userID, order.PlanSlug, order.AmountUSDT, payment.TxHash)
	a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
}

func (a *App) sendKnownReferenceFailure(ctx context.Context, chatID int64, lang string, attempt db.PaymentAttempt) bool {
	switch attempt.ErrorText {
	case "unsupported token":
		cfg := a.paymentConfig(ctx)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageUnsupportedToken, attempt.Token, giftCardCurrencyLabel(cfg.BinanceGiftCurrencies)), backToMainMenuKeyboard(lang))
		return true
	case "amount too low":
		plan, _ := a.plans.Get(attempt.PlanSlug)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageAmountTooLow, attempt.Amount, attempt.Token, plan.AmountUSDC), backToMainMenuKeyboard(lang))
		return true
	default:
		return false
	}
}

func (a *App) handleAdminCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "admin")
	user := &update.CallbackQuery.From
	if !a.isAdmin(user) {
		_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            text.Message(a.langFor(ctx, user), text.MessageAdminOnly),
			ShowAlert:       true,
		})
		a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, text.Message(a.langFor(ctx, user), text.MessageAdminOnly), err)
		return
	}

	lang := a.langFor(ctx, user)
	chatID := update.CallbackQuery.Message.Message.Chat.ID
	messageID := update.CallbackQuery.Message.Message.ID
	data := update.CallbackQuery.Data

	switch {
	case data == "admin:menu":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageAdminMenu), adminKeyboard(lang))
	case data == "admin:cancel":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageAdminMenu), adminKeyboard(lang))
	case data == "admin:overview":
		report, err := a.analytics.SubscriptionOverview(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:revenue":
		report, err := a.analytics.RevenueOverview(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:purchases":
		report, err := a.analytics.PurchasesOverview(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:visits":
		report, err := a.analytics.VisitsReport(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:manual_links":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageManualLinksTitle), manualLinksKeyboard(lang))
	case strings.HasPrefix(data, "admin:manual_link:"):
		slug := strings.TrimPrefix(data, "admin:manual_link:")
		link, err := a.createManualInviteLink(ctx, user.ID, slug)
		if err != nil {
			applogging.Eventf("[MANUAL_INVITE] create_error admin=%d plan=%s error=%v", user.ID, slug, err)
			a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageManualLinkFailed), manualLinksKeyboard(lang))
			break
		}
		value := text.Message(lang, text.MessageManualLinkCreated, planLabel(lang, slug), html.EscapeString(link))
		a.replaceAdminHTMLText(ctx, chatID, messageID, value, manualLinkCreatedKeyboard(lang))
	case data == "admin:settings":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSettingsTitle), settingsKeyboard(lang))
	case data == "admin:landing_page":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageLandingPageTitle), landingPageKeyboard(lang))
	case data == "admin:landing_page:promo_video":
		_ = a.setPendingVideoKey(ctx, user.ID, "promotional_video")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPromoVideo), landingPagePromptKeyboard(lang))
	case data == "admin:landing_page:description":
		_ = a.setPendingTextKey(ctx, user.ID, "landing_page_description")
		a.replaceAdminHTMLText(ctx, chatID, messageID, a.landingPageDescriptionPromptText(ctx, lang), landingPagePromptKeyboard(lang))
	case data == "admin:settings:languages":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageLanguagesTitle), languageKeyboard(lang))
	case data == "admin:settings:guided_images":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageGuidedImagesTitle), guidedImagesKeyboard(lang))
	case data == "admin:videos":
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageVideosPlaceholder), videoKeyboard(lang))
	case data == "admin:subscription_options":
		a.replaceAdminText(ctx, chatID, messageID, a.subscriptionOptionsText(lang), subscriptionOptionsKeyboard(lang))
	case strings.HasPrefix(data, "admin:subscription:plan:"):
		slug := strings.TrimPrefix(data, "admin:subscription:plan:")
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, a.planSubscriptionOptionsText(lang, slug), planSubscriptionOptionsKeyboard(lang, slug))
	case strings.HasPrefix(data, "admin:subscription:price:"):
		slug := strings.TrimPrefix(data, "admin:subscription:price:")
		cfg := a.paymentConfig(ctx)
		if !a.giftCardCredentialsConfigured(cfg) {
			_ = a.clearAdminPending(ctx, user.ID)
			a.replacePaymentCredentialsRequired(ctx, chatID, messageID, lang, slug, a.giftCardCredentialsMessage(lang, cfg), a.giftCardCredentialsURL(cfg))
			break
		}
		_ = a.setPendingTextKey(ctx, user.ID, planPriceSettingKey(slug))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPlanPrice), planOptionPromptKeyboard(lang, slug))
	case strings.HasPrefix(data, "admin:subscription:stars_price:"):
		slug := strings.TrimPrefix(data, "admin:subscription:stars_price:")
		_ = a.setPendingTextKey(ctx, user.ID, planSettingKey(slug, "stars"))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPlanStarsPrice), planOptionPromptKeyboard(lang, slug))
	case strings.HasPrefix(data, "admin:subscription:usdt_price:"):
		slug := strings.TrimPrefix(data, "admin:subscription:usdt_price:")
		cfg := a.paymentConfig(ctx)
		if !a.usdtCredentialsConfigured(cfg) {
			_ = a.clearAdminPending(ctx, user.ID)
			a.replacePaymentCredentialsRequired(ctx, chatID, messageID, lang, slug, a.telegramWalletCredentialsMessage(lang, cfg), a.telegramWalletURL(cfg))
			break
		}
		_ = a.setPendingTextKey(ctx, user.ID, planSettingKey(slug, "usdt"))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPlanUSDTPrice), planOptionPromptKeyboard(lang, slug))
	case strings.HasPrefix(data, "admin:subscription:gram_price:"):
		slug := strings.TrimPrefix(data, "admin:subscription:gram_price:")
		_ = a.setPendingTextKey(ctx, user.ID, planSettingKey(slug, "ton"))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPlanGramPrice), planOptionPromptKeyboard(lang, slug))
	case strings.HasPrefix(data, "admin:subscription:gift_store_link:delete:"):
		payload := strings.TrimPrefix(data, "admin:subscription:gift_store_link:delete:")
		parts := strings.Split(payload, ":")
		if len(parts) != 2 {
			break
		}
		slug := parts[0]
		index, err := strconv.Atoi(parts[1])
		if err != nil {
			a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessagePaymentTryLater), planSubscriptionOptionsKeyboard(lang, slug))
			break
		}
		stores, err := a.deleteGiftStoreLink(ctx, slug, index)
		if err != nil {
			a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessagePaymentTryLater), planSubscriptionOptionsKeyboard(lang, slug))
			break
		}
		a.replaceAdminText(ctx, chatID, messageID, a.giftStoreLinksManagementText(lang, slug), giftStoreLinksKeyboard(lang, slug, stores))
	case strings.HasPrefix(data, "admin:subscription:gift_store_link:add:"):
		slug := strings.TrimPrefix(data, "admin:subscription:gift_store_link:add:")
		if _, ok := a.plans.Get(slug); !ok {
			break
		}
		if len(a.giftStoreLinks(slug)) >= maxGiftStoreLinks {
			a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageInvalidGiftStoreLinks), giftStoreLinksKeyboard(lang, slug, a.giftStoreLinks(slug)))
			break
		}
		_ = a.setPendingTextKey(ctx, user.ID, giftStoreLinkAddKey(slug))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendGiftStoreLink), planOptionPromptKeyboard(lang, slug))
	case strings.HasPrefix(data, "admin:subscription:gift_store_link:"):
		slug := strings.TrimPrefix(data, "admin:subscription:gift_store_link:")
		if _, ok := a.plans.Get(slug); !ok {
			break
		}
		_ = a.setPendingTextKey(ctx, user.ID, "")
		stores := a.giftStoreLinks(slug)
		a.replaceAdminText(ctx, chatID, messageID, a.giftStoreLinksManagementText(lang, slug), giftStoreLinksKeyboard(lang, slug, stores))
	case data == "admin:image:verification":
		_ = a.clearAdminPending(ctx, user.ID)
		_ = a.setPendingImageKey(ctx, user.ID, "verification_code_image")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendVerificationImage), cancelAdminFlowKeyboard(lang))
	case data == "admin:image:gift_code":
		_ = a.clearAdminPending(ctx, user.ID)
		_ = a.setPendingImageKey(ctx, user.ID, "gift_code_image")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendGiftCodeImage), cancelAdminFlowKeyboard(lang))
	case strings.HasPrefix(data, "admin:language:"):
		selected := strings.TrimPrefix(data, "admin:language:")
		if text.IsSupported(selected) {
			if err := a.db.SetUserLanguage(ctx, user.ID, selected); err != nil {
				applogging.Eventf("[LANGUAGE] save_error user=%d language=%s error=%v", user.ID, selected, err)
			} else {
				lang = selected
				a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageLanguageUpdated), settingsKeyboard(lang))
			}
		}
	case data == "admin:video:promo":
		_ = a.setPendingVideoKey(ctx, user.ID, "promotional_video")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPromoVideo), cancelAdminFlowKeyboard(lang))
	}

	_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "", err)
}

func (a *App) createManualInviteLink(ctx context.Context, adminID int64, slug string) (string, error) {
	if strings.TrimSpace(a.cfg.PrivateChannelID) == "" {
		return "", fmt.Errorf("PRIVATE_CHANNEL_ID is required")
	}
	if _, ok := a.plans.Get(slug); !ok {
		return "", fmt.Errorf("unknown plan %q", slug)
	}
	now := time.Now().UTC()
	invite, err := a.bot.CreateChatInviteLink(ctx, &tgbot.CreateChatInviteLinkParams{
		ChatID:      a.cfg.PrivateChannelID,
		Name:        fmt.Sprintf("manual-%s-%d-%d", slug, adminID, now.Unix()),
		MemberLimit: 1,
	})
	if err != nil {
		return "", err
	}
	if err := a.db.SaveManualInvite(ctx, invite.InviteLink, slug, adminID); err != nil {
		return "", err
	}
	applogging.Eventf("[MANUAL_INVITE] created admin=%d plan=%s invite=%q", adminID, slug, invite.InviteLink)
	return invite.InviteLink, nil
}

func (a *App) subscriptionOptionsText(lang string) string {
	return text.Message(lang, text.MessageSubscriptionOptions)
}

func (a *App) planSubscriptionOptionsText(lang, slug string) string {
	return text.Message(
		lang,
		text.MessagePlanSubscriptionOptions,
		planLabel(lang, slug),
		priceForDisplay(lang, a.planPrice(slug), "$"),
		priceForDisplay(lang, a.planStarsPrice(slug), "Stars"),
		priceForDisplay(lang, a.planUSDTPrice(slug), "USDT"),
		emptyDash(a.planGiftStoreLink(slug)),
	)
}

func (a *App) giftCardCredentialsConfigured(config ...Config) bool {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	return localGiftCardCredentialsConfigured(cfg)
}

func (a *App) usdtCredentialsConfigured(config ...Config) bool {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	return localUSDTCredentialsConfigured(cfg)
}

func (a *App) botPlatformURL(path string, config ...Config) string {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	base := strings.TrimRight(strings.TrimSpace(cfg.BotPlatformBaseURL), "/")
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}
	path = "/" + strings.TrimLeft(strings.TrimSpace(path), "/")
	return base + path
}

func (a *App) giftCardCredentialsURL(config ...Config) string {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	if validHTTPURL(cfg.GiftCardCredentialsURL) {
		return cfg.GiftCardCredentialsURL
	}
	return a.botPlatformURL("/account/gift-card-credentials", cfg)
}

func (a *App) telegramWalletURL(config ...Config) string {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	if validHTTPURL(cfg.TelegramWalletURL) {
		return cfg.TelegramWalletURL
	}
	return a.botPlatformURL("/account/telegram-wallets", cfg)
}

func (a *App) giftCardCredentialsMessage(lang string, config ...Config) string {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	if value := strings.TrimSpace(cfg.GiftCardCredentialsMessage); value != "" {
		return "⚠️ " + strings.TrimPrefix(value, "⚠️ ")
	}
	return text.Message(lang, text.MessageGiftCardCredentialsRequired)
}

func (a *App) telegramWalletCredentialsMessage(lang string, config ...Config) string {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	if value := strings.TrimSpace(cfg.TelegramWalletMessage); value != "" {
		return "⚠️ " + strings.TrimPrefix(value, "⚠️ ")
	}
	return text.Message(lang, text.MessageUSDTCredentialsRequired)
}

func (a *App) replacePaymentCredentialsRequired(ctx context.Context, chatID int64, messageID int, lang, slug, message, setupURL string) {
	a.replaceAdminText(ctx, chatID, messageID, message, paymentCredentialsKeyboard(lang, setupURL, slug))
}

func (a *App) savePendingTextSetting(ctx context.Context, key, value string) error {
	if slug, ok := giftStoreLinkAddSlug(key); ok {
		return a.addGiftStoreLink(ctx, slug, value)
	}
	switch key {
	case "plan_1m_usdc", "plan_3m_usdc", "plan_6m_usdc":
		if _, err := strconv.ParseFloat(value, 64); err != nil || strings.HasPrefix(value, "-") || value == "" {
			return fmt.Errorf("invalid price")
		}
	case "plan_1m_stars", "plan_3m_stars", "plan_6m_stars":
		amount, err := strconv.Atoi(value)
		if err != nil || amount <= 0 {
			return fmt.Errorf("invalid Stars price")
		}
	case "plan_1m_ton", "plan_3m_ton", "plan_6m_ton":
		amount, err := paymentflow.TONToNano(value)
		if err != nil || amount.Sign() <= 0 {
			return fmt.Errorf("invalid Gram price")
		}
	case "plan_1m_usdt", "plan_3m_usdt", "plan_6m_usdt":
		amount, err := paymentflow.USDTToMicro(value)
		if err != nil || amount.Sign() <= 0 {
			return fmt.Errorf("invalid USDT price")
		}
	case "plan_1m_gift_store_link", "plan_3m_gift_store_link", "plan_6m_gift_store_link":
		if _, err := parseGiftStoreLinks(value); err != nil {
			return err
		}
	case "landing_page_description":
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("description cannot be empty")
		}
		return a.saveLocalizedDescription(ctx, key, value)
	default:
		return fmt.Errorf("unknown setting")
	}
	return a.setSubscriptionOption(ctx, key, value)
}

func planSubscriptionOptionSlug(key string) (string, bool) {
	for _, slug := range []string{"1m", "3m", "6m"} {
		for _, field := range []string{"usdc", "stars", "ton", "usdt", "gift_store_link"} {
			if key == planSettingKey(slug, field) {
				return slug, true
			}
		}
	}
	return "", false
}

func (a *App) giftCardPurchaseText(lang, slug, amount, configuredCurrencies string) string {
	stores := giftStoreLinksForDisplay(a.planGiftStoreLink(slug))
	details := text.Message(lang, text.MessageGiftCardPaymentDetails, amount, stores)
	if stores == "" {
		details = text.Message(lang, text.MessageGiftCardPaymentNoStores, amount)
	}
	return text.Message(lang, text.MessageGiftCardDescription, giftCardCurrencyLabel(configuredCurrencies)) + "\n\n" + details
}

func giftCardCurrencyLabel(configured string) string {
	hasUSDC := false
	hasUSDT := false
	for _, value := range strings.FieldsFunc(configured, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '/'
	}) {
		switch strings.ToUpper(strings.TrimSpace(value)) {
		case "USDC":
			hasUSDC = true
		case "USDT":
			hasUSDT = true
		}
	}
	switch {
	case hasUSDC && hasUSDT:
		return "USDC/USDT"
	case hasUSDT:
		return "USDT"
	default:
		return "USDC"
	}
}

func (a *App) landingPageDescriptionPromptText(ctx context.Context, lang string) string {
	return html.EscapeString(text.Message(lang, text.MessageLandingPageDescriptionPrompt)) + "\n\n<b>" + html.EscapeString(text.Message(lang, text.MessageCurrentLandingPageDescription)) + ":</b>\n<pre>" + html.EscapeString(a.landingPageDescription(ctx, lang)) + "</pre>"
}

func (a *App) landingPageDescription(ctx context.Context, lang string) string {
	fallback := text.Message(lang, text.MessagePromoDescription)
	value, err := a.db.LocalizedSetting(ctx, "landing_page_description", lang, fallback)
	if err != nil || strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func priceForDisplay(lang, value, currency string) string {
	value = strings.TrimSpace(value)
	if value != "" {
		return value + " " + currency
	}
	switch lang {
	case string(text.AR):
		return "غير متاح"
	case string(text.DE):
		return "Nicht verfügbar"
	case string(text.ES):
		return "No disponible"
	case string(text.FR):
		return "Indisponible"
	default:
		return "Not available"
	}
}

func (a *App) planPrice(slug string) string {
	switch slug {
	case "1m":
		return a.cfg.Plan1MUSDC
	case "3m":
		return a.cfg.Plan3MUSDC
	case "6m":
		return a.cfg.Plan6MUSDC
	default:
		return ""
	}
}

func (a *App) planStarsPrice(slug string) string {
	switch slug {
	case "1m":
		return a.cfg.Plan1MStars
	case "3m":
		return a.cfg.Plan3MStars
	case "6m":
		return a.cfg.Plan6MStars
	default:
		return ""
	}
}

func (a *App) planGramPrice(slug string) string {
	switch slug {
	case "1m":
		return a.cfg.Plan1MTON
	case "3m":
		return a.cfg.Plan3MTON
	case "6m":
		return a.cfg.Plan6MTON
	default:
		return ""
	}
}

func (a *App) planUSDTPrice(slug string) string {
	switch slug {
	case "1m":
		return a.cfg.Plan1MUSDT
	case "3m":
		return a.cfg.Plan3MUSDT
	case "6m":
		return a.cfg.Plan6MUSDT
	default:
		return ""
	}
}

func (a *App) usdtPaymentEnabled(slug string, config ...Config) bool {
	cfg := a.cfg
	if len(config) > 0 {
		cfg = config[0]
	}
	plan, ok := a.plans.Get(slug)
	return ok && strings.TrimSpace(plan.AmountUSDT) != "" && a.usdtCredentialsConfigured(cfg)
}

func (a *App) planGiftStoreLink(slug string) string {
	if value, ok := a.cfg.PlanGiftStoreLinks[slug]; ok {
		return value
	}
	return a.cfg.GiftStoreLink
}

func planPriceSettingKey(slug string) string {
	switch slug {
	case "1m":
		return "plan_1m_usdc"
	case "3m":
		return "plan_3m_usdc"
	case "6m":
		return "plan_6m_usdc"
	default:
		return ""
	}
}

func planLabel(lang, slug string) string {
	switch slug {
	case "1m":
		return text.Button(lang, text.ButtonSubscribeOneMonth)
	case "3m":
		return text.Button(lang, text.ButtonSubscribeThreeMonths)
	case "6m":
		return text.Button(lang, text.ButtonSubscribeSixMonths)
	default:
		return slug
	}
}

func configuredLabel(lang string, configured bool) string {
	if configured {
		if lang == string(text.EN) {
			return "configured"
		}
		return "مضبوط"
	}
	if lang == string(text.EN) {
		return "not configured"
	}
	return "غير مضبوط"
}
