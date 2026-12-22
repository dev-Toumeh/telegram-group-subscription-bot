package payment

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"

	"wiki-subscription/internal/db"
	"wiki-subscription/internal/subscription"
)

type mockBinance struct {
	verifyResult VerifyResult
	verifyErr    error
	redeemResult RedeemResult
	redeemErr    error
}

func (m mockBinance) Verify(ctx context.Context, referenceNo string) (VerifyResult, error) {
	return m.verifyResult, m.verifyErr
}

func (m mockBinance) Redeem(ctx context.Context, code, externalUID string) (RedeemResult, error) {
	return m.redeemResult, m.redeemErr
}

type mockLinkService struct {
	link string
	err  error
}

type trackingLinkService struct {
	link         string
	generatedFor []int64
	revoked      []string
}

func (m *trackingLinkService) SubscriberLink(_ context.Context, _ *tgbot.Bot, userID int64) (string, error) {
	m.generatedFor = append(m.generatedFor, userID)
	return m.link, nil
}

func (m *trackingLinkService) RevokeLink(_ context.Context, _ *tgbot.Bot, inviteLink string) error {
	m.revoked = append(m.revoked, inviteLink)
	return nil
}

func (m mockLinkService) SubscriberLink(ctx context.Context, _ *tgbot.Bot, _ int64) (string, error) {
	return m.link, m.err
}

func (m mockLinkService) RevokeLink(context.Context, *tgbot.Bot, string) error {
	return nil
}

