package bot

import (
	"context"
	"errors"
	"fmt"
	"time"

	paymentflow "wiki-subscription/internal/payment"
	"wiki-subscription/internal/text"
)

// ConfirmDemoUSDTPayment skips only the external transaction lookup. Everything
// after a successful lookup uses the normal payment flow and customer response.
func (a *App) ConfirmDemoUSDTPayment(ctx context.Context, chatID, userID int64, slug string) (string, error) {
	if !a.cfg.DemoMode {
		return "", fmt.Errorf("demo USDT confirmation is unavailable outside demo mode")
	}
	lang := a.langForUserID(ctx, userID)
	plan, ok := a.plans.Get(slug)
	if !ok || plan.AmountUSDT == "" {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageUSDTPaymentExpired), backToMainMenuKeyboard(lang))
		return "", fmt.Errorf("unknown demo USDT plan %q", slug)
	}

	reference := fmt.Sprintf("demo-usdt-%d-%d", userID, time.Now().UTC().UnixNano())
	outcome, err := a.flow.ConfirmExternalPayment(ctx, userID, slug, reference, "USDT", plan.AmountUSDT, nil, a.bot)
	a.sendExternalPaymentConfirmation(ctx, chatID, lang, outcome, err)
	if err != nil {
		return "", err
	}

	a.demoInvite = outcome.InviteLink
	return outcome.InviteLink, nil
}

func (a *App) sendExternalPaymentConfirmation(ctx context.Context, chatID int64, lang string, outcome paymentflow.RedeemOutcome, confirmationErr error) {
	if confirmationErr != nil {
		if errors.Is(confirmationErr, paymentflow.ErrInviteLink) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
			return
		}
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
		return
	}
	a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
}
