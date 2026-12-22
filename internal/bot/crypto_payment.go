package bot

import (
	"context"
	"errors"
	"time"

	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/db"
	paymentflow "wiki-subscription/internal/payment"
	applogging "wiki-subscription/internal/shared/logging"
	"wiki-subscription/internal/text"
)

const (
	// cryptoOrderLifetime is how long a TON or USDT order can be confirmed.
	cryptoOrderLifetime = 24 * time.Hour
	// cryptoOrderReuse is how long reopening the payment page shows the same
	// comment. It is shorter than the lifetime so a shown order stays payable.
	cryptoOrderReuse = 12 * time.Hour
)

type cryptoMethod struct {
	name          string
	expired       text.Key
	missingConfig text.Key
	notFound      text.Key
	keyboard      func(lang, walletURL string) models.ReplyMarkup
	find          func(ctx context.Context, address, amount, comment string, since time.Time) (paymentflow.TONPayment, bool, error)
}

// openCryptoOrder returns the payment comment to show: that of a recent matching
// order, or else newComment.
func (a *App) openCryptoOrder(ctx context.Context, method string, userID int64, slug, amount, newComment string) (string, error) {
	order, err := a.db.OpenCryptoOrder(ctx, db.CryptoOrder{
		Comment:  newComment,
		Method:   method,
		UserID:   userID,
		PlanSlug: slug,
		Amount:   amount,
	}, time.Now().Add(-cryptoOrderReuse))
	return order.Comment, err
}

func (a *App) checkTONPayment(ctx context.Context, chatID int64, userID int64, lang string) {
	cfg := a.paymentConfig(ctx)
	a.checkCryptoPayment(ctx, cfg, chatID, userID, lang, cryptoMethod{
		name:          db.MethodTON,
		expired:       text.MessageTONPaymentExpired,
		missingConfig: text.MessageTONPaymentMissingConfig,
		notFound:      text.MessageTONPaymentNotFound,
		keyboard:      tonPaymentKeyboard,
		find:          a.tonClient(cfg).FindPayment,
	})
}

func (a *App) checkUSDTPayment(ctx context.Context, chatID int64, userID int64, lang string) {
	cfg := a.paymentConfig(ctx)
	a.checkCryptoPayment(ctx, cfg, chatID, userID, lang, cryptoMethod{
		name:          db.MethodUSDT,
		expired:       text.MessageUSDTPaymentExpired,
		missingConfig: text.MessageUSDTPaymentMissingConfig,
		notFound:      text.MessageUSDTPaymentNotFound,
		keyboard:      usdtPaymentKeyboard,
		find:          a.tonClient(cfg).FindUSDTTransfer,
	})
}

// checkCryptoPayment looks for a transfer matching any of the user's recent
// orders, so a payment made with an earlier comment is found too.
func (a *App) checkCryptoPayment(ctx context.Context, cfg Config, chatID, userID int64, lang string, method cryptoMethod) {
	orders, err := a.db.PendingCryptoOrders(ctx, userID, method.name, time.Now().Add(-cryptoOrderLifetime))
	if err != nil {
		applogging.Eventf("[PAYMENT] %s order_lookup_error user=%d error=%v", method.name, userID, err)
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), method.keyboard(lang, ""))
		return
	}
	if len(orders) == 0 {
		a.sendText(ctx, chatID, text.Message(lang, method.expired), backToMainMenuKeyboard(lang))
		return
	}
	if !a.usdtCredentialsConfigured(cfg) {
		a.sendText(ctx, chatID, text.Message(lang, method.missingConfig), backToMainMenuKeyboard(lang))
		return
	}

	lookupFailed := false
	for _, order := range orders {
		createdAt := paymentflow.ParseRFC3339Time(order.CreatedAt)
		payment, found, err := method.find(ctx, cfg.TONReceiveAddress, order.Amount, order.Comment, createdAt.Add(-5*time.Minute))
		if err != nil {
			lookupFailed = true
			applogging.Eventf("[PAYMENT] %s check_error user=%d plan=%s amount=%s comment=%s error=%v", method.name, userID, order.PlanSlug, order.Amount, order.Comment, err)
			continue
		}
		if found {
			a.confirmCryptoPayment(ctx, chatID, lang, order, payment, method)
			return
		}
		applogging.Eventf("[PAYMENT] %s not_found user=%d plan=%s amount=%s comment=%s", method.name, userID, order.PlanSlug, order.Amount, order.Comment)
	}
	if lookupFailed {
		a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), method.keyboard(lang, ""))
		return
	}
	a.sendText(ctx, chatID, text.Message(lang, method.notFound), method.keyboard(lang, ""))
}

func (a *App) confirmCryptoPayment(ctx context.Context, chatID int64, lang string, order db.CryptoOrder, payment paymentflow.TONPayment, method cryptoMethod) {
	outcome, err := a.flow.ConfirmExternalPayment(ctx, order.UserID, order.PlanSlug, payment.TxHash, method.name, order.Amount, db.ClaimCryptoOrder(order.Comment, payment.TxHash), a.bot)
	switch {
	case errors.Is(err, db.ErrOrderNotPayable):
		applogging.Eventf("[PAYMENT] %s already_processed user=%d plan=%s tx=%s", method.name, order.UserID, order.PlanSlug, payment.TxHash)
	case errors.Is(err, paymentflow.ErrInviteLink):
		a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
	case err != nil:
		// The order is still pending, so the check button can complete it later.
		a.reportUnsavedPayment(ctx, chatID, order.UserID, lang, outcome, method.keyboard(lang, ""))
	default:
		applogging.Eventf("[PAYMENT] %s paid user=%d plan=%s amount=%s tx=%s", method.name, order.UserID, order.PlanSlug, order.Amount, payment.TxHash)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), purchasedSubscriptionKeyboard(lang))
	}
}

// reportUnsavedPayment tells the customer not to pay again and gives the owner
// what is needed to grant access manually.
func (a *App) reportUnsavedPayment(ctx context.Context, chatID, userID int64, lang string, payment paymentflow.RedeemOutcome, markup models.ReplyMarkup) {
	applogging.Eventf("[PAYMENT] not_activated user=%d plan=%s token=%s amount=%s reference=%s", userID, payment.PlanSlug, payment.Token, payment.Amount, payment.Reference)
	a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentNotActivated), markup)
	if a.cfg.OwnerID == 0 {
		return
	}
	a.sendText(ctx, a.cfg.OwnerID, text.Message(a.langForUserID(ctx, a.cfg.OwnerID), text.MessageAdminPaymentNotActivated, userID, emptyDash(payment.PlanSlug), payment.Amount, payment.Token, emptyDash(payment.Reference)), nil)
}