func TestExternalPaymentRevokesOldInviteAndStoresUserBoundInvite(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	oldLink := "https://t.me/+old"
	newLink := "https://t.me/+new"
	if err := database.SaveRecoveryInvite(ctx, oldLink, 2001, "1m", time.Now().UTC().AddDate(0, 1, 0)); err != nil {
		t.Fatal(err)
	}
	links := &trackingLinkService{link: newLink}
	flow := NewFlowService(database, mockBinance{}, links, subscription.NewCatalog("25", "40", "50"))

	outcome, err := flow.ConfirmExternalPayment(ctx, 2001, "1m", "payment-reference", "XTR", "2000", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if outcome.InviteLink != newLink {
		t.Fatalf("invite link = %q, want %q", outcome.InviteLink, newLink)
	}
	if len(links.generatedFor) != 1 || links.generatedFor[0] != 2001 {
		t.Fatalf("generated for = %v, want [2001]", links.generatedFor)
	}
	if len(links.revoked) != 1 || links.revoked[0] != oldLink {
		t.Fatalf("revoked links = %v, want [%s]", links.revoked, oldLink)
	}
	oldInvite, ok, err := database.RecoveryInvite(ctx, oldLink)
	if err != nil || !ok || oldInvite.UsedAt == "" {
		t.Fatalf("old invite after replacement = %+v, ok=%v, err=%v", oldInvite, ok, err)
	}
	newInvite, ok, err := database.RecoveryInvite(ctx, newLink)
	if err != nil || !ok {
		t.Fatalf("new invite lookup: ok=%v err=%v", ok, err)
	}
	if newInvite.UserID != 2001 || newInvite.UsedAt != "" {
		t.Fatalf("new invite = %+v", newInvite)
	}
}

func TestExternalPaymentKeepsRemainingSubscriptionTime(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	current := time.Now().UTC().Truncate(time.Second).AddDate(0, 0, 10)
	if err := database.UpsertSubscription(ctx, 2001, "1m", time.Now().UTC(), current); err != nil {
		t.Fatal(err)
	}
	plans := subscription.NewCatalogWithAllPayments("10", "20", "30", "", "", "", "", "", "", "", "", "")
	flow := NewFlowService(database, mockBinance{}, &trackingLinkService{link: "https://t.me/+renewed"}, plans)
	outcome, err := flow.ConfirmExternalPayment(ctx, 2001, "1m", "renewal", "USDT", "10", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := current.AddDate(0, 1, 0); !outcome.ExpiresAt.Equal(want) {
		t.Fatalf("expiry = %s, want %s", outcome.ExpiresAt, want)
	}
}

type trackingBinance struct {
	verifyCalls  int
	redeemCalls  int
	verifyResult VerifyResult
	verifyErr    error
	redeemResult RedeemResult
	redeemErr    error
}

func (m *trackingBinance) Verify(ctx context.Context, referenceNo string) (VerifyResult, error) {
	m.verifyCalls++
	return m.verifyResult, m.verifyErr
}

func (m *trackingBinance) Redeem(ctx context.Context, code, externalUID string) (RedeemResult, error) {
	m.redeemCalls++
	return m.redeemResult, m.redeemErr
}

func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "bot.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestFlowStartStoresAwaitingReference(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	flow := NewFlowService(
		database,
		mockBinance{},
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	plan, err := flow.Start(ctx, 1001, "1m")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if plan.AmountUSDC != "25" {
		t.Fatalf("plan amount = %q, want 25", plan.AmountUSDC)
	}

	attempt, err := flow.Attempt(ctx, 1001)
	if err != nil {
		t.Fatalf("Attempt() error = %v", err)
	}
	if attempt.Status != "awaiting_reference" {
		t.Fatalf("attempt status = %q, want awaiting_reference", attempt.Status)
	}
}

func TestHandleReferenceMovesToAwaitingCode(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	flow := NewFlowService(
		database,
		mockBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"}},
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1002, "1m"); err != nil {
		t.Fatal(err)
	}
	_, result, err := flow.HandleReference(ctx, 1002, "0033000118882638")
	if err != nil {
		t.Fatalf("HandleReference() error = %v", err)
	}
	if result.Token != "USDC" || result.Amount != "25" {
		t.Fatalf("verify result = %+v", result)
	}

	attempt, err := flow.Attempt(ctx, 1002)
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Status != "awaiting_code" {
		t.Fatalf("attempt status = %q, want awaiting_code", attempt.Status)
	}
}

func TestEnableCodeEntryFromReferenceMovesToAwaitingCode(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	flow := NewFlowService(
		database,
		mockBinance{},
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1013, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1013); err != nil {
		t.Fatalf("EnableCodeEntryFromReference() error = %v", err)
	}

	attempt, err := flow.Attempt(ctx, 1013)
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Status != "awaiting_code" {
		t.Fatalf("attempt status = %q, want awaiting_code", attempt.Status)
	}
}

func TestDirectGiftCodeFromReferenceCanRedeem(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		redeemResult: RedeemResult{ReferenceNo: "0033000118882638", Token: "USDC", Amount: "25"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1014, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1014); err != nil {
		t.Fatal(err)
	}
	outcome, err := flow.HandleCode(ctx, 1014, "J4B4OG464ER8ARCJ", nil)
	if err != nil {
		t.Fatalf("HandleCode() error = %v", err)
	}
	if outcome.InviteLink != "https://t.me/+test" {
		t.Fatalf("invite link = %q, want test link", outcome.InviteLink)
	}
	if binance.redeemCalls != 1 {
		t.Fatalf("redeem calls = %d, want 1", binance.redeemCalls)
	}
	if binance.verifyCalls != 0 {
		t.Fatalf("verify calls = %d, want 0", binance.verifyCalls)
	}
	revenue, err := database.RevenueStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if revenue.PaymentCount != 1 {
		t.Fatalf("payment count = %d, want 1", revenue.PaymentCount)
	}
}

func TestHandleCodeRejectsRedeemedUnsupportedTokenWithoutPaymentOrSubscription(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		redeemResult: RedeemResult{ReferenceNo: "0033000118882638", Token: "USDT", Amount: "25"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1018, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1018); err != nil {
		t.Fatal(err)
	}
	outcome, err := flow.HandleCode(ctx, 1018, "A1B2C3D4E5F6G7H8", nil)
	if !errors.Is(err, ErrUnsupportedToken) {
		t.Fatalf("HandleCode() error = %v, want ErrUnsupportedToken", err)
	}
	if outcome.Token != "USDT" {
		t.Fatalf("outcome token = %q, want USDT", outcome.Token)
	}
	revenue, err := database.RevenueStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if revenue.PaymentCount != 0 {
		t.Fatalf("payment count = %d, want 0", revenue.PaymentCount)
	}
	active, expired, err := database.SubscriptionStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if active != 0 || expired != 0 {
		t.Fatalf("subscription stats = active %d expired %d, want 0/0", active, expired)
	}
	attempt, err := flow.Attempt(ctx, 1018)
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Status != "awaiting_code" || attempt.Token != "USDT" || attempt.Amount != "25" {
		t.Fatalf("attempt after unsupported token = %+v", attempt)
	}
}

func TestHandleCodeRejectsRedeemedLowAmountWithoutPaymentOrSubscription(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		redeemResult: RedeemResult{ReferenceNo: "0033000118882638", Token: "USDC", Amount: "20"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1019, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1019); err != nil {
		t.Fatal(err)
	}
	outcome, err := flow.HandleCode(ctx, 1019, "A1B2C3D4E5F6G7H8", nil)
	if !errors.Is(err, ErrAmountTooLow) {
		t.Fatalf("HandleCode() error = %v, want ErrAmountTooLow", err)
	}
	if outcome.Amount != "20" || outcome.RequiredAmount != "25" {
		t.Fatalf("outcome amount = %q required = %q, want 20/25", outcome.Amount, outcome.RequiredAmount)
	}
	revenue, err := database.RevenueStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if revenue.PaymentCount != 0 {
		t.Fatalf("payment count = %d, want 0", revenue.PaymentCount)
	}
	active, expired, err := database.SubscriptionStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if active != 0 || expired != 0 {
		t.Fatalf("subscription stats = active %d expired %d, want 0/0", active, expired)
	}
}

func TestHandleCodeKeepsPaymentWhenInviteLinkFails(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		redeemResult: RedeemResult{ReferenceNo: "0033000118882638", Token: "USDC", Amount: "25"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{err: errors.New("telegram link failed")},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1020, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1020); err != nil {
		t.Fatal(err)
	}
	outcome, err := flow.HandleCode(ctx, 1020, "A1B2C3D4E5F6G7H8", nil)
	if !errors.Is(err, ErrInviteLink) {
		t.Fatalf("HandleCode() error = %v, want ErrInviteLink", err)
	}
	if outcome.ExpiresAt.IsZero() {
		t.Fatalf("ExpiresAt should be set when payment is already confirmed")
	}
	revenue, err := database.RevenueStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if revenue.PaymentCount != 1 {
		t.Fatalf("payment count = %d, want 1", revenue.PaymentCount)
	}
	active, expired, err := database.SubscriptionStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if active != 1 || expired != 0 {
		t.Fatalf("subscription stats = active %d expired %d, want 1/0", active, expired)
	}
	if _, err := flow.Attempt(ctx, 1020); err == nil {
		t.Fatal("payment attempt still exists after confirmed payment with invite failure")
	}
}

func TestHandleReferenceRejectsAmountMismatch(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	flow := NewFlowService(
		database,
		mockBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "20"}},
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1004, "1m"); err != nil {
		t.Fatal(err)
	}
	_, _, err := flow.HandleReference(ctx, 1004, "0033000118882638")
	if !errors.Is(err, ErrAmountTooLow) {
		t.Fatalf("HandleReference() error = %v, want ErrAmountTooLow", err)
	}

	attempt, err := flow.Attempt(ctx, 1004)
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Status != "awaiting_reference" {
		t.Fatalf("attempt status = %q, want awaiting_reference", attempt.Status)
	}
}

