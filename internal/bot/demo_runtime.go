package bot

import (
	"context"
	"html"
	"os"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/analytics"
	"wiki-subscription/internal/db"
	"wiki-subscription/internal/payment"
	"wiki-subscription/internal/paymentvideo"
	applogging "wiki-subscription/internal/shared/logging"
	"wiki-subscription/internal/subscription"
	"wiki-subscription/internal/text"
	descriptiontranslation "wiki-subscription/internal/translation"
)

type DemoRuntimeOptions struct {
	BotToken             string
	ChannelID            string
	DatabasePath         string
	Plan1M               string
	Plan3M               string
	Plan6M               string
	PaymentVideoResolver *paymentvideo.Resolver
	PaymentVideoCache    *paymentvideo.FileIDCache
}

const demoDefaultGiftStoreLinks = `https://www.eneba.com/store/binance-gift-cards
https://www.g2a.com/best-deals/binance-gift-cards
https://fleximart.ae/product-category/binance-usdc
https://giftycode.com/product-category/cryptocurrency/binance/
https://baxity.com/store/product-category/prepaid-cards/binance-prepaid-cards/
https://ar-pay.com/en/category/binance
https://arabgiftcard.com/ar/categories/binance`

// NewDemoRuntime runs the normal handlers on an isolated session database with
// simulated payments. It is the only place that enables DemoMode, and it never
// loads real payment credentials.
func NewDemoRuntime(ctx context.Context, options DemoRuntimeOptions) (*App, error) {
	cfg := Config{
		Token: options.BotToken, PrivateChannelID: options.ChannelID, DatabasePath: options.DatabasePath,
		GoogleCloudProject:   os.Getenv("GOOGLE_CLOUD_PROJECT"),
		PlanGiftStoreLinks:   map[string]string{},
		LocalizedPromoVideos: map[string]string{},
		DebugLog:             applogging.DebugEnabled(),
		DemoMode:             true,
	}
	database, err := db.Open(cfg.DatabasePath)
	if err != nil {
		return nil, err
	}
	app, err := newDemoApp(ctx, cfg, options, database)
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	return app, nil
}

func newDemoApp(ctx context.Context, cfg Config, options DemoRuntimeOptions, database *db.DB) (*App, error) {
	if err := loadDemoSettings(ctx, database, &cfg, options); err != nil {
		return nil, err
	}
	if err := payment.SeedBlockedCodes(ctx, database); err != nil {
		return nil, err
	}
	api, err := tgbot.New(cfg.Token)
	if err != nil {
		return nil, err
	}
	links := payment.NewLinkService(cfg.PrivateChannelID)
	plans := subscription.NewCatalogWithAllPayments(cfg.Plan1MUSDC, cfg.Plan3MUSDC, cfg.Plan6MUSDC, "", "", "", cfg.Plan1MUSDT, cfg.Plan3MUSDT, cfg.Plan6MUSDT, cfg.Plan1MStars, cfg.Plan3MStars, cfg.Plan6MStars)
	app := &App{
		cfg:                 cfg,
		db:                  database,
		bot:                 api,
		analytics:           analytics.NewService(database),
		payment:             links,
		plans:               plans,
		flow:                payment.NewFlowService(database, payment.NewBinanceClient("", "", false), links, plans),
		paymentVideos:       options.PaymentVideoResolver,
		paymentVideoFileIDs: options.PaymentVideoCache,
	}
	if app.paymentVideos == nil {
		app.paymentVideos = paymentvideo.New(os.Getenv("PAYMENT_VIDEOS_DIR"))
	}
	if app.paymentVideoFileIDs == nil {
		app.paymentVideoFileIDs = paymentvideo.NewFileIDCache()
	}
	if strings.TrimSpace(cfg.GoogleCloudProject) != "" {
		translator, translationErr := descriptiontranslation.NewGoogleService(ctx, cfg.GoogleCloudProject)
		if translationErr != nil {
			applogging.Eventf("[TRANSLATION] client_unavailable error=%v", translationErr)
		} else {
			app.translator = translator
		}
	}
	if err := app.migrateLocalizedDescriptions(ctx); err != nil {
		applogging.Eventf("[TRANSLATION] startup_migration_incomplete error=%v", err)
	}
	return app, nil
}

