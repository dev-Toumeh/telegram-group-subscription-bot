package payment

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"

	"wiki-subscription/internal/db"
	applogging "wiki-subscription/internal/shared/logging"
	"wiki-subscription/internal/subscription"
)

var (
	ErrInvalidReference = errors.New("invalid reference")
	ErrUnsupportedToken = errors.New("unsupported token")
	ErrAmountTooLow     = errors.New("amount too low")
	ErrVerifyLimitHit   = errors.New("verify limit hit")
	ErrInvalidLimitHit  = errors.New("invalid input limit hit")
	ErrRedeemLimitHit   = errors.New("redeem limit hit")
	ErrInviteLink       = errors.New("invite link error")
	// ErrPaymentNotSaved means the money arrived but the subscription could not be saved.
	ErrPaymentNotSaved = errors.New("payment received but not saved")
)

const (
	localAttemptLimitsEnabled = false
	verifyFailureLimit        = 2
	verifyFailureWindow       = time.Hour
	invalidInputLimit         = 10
	invalidInputWindow        = 24 * time.Hour
	redeemFailureLimit        = 2
	redeemFailureWindow       = 24 * time.Hour
)

// saveRetryDelays are the pauses before each attempt to save a received payment.
var saveRetryDelays = []time.Duration{0, 500 * time.Millisecond, 2 * time.Second}

type verifierRedeemer interface {
	Verify(ctx context.Context, referenceNo string) (VerifyResult, error)
	Redeem(ctx context.Context, code, externalUID string) (RedeemResult, error)
}

type inviteLinker interface {
	SubscriberLink(ctx context.Context, client *tgbot.Bot, userID int64) (string, error)
	RevokeLink(ctx context.Context, client *tgbot.Bot, inviteLink string) error
}

type FlowService struct {
	db            *db.DB
	binance       verifierRedeemer
	channel       inviteLinker
	plans         *subscription.Catalog
	allowedTokens map[string]bool
}

type RedeemOutcome struct {
	PlanSlug       string
	Reference      string
	InviteLink     string
	ExpiresAt      time.Time
	Token          string
	Amount         string
	RequiredAmount string
}

func NewFlowService(database *db.DB, binance verifierRedeemer, channel inviteLinker, plans *subscription.Catalog) *FlowService {
	return &FlowService{db: database, binance: binance, channel: channel, plans: plans, allowedTokens: map[string]bool{"USDC": true}}
}

// SetAllowedTokens applies the account-level currency choice supplied by the
// registration platform. Invalid or empty values safely fall back to USDC.
func (s *FlowService) SetAllowedTokens(value string) {
	s.allowedTokens = map[string]bool{}
	for _, token := range strings.Split(strings.ToUpper(value), ",") {
		token = strings.TrimSpace(token)
		if token == "USDC" || token == "USDT" {
			s.allowedTokens[token] = true
		}
	}
	if len(s.allowedTokens) == 0 {
		s.allowedTokens["USDC"] = true
	}
}

func (s *FlowService) Start(ctx context.Context, userID int64, planSlug string) (subscription.Plan, error) {
	plan, ok := s.plans.Get(planSlug)
	if !ok {
		applogging.Eventf("[PAYMENT] start user=%d plan=%s error=unknown_plan", userID, planSlug)
		return subscription.Plan{}, fmt.Errorf("unknown plan")
	}
	if strings.TrimSpace(plan.AmountUSDC) == "" {
		applogging.Eventf("[PAYMENT] start user=%d plan=%s error=plan_amount_missing", userID, planSlug)
		return subscription.Plan{}, fmt.Errorf("plan amount missing")
	}

	applogging.Eventf("[PAYMENT] start user=%d plan=%s amount=%s status=awaiting_reference", userID, planSlug, plan.AmountUSDC)
	err := s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
		UserID:   userID,
		PlanSlug: planSlug,
		Status:   "awaiting_reference",
	})
	return plan, err
}