func TestHandleReferenceAcceptsHigherAmount(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	flow := NewFlowService(
		database,
		mockBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "30"}},
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1007, "1m"); err != nil {
		t.Fatal(err)
	}
	_, result, err := flow.HandleReference(ctx, 1007, "0033000118882638")
	if err != nil {
		t.Fatalf("HandleReference() error = %v", err)
	}
	if result.Amount != "30" {
		t.Fatalf("amount = %q, want 30", result.Amount)
	}
}

func TestHandleVerificationCodeVerifiesNumericCodeAndKeepsAwaitingGiftCode(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1008, "1m"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := flow.HandleReference(ctx, 1008, "0033000118882638"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := flow.HandleVerificationCode(ctx, 1008, "1234567890123456"); err != nil {
		t.Fatalf("HandleVerificationCode() error = %v", err)
	}
	if binance.verifyCalls != 2 {
		t.Fatalf("verify calls = %d, want 2", binance.verifyCalls)
	}
	attempt, err := flow.Attempt(ctx, 1008)
	if err != nil {
		t.Fatal(err)
	}
	if attempt.Status != "awaiting_code" {
		t.Fatalf("attempt status = %q, want awaiting_code", attempt.Status)
	}
}

func TestHandleVerificationCodeRejectsUnsupportedToken(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1009, "1m"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := flow.HandleReference(ctx, 1009, "0033000118882638"); err != nil {
		t.Fatal(err)
	}
	binance.verifyResult = VerifyResult{Valid: true, Token: "USDT", Amount: "25"}
	_, result, err := flow.HandleVerificationCode(ctx, 1009, "1234567890123456")
	if !errors.Is(err, ErrUnsupportedToken) {
		t.Fatalf("HandleVerificationCode() error = %v, want ErrUnsupportedToken", err)
	}
	if result.Token != "USDT" {
		t.Fatalf("token = %q, want USDT", result.Token)
	}
}

func TestHandleVerificationCodeRejectsLowAmount(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1010, "1m"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := flow.HandleReference(ctx, 1010, "0033000118882638"); err != nil {
		t.Fatal(err)
	}
	binance.verifyResult = VerifyResult{Valid: true, Token: "USDC", Amount: "20"}
	_, result, err := flow.HandleVerificationCode(ctx, 1010, "1234567890123456")
	if !errors.Is(err, ErrAmountTooLow) {
		t.Fatalf("HandleVerificationCode() error = %v, want ErrAmountTooLow", err)
	}
	if result.Amount != "20" {
		t.Fatalf("amount = %q, want 20", result.Amount)
	}
}

func TestValidateGiftCodeNormalizesSpacesAndHyphens(t *testing.T) {
	got, err := ValidateGiftCode(" J4B4-OG46 4ER8-ARCJ ")
	if err != nil {
		t.Fatalf("ValidateGiftCode() error = %v", err)
	}
	if got != "J4B4OG464ER8ARCJ" {
		t.Fatalf("normalized code = %q, want J4B4OG464ER8ARCJ", got)
	}
}

func TestValidateGiftCodeRejectsSentencesAndShortValues(t *testing.T) {
	for _, value := range []string{"ABCDEFGH", "ABCDEFGHIJKLMNOP", "1234567890123456", "hello world, this is a code", "https://example.com/code"} {
		if _, err := ValidateGiftCode(value); err == nil {
			t.Fatalf("ValidateGiftCode(%q) error = nil, want invalid pattern", value)
		}
	}
}

func TestSampleGiftAndVerificationCodesAreClassifiedLocally(t *testing.T) {
	giftCode := "J4B4OG464ER8ARCJ"
	verificationCode := "0033000118882638"

	normalizedGiftCode, err := ValidateGiftCode(giftCode)
	if err != nil {
		t.Fatalf("ValidateGiftCode(giftCode) error = %v", err)
	}
	if normalizedGiftCode != giftCode {
		t.Fatalf("normalized gift code = %q, want %q", normalizedGiftCode, giftCode)
	}
	if IsNumericVerificationCode(giftCode) {
		t.Fatalf("gift code was classified as numeric verification code")
	}

	normalizedVerificationCode, err := ValidateVerificationCode(verificationCode)
	if err != nil {
		t.Fatalf("ValidateVerificationCode(verificationCode) error = %v", err)
	}
	if normalizedVerificationCode != verificationCode {
		t.Fatalf("normalized verification code = %q, want %q", normalizedVerificationCode, verificationCode)
	}
	if !IsNumericVerificationCode(verificationCode) {
		t.Fatalf("verification code was not classified as numeric verification code")
	}
}

func TestHandleReferenceRejectsInvalidPatternWithoutCallingBinance(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1005, "1m"); err != nil {
		t.Fatal(err)
	}
	_, _, err := flow.HandleReference(ctx, 1005, "bad link https://example.com")
	if !errors.Is(err, ErrInvalidGiftCodePattern) {
		t.Fatalf("HandleReference() error = %v, want ErrInvalidGiftCodePattern", err)
	}
	if binance.verifyCalls != 0 {
		t.Fatalf("verify calls = %d, want 0", binance.verifyCalls)
	}
}

