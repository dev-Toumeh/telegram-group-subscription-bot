package bot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"wiki-subscription/internal/db"
	paymentflow "wiki-subscription/internal/payment"
	"wiki-subscription/internal/text"
)

const (
	demoGiftCardVerificationCode = "1111222233334444"
	demoGiftCardRedemptionCode   = "TESTCARD12345678"
)

func (a *App) handleDemoGiftCardInput(ctx context.Context, chatID, userID int64, lang, value string, attempt db.PaymentAttempt) bool {
	if !a.cfg.DemoMode {
		return false
	}
	code := paymentflow.NormalizeGiftCode(value)
	switch {
	case attempt.Status == "awaiting_reference" && code == demoGiftCardVerificationCode:
		plan, ok := a.plans.Get(attempt.PlanSlug)
		if !ok || a.flow.EnableCodeEntryFromReference(ctx, userID) != nil {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
			return true
		}
		a.sendHTMLText(ctx, chatID, text.Message(lang, text.MessageDemoVerificationAccepted, plan.AmountUSDC, demoGiftCardRedemptionCode), backToMainMenuKeyboard(lang))
		return true
	case (attempt.Status == "awaiting_code" || attempt.Status == "awaiting_code_prompt") && code == demoGiftCardRedemptionCode:
		if attempt.Status == "awaiting_code_prompt" {
			if err := a.flow.EnableCodeEntry(ctx, userID); err != nil {
				a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
				return true
			}
		}
		plan, ok := a.plans.Get(attempt.PlanSlug)
		if !ok {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
			return true
		}
		reference := fmt.Sprintf("demo-gift-%d-%d", userID, time.Now().UTC().UnixNano())
		outcome, err := a.flow.ConfirmExternalPayment(ctx, userID, attempt.PlanSlug, reference, "USDC", plan.AmountUSDC, nil, a.bot)
		if err != nil {
			if errors.Is(err, paymentflow.ErrInviteLink) {
				a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
				return true
			}
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
			return true
		}
		a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
		return true
	default:
		return false
	}
}

func demoGiftCardInstructions(lang string) string {
	return text.Message(lang, text.MessageDemoGiftCardInstructions, demoGiftCardVerificationCode)
}