func (s *FlowService) HandleReference(ctx context.Context, userID int64, referenceNo string) (subscription.Plan, VerifyResult, error) {
	attempt, err := s.db.PaymentAttempt(ctx, userID)
	if err != nil {
		return subscription.Plan{}, VerifyResult{}, err
	}
	if attempt.Status != "awaiting_reference" {
		return subscription.Plan{}, VerifyResult{}, fmt.Errorf("reference not expected")
	}

	plan, ok := s.plans.Get(attempt.PlanSlug)
	if !ok {
		return subscription.Plan{}, VerifyResult{}, fmt.Errorf("unknown plan")
	}

	normalizedReference, err := ValidateVerificationCode(referenceNo)
	if err != nil {
		normalizedInput := NormalizeGiftCode(referenceNo)
		if result, ok, cacheErr := s.cachedVerificationResult(ctx, normalizedInput); ok {
			applogging.Eventf("[PAYMENT] verify cache_hit user=%d plan=%s reference=%s valid=%v token=%s amount=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedInput), result.Valid, result.Token, result.Amount, cacheErr)
			return plan, result, cacheErr
		}
		applogging.Eventf("[PAYMENT] verify local_reject user=%d plan=%s input=%s error=%v", userID, attempt.PlanSlug, maskCode(referenceNo), err)
		_ = s.cacheVerificationResult(ctx, normalizedInput, "invalid_pattern", VerifyResult{}, err.Error())
		if limitErr := s.recordInvalidInput(ctx, userID); limitErr != nil {
			applogging.Eventf("[PAYMENT] verify invalid_limit user=%d plan=%s error=%v", userID, attempt.PlanSlug, limitErr)
			return plan, VerifyResult{}, limitErr
		}
		return plan, VerifyResult{}, err
	}
	if result, ok, err := s.cachedVerificationResult(ctx, normalizedReference); ok {
		applogging.Eventf("[PAYMENT] verify cache_hit user=%d plan=%s reference=%s valid=%v token=%s amount=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedReference), result.Valid, result.Token, result.Amount, err)
		if err != nil {
			return plan, result, err
		}
		return s.applyVerificationResult(ctx, userID, attempt, plan, normalizedReference, result)
	}
	if err := s.ensureVerifyAllowed(ctx, userID); err != nil {
		applogging.Eventf("[PAYMENT] verify blocked user=%d plan=%s reference=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedReference), err)
		return plan, VerifyResult{}, err
	}

	applogging.Eventf("[PAYMENT] verify binance_call user=%d plan=%s reference=%s", userID, attempt.PlanSlug, maskCode(normalizedReference))
	result, err := s.binance.Verify(ctx, normalizedReference)
	if err != nil {
		applogging.Eventf("[PAYMENT] verify binance_error user=%d plan=%s reference=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedReference), err)
		_ = s.db.RecordVerifyFailure(ctx, userID)
		s.cacheBinanceFailure(ctx, normalizedReference, "verification", "invalid", err)
		_ = s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
			UserID:      userID,
			PlanSlug:    attempt.PlanSlug,
			Status:      "awaiting_reference",
			ReferenceNo: normalizedReference,
			ErrorText:   err.Error(),
		})
		return plan, VerifyResult{}, err
	}
	if !result.Valid {
		applogging.Eventf("[PAYMENT] verify invalid_result user=%d plan=%s reference=%s token=%s amount=%s", userID, attempt.PlanSlug, maskCode(normalizedReference), result.Token, result.Amount)
		_ = s.db.RecordVerifyFailure(ctx, userID)
		_ = s.cacheVerificationResult(ctx, normalizedReference, "invalid", result, "")
		return plan, result, ErrInvalidReference
	}
	applogging.Eventf("[PAYMENT] verify valid_result user=%d plan=%s reference=%s token=%s amount=%s", userID, attempt.PlanSlug, maskCode(normalizedReference), result.Token, result.Amount)
	_ = s.cacheVerificationResult(ctx, normalizedReference, "valid", result, "")
	return s.applyVerificationResult(ctx, userID, attempt, plan, normalizedReference, result)
}

func (s *FlowService) EnableCodeEntryFromReference(ctx context.Context, userID int64) error {
	attempt, err := s.db.PaymentAttempt(ctx, userID)
	if err != nil {
		return err
	}
	if attempt.Status != "awaiting_reference" {
		return fmt.Errorf("reference not expected")
	}
	attempt.Status = "awaiting_code"
	return s.db.SavePaymentAttempt(ctx, attempt)
}

func (s *FlowService) HandleVerificationCode(ctx context.Context, userID int64, verificationCode string) (subscription.Plan, VerifyResult, error) {
	attempt, err := s.db.PaymentAttempt(ctx, userID)
	if err != nil {
		return subscription.Plan{}, VerifyResult{}, err
	}
	if attempt.Status != "awaiting_code" {
		return subscription.Plan{}, VerifyResult{}, fmt.Errorf("verification code not expected")
	}

	plan, ok := s.plans.Get(attempt.PlanSlug)
	if !ok {
		return subscription.Plan{}, VerifyResult{}, fmt.Errorf("unknown plan")
	}

	normalizedCode, err := ValidateVerificationCode(verificationCode)
	if err != nil {
		normalizedInput := NormalizeGiftCode(verificationCode)
		if result, ok, cacheErr := s.cachedVerificationResult(ctx, normalizedInput); ok {
			applogging.Eventf("[PAYMENT] verify cache_hit user=%d plan=%s reference=%s valid=%v token=%s amount=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedInput), result.Valid, result.Token, result.Amount, cacheErr)
			return plan, result, cacheErr
		}
		applogging.Eventf("[PAYMENT] verify local_reject user=%d plan=%s input=%s error=%v", userID, attempt.PlanSlug, maskCode(verificationCode), err)
		_ = s.cacheVerificationResult(ctx, normalizedInput, "invalid_pattern", VerifyResult{}, err.Error())
		if limitErr := s.recordInvalidInput(ctx, userID); limitErr != nil {
			applogging.Eventf("[PAYMENT] verify invalid_limit user=%d plan=%s error=%v", userID, attempt.PlanSlug, limitErr)
			return plan, VerifyResult{}, limitErr
		}
		return plan, VerifyResult{}, err
	}
	if result, ok, err := s.cachedVerificationResult(ctx, normalizedCode); ok {
		applogging.Eventf("[PAYMENT] verify cache_hit user=%d plan=%s reference=%s valid=%v token=%s amount=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), result.Valid, result.Token, result.Amount, err)
		if err != nil {
			return plan, result, err
		}
		return s.applyVerificationResult(ctx, userID, attempt, plan, normalizedCode, result)
	}
	if err := s.ensureVerifyAllowed(ctx, userID); err != nil {
		applogging.Eventf("[PAYMENT] verify blocked user=%d plan=%s reference=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), err)
		return plan, VerifyResult{}, err
	}

	applogging.Eventf("[PAYMENT] verify binance_call user=%d plan=%s reference=%s", userID, attempt.PlanSlug, maskCode(normalizedCode))
	result, err := s.binance.Verify(ctx, normalizedCode)
	if err != nil {
		applogging.Eventf("[PAYMENT] verify binance_error user=%d plan=%s reference=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), err)
		_ = s.db.RecordVerifyFailure(ctx, userID)
		s.cacheBinanceFailure(ctx, normalizedCode, "verification", "invalid", err)
		_ = s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
			UserID:      userID,
			PlanSlug:    attempt.PlanSlug,
			Status:      "awaiting_code",
			ReferenceNo: attempt.ReferenceNo,
			Token:       attempt.Token,
			Amount:      attempt.Amount,
			ErrorText:   err.Error(),
		})
		return plan, VerifyResult{}, err
	}
	if !result.Valid {
		applogging.Eventf("[PAYMENT] verify invalid_result user=%d plan=%s reference=%s token=%s amount=%s", userID, attempt.PlanSlug, maskCode(normalizedCode), result.Token, result.Amount)
		_ = s.db.RecordVerifyFailure(ctx, userID)
		_ = s.cacheVerificationResult(ctx, normalizedCode, "invalid", result, "")
		return plan, result, ErrInvalidReference
	}
	applogging.Eventf("[PAYMENT] verify valid_result user=%d plan=%s reference=%s token=%s amount=%s", userID, attempt.PlanSlug, maskCode(normalizedCode), result.Token, result.Amount)
	_ = s.cacheVerificationResult(ctx, normalizedCode, "valid", result, "")
	return s.applyVerificationResult(ctx, userID, attempt, plan, normalizedCode, result)
}

func (s *FlowService) HandleCode(ctx context.Context, userID int64, code string, bot *tgbot.Bot) (RedeemOutcome, error) {
	attempt, err := s.db.PaymentAttempt(ctx, userID)
	if err != nil {
		return RedeemOutcome{}, err
	}
	if attempt.Status != "awaiting_code" {
		return RedeemOutcome{}, fmt.Errorf("redeem code not expected")
	}

	plan, ok := s.plans.Get(attempt.PlanSlug)
	if !ok {
		return RedeemOutcome{}, fmt.Errorf("unknown plan")
	}

	normalizedCode, err := ValidateGiftCode(code)
	if err != nil {
		normalizedInput := NormalizeGiftCode(code)
		if outcome, cacheErr := s.cachedRedeemResult(ctx, normalizedInput, plan.AmountUSDC); cacheErr != nil {
			applogging.Eventf("[PAYMENT] redeem cache_hit user=%d plan=%s code=%s token=%s amount=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedInput), outcome.Token, outcome.Amount, cacheErr)
			return outcome, cacheErr
		}
		applogging.Eventf("[PAYMENT] redeem local_reject user=%d plan=%s input=%s error=%v", userID, attempt.PlanSlug, maskCode(code), err)
		_ = s.cacheRedeemResult(ctx, normalizedInput, "invalid_pattern", RedeemResult{}, err.Error())
		if limitErr := s.recordInvalidInput(ctx, userID); limitErr != nil {
			applogging.Eventf("[PAYMENT] redeem invalid_limit user=%d plan=%s error=%v", userID, attempt.PlanSlug, limitErr)
			return RedeemOutcome{}, limitErr
		}
		return RedeemOutcome{}, err
	}
	if outcome, err := s.cachedRedeemResult(ctx, normalizedCode, plan.AmountUSDC); err != nil {
		applogging.Eventf("[PAYMENT] redeem cache_hit user=%d plan=%s code=%s token=%s amount=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), outcome.Token, outcome.Amount, err)
		return outcome, err
	}
	if err := s.ensureRedeemAllowed(ctx, userID); err != nil {
		applogging.Eventf("[PAYMENT] redeem blocked user=%d plan=%s code=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), err)
		return RedeemOutcome{}, err
	}

	applogging.Eventf("[PAYMENT] redeem binance_call user=%d plan=%s code=%s", userID, attempt.PlanSlug, maskCode(normalizedCode))
	result, err := s.binance.Redeem(ctx, normalizedCode, strconv.FormatInt(userID, 10))
	if err != nil {
		applogging.Eventf("[PAYMENT] redeem binance_error user=%d plan=%s code=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), err)
		_ = s.db.RecordRedeemFailure(ctx, userID)
		s.cacheBinanceFailure(ctx, normalizedCode, "gift_code", "redeem_failed", err)
		_ = s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
			UserID:      userID,
			PlanSlug:    attempt.PlanSlug,
			Status:      "awaiting_code",
			ReferenceNo: attempt.ReferenceNo,
			Token:       attempt.Token,
			Amount:      attempt.Amount,
			ErrorText:   err.Error(),
		})
		return RedeemOutcome{}, err
	}
	outcome := RedeemOutcome{
		Token:          result.Token,
		Amount:         result.Amount,
		RequiredAmount: plan.AmountUSDC,
	}
	if !s.isAllowedToken(result.Token) {
		applogging.Eventf("[PAYMENT] redeem unsupported_token user=%d plan=%s code=%s token=%s amount=%s", userID, attempt.PlanSlug, maskCode(normalizedCode), result.Token, result.Amount)
		_ = s.cacheRedeemResult(ctx, normalizedCode, "unsupported_token", result, "")
		_ = s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
			UserID:      userID,
			PlanSlug:    attempt.PlanSlug,
			Status:      "awaiting_code",
			ReferenceNo: result.ReferenceNo,
			Token:       result.Token,
			Amount:      result.Amount,
			ErrorText:   "unsupported token after redeem",
		})
		return outcome, ErrUnsupportedToken
	}
	if !amountAtLeast(plan.AmountUSDC, result.Amount) {
		applogging.Eventf("[PAYMENT] redeem amount_too_low user=%d plan=%s code=%s token=%s amount=%s required=%s", userID, attempt.PlanSlug, maskCode(normalizedCode), result.Token, result.Amount, plan.AmountUSDC)
		_ = s.cacheRedeemResult(ctx, normalizedCode, "amount_too_low", result, "")
		_ = s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
			UserID:      userID,
			PlanSlug:    attempt.PlanSlug,
			Status:      "awaiting_code",
			ReferenceNo: result.ReferenceNo,
			Token:       result.Token,
			Amount:      result.Amount,
			ErrorText:   "amount too low after redeem",
		})
		return outcome, ErrAmountTooLow
	}

	paymentReference := result.ReferenceNo
	if strings.TrimSpace(paymentReference) == "" {
		paymentReference = attempt.ReferenceNo
	}
	outcome.PlanSlug = attempt.PlanSlug
	outcome.Reference = paymentReference
	_ = s.cacheRedeemResult(ctx, normalizedCode, "redeemed", result, "")
	expiresAt, err := s.savePayment(ctx, db.PaymentRecord{
		UserID:      userID,
		PlanSlug:    attempt.PlanSlug,
		ReferenceNo: paymentReference,
		Token:       result.Token,
		Amount:      result.Amount,
	}, plan.Months, nil)
	if err != nil {
		return outcome, err
	}
	link, err := s.createSubscriberInvite(ctx, userID, attempt.PlanSlug, expiresAt, bot)
	if err != nil {
		applogging.Eventf("[PAYMENT] redeem invite_link_error user=%d plan=%s code=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), err)
		_ = s.db.ClearPaymentAttempt(ctx, userID)
		outcome.ExpiresAt = expiresAt
		return outcome, ErrInviteLink
	}
	if err := s.db.ClearPaymentAttempt(ctx, userID); err != nil {
		applogging.Eventf("[PAYMENT] redeem clear_attempt_error user=%d plan=%s code=%s error=%v", userID, attempt.PlanSlug, maskCode(normalizedCode), err)
		return RedeemOutcome{}, err
	}
	applogging.Eventf("[PAYMENT] redeem success user=%d plan=%s code=%s token=%s amount=%s expires=%s", userID, attempt.PlanSlug, maskCode(normalizedCode), result.Token, result.Amount, expiresAt.Format("2006-01-02"))
	outcome.InviteLink = link
	outcome.ExpiresAt = expiresAt
	return outcome, nil
}

// savePayment stores a payment that was already received, retrying because the
// money cannot be collected again. It continues even if the bot is stopping.
func (s *FlowService) savePayment(ctx context.Context, record db.PaymentRecord, months int, claim db.OrderClaim) (time.Time, error) {
	ctx = context.WithoutCancel(ctx)
	var lastErr error
	for attempt, delay := range saveRetryDelays {
		time.Sleep(delay)
		expiresAt, err := s.db.FulfillPayment(ctx, record, months, claim, time.Now())
		if err == nil || errors.Is(err, db.ErrOrderNotPayable) {
			return expiresAt, err
		}
		lastErr = err
		applogging.Eventf("[PAYMENT] save_error user=%d plan=%s token=%s amount=%s reference=%s attempt=%d error=%v", record.UserID, record.PlanSlug, record.Token, record.Amount, record.ReferenceNo, attempt+1, err)
	}
	return time.Time{}, fmt.Errorf("%w: %w", ErrPaymentNotSaved, lastErr)
}

// ConfirmExternalPayment activates the plan for a received payment. claim marks
// the matching order as paid; if it already was, db.ErrOrderNotPayable is returned.
func (s *FlowService) ConfirmExternalPayment(ctx context.Context, userID int64, planSlug, reference, token, amount string, claim db.OrderClaim, bot *tgbot.Bot) (RedeemOutcome, error) {
	plan, ok := s.plans.Get(planSlug)
	if !ok {
		return RedeemOutcome{}, fmt.Errorf("unknown plan")
	}
	outcome := RedeemOutcome{
		PlanSlug:       planSlug,
		Reference:      reference,
		Token:          token,
		Amount:         amount,
		RequiredAmount: amount,
	}
	expiresAt, err := s.savePayment(ctx, db.PaymentRecord{
		UserID:      userID,
		PlanSlug:    planSlug,
		ReferenceNo: reference,
		Token:       token,
		Amount:      amount,
	}, plan.Months, claim)
	if err != nil {
		return outcome, err
	}
	outcome.ExpiresAt = expiresAt
	link, err := s.createSubscriberInvite(ctx, userID, planSlug, expiresAt, bot)
	if err != nil {
		applogging.Eventf("[PAYMENT] external invite_link_error user=%d plan=%s token=%s amount=%s reference=%s error=%v", userID, planSlug, token, amount, reference, err)
		_ = s.db.ClearPaymentAttempt(ctx, userID)
		return outcome, ErrInviteLink
	}
	_ = s.db.ClearPaymentAttempt(ctx, userID)
	applogging.Eventf("[PAYMENT] external success user=%d plan=%s token=%s amount=%s reference=%s expires=%s", userID, planSlug, token, amount, reference, expiresAt.Format("2006-01-02"))
	outcome.InviteLink = link
	return outcome, nil
}

func (s *FlowService) createSubscriberInvite(ctx context.Context, userID int64, planSlug string, expiresAt time.Time, bot *tgbot.Bot) (string, error) {
	if err := s.revokeUnusedSubscriberInvites(ctx, userID, bot); err != nil {
		return "", err
	}
	link, err := s.channel.SubscriberLink(ctx, bot, userID)
	if err != nil {
		return "", err
	}
	if err := s.db.SaveRecoveryInvite(ctx, link, userID, planSlug, expiresAt); err != nil {
		revokeErr := s.channel.RevokeLink(ctx, bot, link)
		return "", fmt.Errorf("save subscriber invite: %w (revoke error: %v)", err, revokeErr)
	}
	return link, nil
}

func (s *FlowService) revokeUnusedSubscriberInvites(ctx context.Context, userID int64, bot *tgbot.Bot) error {
	links, err := s.db.UnusedRecoveryInvites(ctx, userID)
	if err != nil {
		return fmt.Errorf("list subscriber invites: %w", err)
	}
	for _, link := range links {
		if err := s.channel.RevokeLink(ctx, bot, link); err != nil {
			return fmt.Errorf("revoke subscriber invite: %w", err)
		}
		if err := s.db.MarkRecoveryInviteUsed(ctx, link); err != nil {
			return fmt.Errorf("mark subscriber invite revoked: %w", err)
		}
	}
	return nil
}

func (s *FlowService) Attempt(ctx context.Context, userID int64) (db.PaymentAttempt, error) {
	return s.db.PaymentAttempt(ctx, userID)
}

func (s *FlowService) EnableCodeEntry(ctx context.Context, userID int64) error {
	attempt, err := s.db.PaymentAttempt(ctx, userID)
	if err != nil {
		return err
	}
	if attempt.Status != "awaiting_code_prompt" {
		return fmt.Errorf("code prompt not expected")
	}
	attempt.Status = "awaiting_code"
	return s.db.SavePaymentAttempt(ctx, attempt)
}

func (s *FlowService) ensureVerifyAllowed(ctx context.Context, userID int64) error {
	if !localAttemptLimitsEnabled {
		return nil
	}
	count, err := s.db.CountRecentVerifyFailures(ctx, userID, time.Now().UTC().Add(-verifyFailureWindow))
	if err != nil {
		return err
	}
	if count >= verifyFailureLimit {
		return ErrVerifyLimitHit
	}
	return nil
}

func (s *FlowService) ensureRedeemAllowed(ctx context.Context, userID int64) error {
	if !localAttemptLimitsEnabled {
		return nil
	}
	count, err := s.db.CountRecentRedeemFailures(ctx, userID, time.Now().UTC().Add(-redeemFailureWindow))
	if err != nil {
		return err
	}
	if count >= redeemFailureLimit {
		return ErrRedeemLimitHit
	}
	return nil
}

func (s *FlowService) recordInvalidInput(ctx context.Context, userID int64) error {
	if !localAttemptLimitsEnabled {
		return s.db.RecordInvalidInput(ctx, userID)
	}
	count, err := s.db.CountRecentInvalidInputs(ctx, userID, time.Now().UTC().Add(-invalidInputWindow))
	if err != nil {
		return err
	}
	if count >= invalidInputLimit {
		return ErrInvalidLimitHit
	}
	if err := s.db.RecordInvalidInput(ctx, userID); err != nil {
		return err
	}
	return nil
}

func (s *FlowService) applyVerificationResult(ctx context.Context, userID int64, attempt db.PaymentAttempt, plan subscription.Plan, code string, result VerifyResult) (subscription.Plan, VerifyResult, error) {
	if !s.isAllowedToken(result.Token) {
		applogging.Eventf("[PAYMENT] verify unsupported_token user=%d plan=%s reference=%s token=%s amount=%s", userID, attempt.PlanSlug, maskCode(code), result.Token, result.Amount)
		_ = s.db.RecordVerifyFailure(ctx, userID)
		_ = s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
			UserID:      userID,
			PlanSlug:    attempt.PlanSlug,
			Status:      attempt.Status,
			ReferenceNo: code,
			Token:       result.Token,
			Amount:      result.Amount,
			ErrorText:   "unsupported token",
		})
		return plan, result, ErrUnsupportedToken
	}
	if !amountAtLeast(plan.AmountUSDC, result.Amount) {
		applogging.Eventf("[PAYMENT] verify amount_too_low user=%d plan=%s reference=%s token=%s amount=%s required=%s", userID, attempt.PlanSlug, maskCode(code), result.Token, result.Amount, plan.AmountUSDC)
		_ = s.db.RecordVerifyFailure(ctx, userID)
		_ = s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
			UserID:      userID,
			PlanSlug:    attempt.PlanSlug,
			Status:      attempt.Status,
			ReferenceNo: code,
			Token:       result.Token,
			Amount:      result.Amount,
			ErrorText:   "amount too low",
		})
		return plan, result, ErrAmountTooLow
	}

	applogging.Eventf("[PAYMENT] verify accepted user=%d plan=%s reference=%s token=%s amount=%s status=awaiting_code", userID, attempt.PlanSlug, maskCode(code), result.Token, result.Amount)
	err := s.db.SavePaymentAttempt(ctx, db.PaymentAttempt{
		UserID:      userID,
		PlanSlug:    attempt.PlanSlug,
		Status:      "awaiting_code",
		ReferenceNo: code,
		Token:       result.Token,
		Amount:      result.Amount,
	})
	return plan, result, err
}