func TestHandleReferenceStopsAfterTwoFailedVerifyCalls(t *testing.T) {
	if !localAttemptLimitsEnabled {
		t.Skip("local attempt limits are disabled for live testing")
	}
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyResult: VerifyResult{Valid: false}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1011, "1m"); err != nil {
		t.Fatal(err)
	}
	codes := []string{"0033000118882638", "1234567890123456"}
	for i, code := range codes {
		_, _, err := flow.HandleReference(ctx, 1011, code)
		if !errors.Is(err, ErrInvalidReference) {
			t.Fatalf("attempt %d error = %v, want ErrInvalidReference", i+1, err)
		}
	}
	_, _, err := flow.HandleReference(ctx, 1011, "0000000011111111")
	if !errors.Is(err, ErrVerifyLimitHit) {
		t.Fatalf("third attempt error = %v, want ErrVerifyLimitHit", err)
	}
	if binance.verifyCalls != 2 {
		t.Fatalf("verify calls = %d, want 2", binance.verifyCalls)
	}
}

func TestHandleReferenceUsesCachedInvalidVerificationWithoutCallingBinanceAgain(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyResult: VerifyResult{Valid: false}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1021, "1m"); err != nil {
		t.Fatal(err)
	}
	_, _, err := flow.HandleReference(ctx, 1021, "0033000118882638")
	if !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("first HandleReference() error = %v, want ErrInvalidReference", err)
	}
	_, _, err = flow.HandleReference(ctx, 1021, "0033000118882638")
	if !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("second HandleReference() error = %v, want ErrInvalidReference", err)
	}
	if binance.verifyCalls != 1 {
		t.Fatalf("verify calls = %d, want 1", binance.verifyCalls)
	}
}

