package bot

import (
	"context"
	"fmt"
	"time"

	"wiki-subscription/internal/text"
)

// ConfirmDemoStarsPayment simulates the Telegram checkout and then uses the
// same fulfillment and customer response as a successful real Stars payment.
func (a *App) ConfirmDemoStarsPayment(ctx context.Context, chatID, userID int64, slug string) (string, error) {
	if !a.cfg.DemoMode {
		return "", fmt.Errorf("demo Stars confirmation is unavailable outside demo mode")
	}
	lang := a.langForUserID(ctx, userID)
	plan, ok := a.plans.Get(slug)
	if !ok || plan.AmountStars == "" {
		a.sendText(ctx, chatID, text.Message(lang, text.MessageStarsPaymentMissingConfig), backToMainMenuKeyboard(lang))
		return "", fmt.Errorf("unknown demo Stars plan %q", slug)
	}

	reference := fmt.Sprintf("demo-stars-%d-%d", userID, time.Now().UTC().UnixNano())
	outcome, err := a.flow.ConfirmExternalPayment(ctx, userID, slug, reference, "XTR", plan.AmountStars, nil, a.bot)
	a.sendExternalPaymentConfirmation(ctx, chatID, lang, outcome, err)
	if err != nil {
		return "", err
	}

	a.demoInvite = outcome.InviteLink
	return outcome.InviteLink, nil
}