func (s *FlowService) cachedVerificationResult(ctx context.Context, code string) (VerifyResult, bool, error) {
	cached, err := s.db.PaymentCodeCache(ctx, code)
	if err != nil {
		return VerifyResult{}, false, nil
	}
	if cached.CodeType != "verification" {
		return VerifyResult{}, false, nil
	}

	result := VerifyResult{Valid: cached.Status == "valid", Token: cached.Token, Amount: cached.Amount}
	switch cached.Status {
	case "invalid_pattern", "example":
		return result, true, ErrInvalidGiftCodePattern
	case "invalid":
		return result, true, ErrInvalidReference
	case "valid":
		return result, true, nil
	default:
		return VerifyResult{}, false, nil
	}
}

func (s *FlowService) cachedRedeemResult(ctx context.Context, code, requiredAmount string) (RedeemOutcome, error) {
	cached, err := s.db.PaymentCodeCache(ctx, code)
	if err != nil {
		return RedeemOutcome{}, nil
	}
	if cached.CodeType != "gift_code" {
		return RedeemOutcome{}, nil
	}

	outcome := RedeemOutcome{Token: cached.Token, Amount: cached.Amount, RequiredAmount: requiredAmount}
	switch cached.Status {
	case "invalid_pattern", "example":
		return outcome, ErrInvalidGiftCodePattern
	case "redeemed", "redeem_failed":
		return outcome, errors.New(cached.ErrorText)
	case "unsupported_token":
		return outcome, ErrUnsupportedToken
	case "amount_too_low":
		return outcome, ErrAmountTooLow
	default:
		return RedeemOutcome{}, nil
	}
}