func TestHandleReferenceUsesCachedBinanceVerificationFailureWithoutCallingBinanceAgain(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyErr: BinanceAPIError{Code: "BAD_CODE", Message: "bad verification code"}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1022, "1m"); err != nil {
		t.Fatal(err)
	}
	_, _, err := flow.HandleReference(ctx, 1022, "0033000118882638")
	if err == nil {
		t.Fatal("first HandleReference() error = nil, want Binance API error")
	}
	_, _, err = flow.HandleReference(ctx, 1022, "0033000118882638")
	if !errors.Is(err, ErrInvalidReference) {
		t.Fatalf("second HandleReference() error = %v, want ErrInvalidReference from cache", err)
	}
	if binance.verifyCalls != 1 {
		t.Fatalf("verify calls = %d, want 1", binance.verifyCalls)
	}
}

func TestHandleReferenceCachesValidVerificationMetadataAndRechecksPlanAmount(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1025, "3m"); err != nil {
		t.Fatal(err)
	}
	_, result, err := flow.HandleReference(ctx, 1025, "0033000118882638")
	if !errors.Is(err, ErrAmountTooLow) {
		t.Fatalf("3m HandleReference() error = %v, want ErrAmountTooLow", err)
	}
	if result.Amount != "25" {
		t.Fatalf("cached amount source result = %q, want 25", result.Amount)
	}

	if _, err := flow.Start(ctx, 1025, "1m"); err != nil {
		t.Fatal(err)
	}
	_, result, err = flow.HandleReference(ctx, 1025, "0033000118882638")
	if err != nil {
		t.Fatalf("1m HandleReference() error = %v", err)
	}
	if result.Amount != "25" || result.Token != "USDC" {
		t.Fatalf("cached result = %+v, want USDC 25", result)
	}
	if binance.verifyCalls != 1 {
		t.Fatalf("verify calls = %d, want 1", binance.verifyCalls)
	}
}