// loadDemoSettings reads the settings copied from the demo template and fills
// in the demo defaults for those that are not set.
func loadDemoSettings(ctx context.Context, database *db.DB, cfg *Config, options DemoRuntimeOptions) error {
	if err := loadRuntimeSettings(ctx, database, cfg); err != nil {
		return err
	}
	for price, fallback := range map[*string]string{
		&cfg.Plan1MUSDC: options.Plan1M, &cfg.Plan3MUSDC: options.Plan3M, &cfg.Plan6MUSDC: options.Plan6M,
		&cfg.Plan1MUSDT: options.Plan1M, &cfg.Plan3MUSDT: options.Plan3M, &cfg.Plan6MUSDT: options.Plan6M,
		&cfg.Plan1MStars: options.Plan1M, &cfg.Plan3MStars: options.Plan3M, &cfg.Plan6MStars: options.Plan6M,
	} {
		*price = defaultString(*price, fallback)
	}
	var err error
	if cfg.GiftStoreLink, err = database.Setting(ctx, "gift_store_link", demoDefaultGiftStoreLinks); err != nil {
		return err
	}
	for _, slug := range []string{"1m", "3m", "6m"} {
		if cfg.PlanGiftStoreLinks[slug], err = database.Setting(ctx, planSettingKey(slug, "gift_store_link"), cfg.GiftStoreLink); err != nil {
			return err
		}
	}
	for _, lang := range text.SupportedLanguageCodes() {
		if cfg.LocalizedPromoVideos[lang], err = database.Setting(ctx, "promotional_video:"+lang, ""); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) HandleDemoUpdate(ctx context.Context, update *models.Update) {
	if update.ChatJoinRequest != nil {
		a.handleChatJoinRequest(ctx, update.ChatJoinRequest)
		return
	}
	if update.PreCheckoutQuery != nil {
		a.handleStarsPreCheckout(ctx, a.bot, update)
		return
	}
	if update.Message != nil {
		a.handleMessage(ctx, a.bot, update)
		return
	}
	if update.CallbackQuery == nil {
		return
	}
	switch {
	case strings.HasPrefix(update.CallbackQuery.Data, "plan:"):
		a.handlePlan(ctx, a.bot, update)
	case strings.HasPrefix(update.CallbackQuery.Data, "admin:"):
		a.handleAdminCallback(ctx, a.bot, update)
	case strings.HasPrefix(update.CallbackQuery.Data, "menu:"):
		a.handleMenuCallback(ctx, a.bot, update)
	case strings.HasPrefix(update.CallbackQuery.Data, "payment:"):
		a.handlePaymentCallback(ctx, a.bot, update)
	}
}

func (a *App) CloseDemoRuntime() error {
	if a.translator != nil {
		_ = a.translator.Close()
	}
	return a.db.Close()
}

func (a *App) ExpireDemoAccess(ctx context.Context, userID int64) {
	if a.demoInvite != "" {
		_, _ = a.bot.RevokeChatInviteLink(ctx, &tgbot.RevokeChatInviteLinkParams{ChatID: a.cfg.PrivateChannelID, InviteLink: a.demoInvite})
	}
	_, _ = a.bot.BanChatMember(ctx, &tgbot.BanChatMemberParams{ChatID: a.cfg.PrivateChannelID, UserID: userID, RevokeMessages: false})
	_, _ = a.bot.UnbanChatMember(ctx, &tgbot.UnbanChatMemberParams{ChatID: a.cfg.PrivateChannelID, UserID: userID, OnlyIfBanned: true})
	_ = a.db.MarkSubscriptionExpired(ctx, userID)
}

// promoVideo returns the promotional video for lang. Only the demo has one per
// language; the real bot always uses PromoVideoFileID.
func (a *App) promoVideo(lang string) string {
	for _, candidate := range []string{lang, "en"} {
		if value := strings.TrimSpace(a.cfg.LocalizedPromoVideos[candidate]); value != "" {
			return value
		}
	}
	return a.cfg.PromoVideoFileID
}

func (a *App) setDemoPromoVideo(ctx context.Context, fileID string) error {
	for _, lang := range text.SupportedLanguageCodes() {
		if err := a.db.SetSetting(ctx, "promotional_video:"+lang, fileID); err != nil {
			return err
		}
		a.cfg.LocalizedPromoVideos[lang] = fileID
	}
	return nil
}

func (a *App) sendDemoVerificationHelp(ctx context.Context, chatID int64, lang string, markup models.ReplyMarkup) {
	value := html.EscapeString(text.Message(lang, text.MessageDemoSendReferenceFirst)) + "\n\n" + demoGiftCardInstructions(lang)
	imageFileID := strings.TrimSpace(a.cfg.VerificationImageID)
	if imageFileID == "" {
		a.sendHTMLText(ctx, chatID, value, markup)
		return
	}
	_, err := a.bot.SendPhoto(ctx, &tgbot.SendPhotoParams{
		ChatID:      chatID,
		Photo:       &models.InputFileString{Data: imageFileID},
		Caption:     value,
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: markup,
	})
	a.logTelegram("SendPhoto(demo_verification)", chatID, 0, value, markup, err)
}