func (s *FlowService) cacheVerificationResult(ctx context.Context, code, status string, result VerifyResult, errorText string) error {
	if strings.TrimSpace(code) == "" {
		return nil
	}
	return s.db.SavePaymentCodeCache(ctx, db.PaymentCodeCache{
		Code:      code,
		CodeType:  "verification",
		Status:    status,
		Token:     result.Token,
		Amount:    result.Amount,
		ErrorText: errorText,
	})
}

func (s *FlowService) cacheRedeemResult(ctx context.Context, code, status string, result RedeemResult, errorText string) error {
	if strings.TrimSpace(code) == "" {
		return nil
	}
	if errorText == "" && status == "redeemed" {
		errorText = "gift code already redeemed"
	}
	return s.db.SavePaymentCodeCache(ctx, db.PaymentCodeCache{
		Code:      code,
		CodeType:  "gift_code",
		Status:    status,
		Token:     result.Token,
		Amount:    result.Amount,
		ErrorText: errorText,
	})
}

func (s *FlowService) cacheBinanceFailure(ctx context.Context, code, codeType, status string, err error) {
	var apiErr BinanceAPIError
	if !errors.As(err, &apiErr) {
		return
	}
	_ = s.db.SavePaymentCodeCache(ctx, db.PaymentCodeCache{
		Code:      code,
		CodeType:  codeType,
		Status:    status,
		ErrorText: apiErr.Error(),
	})
}

func amountAtLeast(expected, actual string) bool {
	left, err1 := strconv.ParseFloat(expected, 64)
	right, err2 := strconv.ParseFloat(actual, 64)
	if err1 != nil || err2 != nil {
		return strings.TrimSpace(expected) == strings.TrimSpace(actual)
	}
	return right+0.0000001 >= left
}

func (s *FlowService) isAllowedToken(token string) bool {
	return s.allowedTokens[strings.ToUpper(strings.TrimSpace(token))]
}