func TestHandleVerificationCodeStopsAfterTwoFailedVerifyCalls(t *testing.T) {
	if !localAttemptLimitsEnabled {
		t.Skip("local attempt limits are disabled for live testing")
	}
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"}}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1012, "1m"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := flow.HandleReference(ctx, 1012, "0033000118882638"); err != nil {
		t.Fatal(err)
	}
	binance.verifyResult = VerifyResult{Valid: false}
	codes := []string{"1234567890123456", "0000000011111111"}
	for i, code := range codes {
		_, _, err := flow.HandleVerificationCode(ctx, 1012, code)
		if !errors.Is(err, ErrInvalidReference) {
			t.Fatalf("attempt %d error = %v, want ErrInvalidReference", i+1, err)
		}
	}
	_, _, err := flow.HandleVerificationCode(ctx, 1012, "9999888877776666")
	if !errors.Is(err, ErrVerifyLimitHit) {
		t.Fatalf("third attempt error = %v, want ErrVerifyLimitHit", err)
	}
	if binance.verifyCalls != 3 {
		t.Fatalf("verify calls = %d, want 3", binance.verifyCalls)
	}
}

func TestHandleCodeRejectsInvalidPatternWithoutCallingRedeem(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"},
		redeemResult: RedeemResult{ReferenceNo: "0033000118882638", Token: "USDC", Amount: "25"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1006, "1m"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := flow.HandleReference(ctx, 1006, "0033000118882638"); err != nil {
		t.Fatal(err)
	}
	_, err := flow.HandleCode(ctx, 1006, "not a valid code !!!", nil)
	if !errors.Is(err, ErrInvalidGiftCodePattern) {
		t.Fatalf("HandleCode() error = %v, want ErrInvalidGiftCodePattern", err)
	}
	if binance.redeemCalls != 0 {
		t.Fatalf("redeem calls = %d, want 0", binance.redeemCalls)
	}
}

func TestHandleCodeRejectsShortGiftCodeWithoutCallingRedeem(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		verifyResult: VerifyResult{Valid: true, Token: "USDC", Amount: "25"},
		redeemResult: RedeemResult{ReferenceNo: "0033000118882638", Token: "USDC", Amount: "25"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1015, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1015); err != nil {
		t.Fatal(err)
	}
	_, err := flow.HandleCode(ctx, 1015, "A1B2C3D4E5F6G", nil)
	if !errors.Is(err, ErrInvalidGiftCodePattern) {
		t.Fatalf("HandleCode() error = %v, want ErrInvalidGiftCodePattern", err)
	}
	if binance.redeemCalls != 0 {
		t.Fatalf("redeem calls = %d, want 0", binance.redeemCalls)
	}
}

func TestHandleCodeStopsAfterTenInvalidLocalInputs(t *testing.T) {
	if !localAttemptLimitsEnabled {
		t.Skip("local attempt limits are disabled for live testing")
	}
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1016, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1016); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		_, err := flow.HandleCode(ctx, 1016, "short", nil)
		if !errors.Is(err, ErrInvalidGiftCodePattern) {
			t.Fatalf("attempt %d error = %v, want ErrInvalidGiftCodePattern", i+1, err)
		}
	}
	_, err := flow.HandleCode(ctx, 1016, "short", nil)
	if !errors.Is(err, ErrInvalidLimitHit) {
		t.Fatalf("attempt 11 error = %v, want ErrInvalidLimitHit", err)
	}
	if binance.redeemCalls != 0 {
		t.Fatalf("redeem calls = %d, want 0", binance.redeemCalls)
	}
}

func TestHandleCodeStopsAfterTwoRedeemFailures(t *testing.T) {
	if !localAttemptLimitsEnabled {
		t.Skip("local attempt limits are disabled for live testing")
	}
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{redeemErr: errors.New("redeem failed")}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1017, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1017); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		_, err := flow.HandleCode(ctx, 1017, "A1B2C3D4E5F6G7H8", nil)
		if err == nil || errors.Is(err, ErrRedeemLimitHit) {
			t.Fatalf("attempt %d error = %v, want redeem failure before limit", i+1, err)
		}
	}
	_, err := flow.HandleCode(ctx, 1017, "Z9Y8X7W6V5U4T3S2", nil)
	if !errors.Is(err, ErrRedeemLimitHit) {
		t.Fatalf("attempt 3 error = %v, want ErrRedeemLimitHit", err)
	}
	if binance.redeemCalls != 2 {
		t.Fatalf("redeem calls = %d, want 2", binance.redeemCalls)
	}
}

func TestHandleCodeCachesRedeemedGiftCodeWithoutCallingBinanceAgain(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		redeemResult: RedeemResult{ReferenceNo: "0033000118882638", Token: "USDC", Amount: "25"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1023, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1023); err != nil {
		t.Fatal(err)
	}
	if _, err := flow.HandleCode(ctx, 1023, "A1B2C3D4E5F6G7H8", nil); err != nil {
		t.Fatalf("first HandleCode() error = %v", err)
	}

	if _, err := flow.Start(ctx, 1023, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1023); err != nil {
		t.Fatal(err)
	}
	_, err := flow.HandleCode(ctx, 1023, "A1B2C3D4E5F6G7H8", nil)
	if err == nil {
		t.Fatal("second HandleCode() error = nil, want cached redeemed failure")
	}
	if binance.redeemCalls != 1 {
		t.Fatalf("redeem calls = %d, want 1", binance.redeemCalls)
	}
}

func TestHandleCodeCachesBinanceRedeemFailureWithoutCallingBinanceAgain(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{
		redeemErr: BinanceAPIError{Code: "USED", Message: "gift code already used"},
	}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1024, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1024); err != nil {
		t.Fatal(err)
	}
	if _, err := flow.HandleCode(ctx, 1024, "Z9Y8X7W6V5U4T3S2", nil); err == nil {
		t.Fatal("first HandleCode() error = nil, want Binance API error")
	}
	if _, err := flow.HandleCode(ctx, 1024, "Z9Y8X7W6V5U4T3S2", nil); err == nil {
		t.Fatal("second HandleCode() error = nil, want cached redeem failure")
	}
	if binance.redeemCalls != 1 {
		t.Fatalf("redeem calls = %d, want 1", binance.redeemCalls)
	}
}

func TestHandleCodeCachesLocalInvalidPatternWithoutCallingRedeemAgain(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	binance := &trackingBinance{}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1026, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1026); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := flow.HandleCode(ctx, 1026, "A1B2C3D4E5F6G", nil); !errors.Is(err, ErrInvalidGiftCodePattern) {
			t.Fatalf("attempt %d HandleCode() error = %v, want ErrInvalidGiftCodePattern", i+1, err)
		}
	}
	if binance.redeemCalls != 0 {
		t.Fatalf("redeem calls = %d, want 0", binance.redeemCalls)
	}
	cached, err := database.PaymentCodeCache(ctx, "A1B2C3D4E5F6G")
	if err != nil {
		t.Fatalf("PaymentCodeCache() error = %v", err)
	}
	if cached.CodeType != "gift_code" || cached.Status != "invalid_pattern" {
		t.Fatalf("cached code = (%q, %q), want (gift_code, invalid_pattern)", cached.CodeType, cached.Status)
	}
}

func TestSeedBlockedCodesBlocksPublicGiftCodeExample(t *testing.T) {
	ctx := context.Background()
	database := openTestDB(t)
	if err := SeedBlockedCodes(ctx, database); err != nil {
		t.Fatal(err)
	}
	binance := &trackingBinance{}
	flow := NewFlowService(
		database,
		binance,
		mockLinkService{link: "https://t.me/+test"},
		subscription.NewCatalog("25", "40", "50"),
	)

	if _, err := flow.Start(ctx, 1027, "1m"); err != nil {
		t.Fatal(err)
	}
	if err := flow.EnableCodeEntryFromReference(ctx, 1027); err != nil {
		t.Fatal(err)
	}
	if _, err := flow.HandleCode(ctx, 1027, "A1BC23D4EFG78H56", nil); !errors.Is(err, ErrInvalidGiftCodePattern) {
		t.Fatalf("HandleCode() error = %v, want ErrInvalidGiftCodePattern", err)
	}
	if binance.redeemCalls != 0 {
		t.Fatalf("redeem calls = %d, want 0", binance.redeemCalls)
	}
}
