package bot

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"

	"wiki-subscription/internal/analytics"
	"wiki-subscription/internal/db"
	"wiki-subscription/internal/payment"
	"wiki-subscription/internal/paymentvideo"
	"wiki-subscription/internal/subscription"
	"wiki-subscription/internal/text"
	descriptiontranslation "wiki-subscription/internal/translation"
)

type Config struct {
	Token                string
	PrivateChannelID     string
	OwnerID              int64
	DefaultLanguage      string
	DatabasePath         string
	BinanceAPIKey        string
	BinanceAPISecret     string
	Plan1MUSDC           string
	Plan3MUSDC           string
	Plan6MUSDC           string
	Plan1MTON            string
	Plan3MTON            string
	Plan6MTON            string
	Plan1MUSDT           string
	Plan3MUSDT           string
	Plan6MUSDT           string
	Plan1MStars          string
	Plan3MStars          string
	Plan6MStars          string
	TONReceiveAddress    string
	TONAPIKey            string
	TONAPIBaseURL        string
	GiftStoreLink        string
	PlanGiftStoreLinks   map[string]string
	PromoVideoFileID     string
	LocalizedPromoVideos map[string]string
	VerificationImageID  string
	GiftCodeImageID      string
	GoogleCloudProject   string
	DebugLog             bool
	DevEnableTON         bool
	DemoMode             bool
	DemoExpiresAt        time.Time
}

type DemoRuntimeOptions struct {
	BotToken             string
	ChannelID            string
	DatabasePath         string
	SessionExpires       time.Time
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

type App struct {
	cfg                 Config
	db                  *db.DB
	bot                 *tgbot.Bot
	analytics           *analytics.Service
	payment             *payment.LinkService
	flow                *payment.FlowService
	plans               *subscription.Catalog
	ton                 *payment.TONClient
	demoInvite          string
	translator          descriptiontranslation.Service
	paymentVideos       *paymentvideo.Resolver
	paymentVideoFileIDs *paymentvideo.FileIDCache
}

func NewApp(ctx context.Context) (*App, error) {
	_ = godotenv.Load(".env")

	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	configureLogging(cfg.DebugLog)

	database, err := db.Open(cfg.DatabasePath)
	if err != nil {
		return nil, err
	}

	if err := loadRuntimeSettings(ctx, database, &cfg); err != nil {
		return nil, err
	}
	if err := payment.SeedBlockedCodes(ctx, database); err != nil {
		return nil, err
	}

	app := &App{
		cfg:                 cfg,
		db:                  database,
		analytics:           analytics.NewService(database),
		payment:             payment.NewLinkService(cfg.PrivateChannelID),
		ton:                 payment.NewTONClient(cfg.TONAPIBaseURL, cfg.TONAPIKey),
		paymentVideos:       paymentvideo.New(os.Getenv("PAYMENT_VIDEOS_DIR")),
		paymentVideoFileIDs: paymentvideo.NewFileIDCache(),
	}
	if strings.TrimSpace(cfg.GoogleCloudProject) != "" {
		translator, translationErr := descriptiontranslation.NewGoogleService(ctx, cfg.GoogleCloudProject)
		if translationErr != nil {
			log.Printf("[TRANSLATION] client_unavailable error=%v", translationErr)
		} else {
			app.translator = translator
		}
	} else {
		log.Printf("[TRANSLATION] disabled reason=GOOGLE_CLOUD_PROJECT_missing")
	}
	plans := subscription.NewCatalogWithAllPayments(cfg.Plan1MUSDC, cfg.Plan3MUSDC, cfg.Plan6MUSDC, cfg.Plan1MTON, cfg.Plan3MTON, cfg.Plan6MTON, cfg.Plan1MUSDT, cfg.Plan3MUSDT, cfg.Plan6MUSDT, cfg.Plan1MStars, cfg.Plan3MStars, cfg.Plan6MStars)
	app.plans = plans
	binance := payment.NewBinanceClient(cfg.BinanceAPIKey, cfg.BinanceAPISecret, cfg.DebugLog)
	app.flow = payment.NewFlowService(database, binance, app.payment, plans)
	if err := app.migrateLocalizedDescriptions(ctx); err != nil {
		log.Printf("[TRANSLATION] startup_migration_incomplete error=%v", err)
	}

	opts := []tgbot.Option{
		tgbot.WithAllowedUpdates(tgbot.AllowedUpdates{"message", "callback_query", "pre_checkout_query", "my_chat_member", "chat_member", "chat_join_request"}),
		tgbot.WithDefaultHandler(app.handleMessage),
		tgbot.WithCallbackQueryDataHandler("plan:", tgbot.MatchTypePrefix, app.handlePlan),
		tgbot.WithCallbackQueryDataHandler("admin:", tgbot.MatchTypePrefix, app.handleAdminCallback),
		tgbot.WithCallbackQueryDataHandler("menu:", tgbot.MatchTypePrefix, app.handleMenuCallback),
		tgbot.WithCallbackQueryDataHandler("payment:", tgbot.MatchTypePrefix, app.handlePaymentCallback),
	}
	if cfg.DebugLog {
		opts = append(opts,
			tgbot.WithDebug(),
			tgbot.WithDebugHandler(func(format string, args ...any) {
				message := fmt.Sprintf(format, args...)
				message = strings.ReplaceAll(message, cfg.Token, "<BOT_TOKEN>")
				log.Printf("[TELEGRAM_RAW] %s", message)
			}),
			tgbot.WithErrorsHandler(func(err error) {
				log.Printf("[TELEGRAM_ERROR] %v", err)
			}),
		)
	}

	app.bot, err = tgbot.New(cfg.Token, opts...)
	if err != nil {
		return nil, err
	}

	return app, nil
}

// NewDemoRuntime uses the normal handlers with an isolated session database.
func NewDemoRuntime(ctx context.Context, options DemoRuntimeOptions) (*App, error) {
	cfg := Config{
		Token: options.BotToken, PrivateChannelID: options.ChannelID, DatabasePath: options.DatabasePath,
		DefaultLanguage: "en", Plan1MUSDC: options.Plan1M, Plan3MUSDC: options.Plan3M, Plan6MUSDC: options.Plan6M,
		Plan1MUSDT: options.Plan1M, Plan3MUSDT: options.Plan3M, Plan6MUSDT: options.Plan6M,
		Plan1MStars: options.Plan1M, Plan3MStars: options.Plan3M, Plan6MStars: options.Plan6M,
		GiftStoreLink:      demoDefaultGiftStoreLinks,
		GoogleCloudProject: os.Getenv("GOOGLE_CLOUD_PROJECT"),
		DemoMode:           true, DemoExpiresAt: options.SessionExpires, PlanGiftStoreLinks: map[string]string{},
		LocalizedPromoVideos: map[string]string{},
	}
	database, err := db.Open(cfg.DatabasePath)
	if err != nil {
		return nil, err
	}
	if err := loadRuntimeSettings(ctx, database, &cfg); err != nil {
		_ = database.Close()
		return nil, err
	}
	if err := payment.SeedBlockedCodes(ctx, database); err != nil {
		_ = database.Close()
		return nil, err
	}
	api, err := tgbot.New(cfg.Token)
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	plans := subscription.NewCatalogWithAllPayments(cfg.Plan1MUSDC, cfg.Plan3MUSDC, cfg.Plan6MUSDC, "", "", "", cfg.Plan1MUSDT, cfg.Plan3MUSDT, cfg.Plan6MUSDT, cfg.Plan1MStars, cfg.Plan3MStars, cfg.Plan6MStars)
	binance := payment.NewBinanceClient("", "", false)
	resolver := options.PaymentVideoResolver
	if resolver == nil {
		resolver = paymentvideo.New(os.Getenv("PAYMENT_VIDEOS_DIR"))
	}
	fileIDs := options.PaymentVideoCache
	if fileIDs == nil {
		fileIDs = paymentvideo.NewFileIDCache()
	}
	app := &App{cfg: cfg, db: database, bot: api, analytics: analytics.NewService(database), payment: payment.NewLinkService(cfg.PrivateChannelID), ton: payment.NewTONClient("", ""), plans: plans, flow: payment.NewFlowService(database, binance, payment.NewLinkService(cfg.PrivateChannelID), plans), paymentVideos: resolver, paymentVideoFileIDs: fileIDs}
	if strings.TrimSpace(cfg.GoogleCloudProject) != "" {
		translator, translationErr := descriptiontranslation.NewGoogleService(ctx, cfg.GoogleCloudProject)
		if translationErr != nil {
			log.Printf("[TRANSLATION] client_unavailable error=%v", translationErr)
		} else {
			app.translator = translator
		}
	}
	if err := app.migrateLocalizedDescriptions(ctx); err != nil {
		log.Printf("[TRANSLATION] startup_migration_incomplete error=%v", err)
	}
	return app, nil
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

func (a *App) Run(ctx context.Context) error {
	defer a.db.Close()
	if a.translator != nil {
		defer a.translator.Close()
	}
	log.Printf("[APP] starting bot debug_log=%v database=%s private_channel_configured=%v binance_configured=%v", a.cfg.DebugLog, a.cfg.DatabasePath, strings.TrimSpace(a.cfg.PrivateChannelID) != "", strings.TrimSpace(a.cfg.BinanceAPIKey) != "" && strings.TrimSpace(a.cfg.BinanceAPISecret) != "")
	go a.runExpiredSubscriptionCleanup(ctx)
	a.bot.Start(ctx)
	return nil
}

func (a *App) runExpiredSubscriptionCleanup(ctx context.Context) {
	a.cleanupExpiredSubscriptions(ctx)

	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.cleanupExpiredSubscriptions(ctx)
		}
	}
}

func (a *App) cleanupExpiredSubscriptions(ctx context.Context) {
	if strings.TrimSpace(a.cfg.PrivateChannelID) == "" {
		return
	}

	subscriptions, err := a.db.ExpiredActiveSubscriptions(ctx, time.Now().UTC())
	if err != nil {
		log.Printf("[SUBSCRIPTION] expiry_cleanup_lookup_error error=%v", err)
		return
	}

	for _, subscription := range subscriptions {
		if subscription.UserID == a.cfg.OwnerID {
			log.Printf("[SUBSCRIPTION] expiry_cleanup_skip_admin user=%d plan=%s expires=%s", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt)
			continue
		}

		member, err := a.bot.GetChatMember(ctx, &tgbot.GetChatMemberParams{
			ChatID: a.cfg.PrivateChannelID,
			UserID: subscription.UserID,
		})
		if err != nil {
			log.Printf("[SUBSCRIPTION] expiry_cleanup_member_error user=%d plan=%s expires=%s error=%v", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt, err)
			continue
		}
		if member != nil && (member.Type == models.ChatMemberTypeOwner || member.Type == models.ChatMemberTypeAdministrator) {
			log.Printf("[SUBSCRIPTION] expiry_cleanup_skip_channel_admin user=%d plan=%s expires=%s status=%s", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt, member.Type)
			continue
		}

		removed := false
		if member == nil || member.Type == models.ChatMemberTypeMember || (member.Type == models.ChatMemberTypeRestricted && member.Restricted != nil && member.Restricted.IsMember) {
			if _, err := a.bot.BanChatMember(ctx, &tgbot.BanChatMemberParams{
				ChatID:         a.cfg.PrivateChannelID,
				UserID:         subscription.UserID,
				RevokeMessages: false,
			}); err != nil {
				log.Printf("[SUBSCRIPTION] expiry_cleanup_ban_error user=%d plan=%s expires=%s error=%v", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt, err)
				continue
			}
			removed = true

			if _, err := a.bot.UnbanChatMember(ctx, &tgbot.UnbanChatMemberParams{
				ChatID:       a.cfg.PrivateChannelID,
				UserID:       subscription.UserID,
				OnlyIfBanned: true,
			}); err != nil {
				log.Printf("[SUBSCRIPTION] expiry_cleanup_unban_error user=%d plan=%s expires=%s error=%v", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt, err)
			}
		}

		if err := a.db.MarkSubscriptionExpired(ctx, subscription.UserID); err != nil {
			log.Printf("[SUBSCRIPTION] expiry_cleanup_mark_error user=%d plan=%s expires=%s error=%v", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt, err)
			continue
		}

		message := text.Message(a.langForUserID(ctx, subscription.UserID), text.MessageSubscriptionExpired)
		if _, err := a.bot.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID: subscription.UserID,
			Text:   message,
		}); err != nil {
			log.Printf("[SUBSCRIPTION] expiry_cleanup_notify_error user=%d plan=%s expires=%s removed=%v error=%v", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt, removed, err)
		}

		log.Printf("[SUBSCRIPTION] expiry_cleanup_done user=%d plan=%s expires=%s removed=%v", subscription.UserID, subscription.PlanSlug, subscription.ExpiresAt, removed)
	}
}

func loadConfig() (Config, error) {
	ownerID, err := parseOwnerID(os.Getenv("OWNER_ID"))
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		Token:             os.Getenv("BOT_TOKEN"),
		OwnerID:           ownerID,
		PrivateChannelID:  os.Getenv("PRIVATE_CHANNEL_ID"),
		DefaultLanguage:   strings.ToLower(defaultString(os.Getenv("DEFAULT_LANGUAGE"), "ar")),
		DatabasePath:      defaultString(os.Getenv("DATABASE_PATH"), "./data/bot.db"),
		BinanceAPIKey:     os.Getenv("BINANCE_API_KEY"),
		BinanceAPISecret:  os.Getenv("BINANCE_API_SECRET"),
		Plan1MUSDC:        os.Getenv("PLAN_1M_USDC"),
		Plan3MUSDC:        os.Getenv("PLAN_3M_USDC"),
		Plan6MUSDC:        os.Getenv("PLAN_6M_USDC"),
		Plan1MTON:         os.Getenv("PLAN_1M_TON"),
		Plan3MTON:         os.Getenv("PLAN_3M_TON"),
		Plan6MTON:         os.Getenv("PLAN_6M_TON"),
		Plan1MUSDT:        os.Getenv("PLAN_1M_USDT"),
		Plan3MUSDT:        os.Getenv("PLAN_3M_USDT"),
		Plan6MUSDT:        os.Getenv("PLAN_6M_USDT"),
		Plan1MStars:       os.Getenv("PLAN_1M_STARS"),
		Plan3MStars:       os.Getenv("PLAN_3M_STARS"),
		Plan6MStars:       os.Getenv("PLAN_6M_STARS"),
		TONReceiveAddress: os.Getenv("TON_RECEIVE_ADDRESS"),
		TONAPIKey:         os.Getenv("TON_API_KEY"),
		TONAPIBaseURL:     os.Getenv("TON_API_BASE_URL"),
		GiftStoreLink:     os.Getenv("GIFT_STORE_LINK"),
		PlanGiftStoreLinks: map[string]string{
			"1m": os.Getenv("PLAN_1M_GIFT_STORE_LINK"),
			"3m": os.Getenv("PLAN_3M_GIFT_STORE_LINK"),
			"6m": os.Getenv("PLAN_6M_GIFT_STORE_LINK"),
		},
		LocalizedPromoVideos: map[string]string{},
		PromoVideoFileID:     os.Getenv("PROMO_VIDEO_FILE_ID"),
		VerificationImageID:  os.Getenv("VERIFICATION_CODE_IMAGE_FILE_ID"),
		GiftCodeImageID:      os.Getenv("GIFT_CODE_IMAGE_FILE_ID"),
		GoogleCloudProject:   os.Getenv("GOOGLE_CLOUD_PROJECT"),
		DebugLog:             parseBool(os.Getenv("DEBUG_LOG")),
		DevEnableTON:         parseBool(os.Getenv("DEV_ENABLE_TON")),
	}

	if cfg.Token == "" {
		return Config{}, fmt.Errorf("BOT_TOKEN is required")
	}
	if cfg.OwnerID == 0 {
		return Config{}, fmt.Errorf("OWNER_ID is required")
	}
	return cfg, nil
}

func loadRuntimeSettings(ctx context.Context, database *db.DB, cfg *Config) error {
	var err error
	if cfg.Plan1MUSDC, err = database.Setting(ctx, "plan_1m_usdc", cfg.Plan1MUSDC); err != nil {
		return err
	}
	if cfg.Plan3MUSDC, err = database.Setting(ctx, "plan_3m_usdc", cfg.Plan3MUSDC); err != nil {
		return err
	}
	if cfg.Plan6MUSDC, err = database.Setting(ctx, "plan_6m_usdc", cfg.Plan6MUSDC); err != nil {
		return err
	}
	if cfg.Plan1MTON, err = database.Setting(ctx, "plan_1m_ton", cfg.Plan1MTON); err != nil {
		return err
	}
	if cfg.Plan3MTON, err = database.Setting(ctx, "plan_3m_ton", cfg.Plan3MTON); err != nil {
		return err
	}
	if cfg.Plan6MTON, err = database.Setting(ctx, "plan_6m_ton", cfg.Plan6MTON); err != nil {
		return err
	}
	if cfg.Plan1MUSDT, err = database.Setting(ctx, "plan_1m_usdt", cfg.Plan1MUSDT); err != nil {
		return err
	}
	if cfg.Plan3MUSDT, err = database.Setting(ctx, "plan_3m_usdt", cfg.Plan3MUSDT); err != nil {
		return err
	}
	if cfg.Plan6MUSDT, err = database.Setting(ctx, "plan_6m_usdt", cfg.Plan6MUSDT); err != nil {
		return err
	}
	if cfg.Plan1MStars, err = database.Setting(ctx, "plan_1m_stars", cfg.Plan1MStars); err != nil {
		return err
	}
	if cfg.Plan3MStars, err = database.Setting(ctx, "plan_3m_stars", cfg.Plan3MStars); err != nil {
		return err
	}
	if cfg.Plan6MStars, err = database.Setting(ctx, "plan_6m_stars", cfg.Plan6MStars); err != nil {
		return err
	}
	if cfg.GiftStoreLink, err = database.Setting(ctx, "gift_store_link", cfg.GiftStoreLink); err != nil {
		return err
	}
	for _, slug := range []string{"1m", "3m", "6m"} {
		fallback := cfg.PlanGiftStoreLinks[slug]
		if strings.TrimSpace(fallback) == "" {
			fallback = cfg.GiftStoreLink
		}
		if cfg.PlanGiftStoreLinks[slug], err = database.Setting(ctx, planSettingKey(slug, "gift_store_link"), fallback); err != nil {
			return err
		}
	}
	if cfg.PromoVideoFileID, err = database.Setting(ctx, "promotional_video", cfg.PromoVideoFileID); err != nil {
		return err
	}
	for _, lang := range text.SupportedLanguageCodes() {
		if cfg.LocalizedPromoVideos[lang], err = database.Setting(ctx, "promotional_video:"+lang, ""); err != nil {
			return err
		}
	}
	if cfg.VerificationImageID, err = database.Setting(ctx, "verification_code_image", cfg.VerificationImageID); err != nil {
		return err
	}
	if cfg.GiftCodeImageID, err = database.Setting(ctx, "gift_code_image", cfg.GiftCodeImageID); err != nil {
		return err
	}
	return nil
}

func parseOwnerID(raw string) (int64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, nil
	}
	ownerID, err := strconv.ParseInt(value, 10, 64)
	if err != nil || ownerID <= 0 {
		return 0, fmt.Errorf("OWNER_ID must be a positive Telegram user ID")
	}
	return ownerID, nil
}

func defaultString(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func parseBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func configureLogging(debugEnabled bool) {
	logDir := defaultString(os.Getenv("LOG_DIR"), "./data")
	importantPath := filepath.Join(logDir, "bot.log")
	debugPath := filepath.Join(logDir, "debug.log")
	if err := os.MkdirAll(logDir, 0755); err != nil {
		log.Printf("[APP] log directory error=%v", err)
		return
	}
	importantLog, err := os.OpenFile(importantPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("[APP] important log file error=%v", err)
		return
	}

	outputs := []io.Writer{
		os.Stdout,
		&importantLogWriter{out: importantLog},
	}
	if debugEnabled {
		debugLog, err := os.OpenFile(debugPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("[APP] debug log file error=%v", err)
		} else {
			outputs = append(outputs, debugLog)
		}
	}
	log.SetOutput(io.MultiWriter(outputs...))
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Printf("[APP] important file logging enabled path=%s", importantPath)
	if debugEnabled {
		log.Printf("[APP] debug file logging enabled path=%s", debugPath)
	}
}

// ConfigureLogging enables the shared runtime logger for the outer demo process.
func ConfigureLogging(debugEnabled bool) {
	configureLogging(debugEnabled)
}

type importantLogWriter struct {
	out io.Writer
	buf bytes.Buffer
}

func (w *importantLogWriter) Write(p []byte) (int, error) {
	w.buf.Write(p)
	for {
		line, err := w.buf.ReadString('\n')
		if err != nil {
			w.buf.WriteString(line)
			break
		}
		if isImportantLogLine(line) {
			if _, writeErr := io.WriteString(w.out, line); writeErr != nil {
				return 0, writeErr
			}
		}
	}
	return len(p), nil
}

func isImportantLogLine(line string) bool {
	return strings.Contains(line, "[APP]") ||
		strings.Contains(line, "[PAYMENT]") ||
		strings.Contains(line, "[MEMBERSHIP]") ||
		strings.Contains(line, "[SUBSCRIPTION]") ||
		strings.Contains(line, "[BINANCE]") ||
		strings.Contains(line, "[TELEGRAM_ERROR]") ||
		strings.Contains(strings.ToLower(line), "error") ||
		strings.Contains(strings.ToLower(line), "fatal") ||
		strings.Contains(strings.ToLower(line), "panic")
}

func (a *App) langFor(ctx context.Context, user *models.User) string {
	if user != nil {
		stored, err := a.db.UserLanguage(ctx, user.ID)
		if err != nil {
			log.Printf("[LANGUAGE] lookup_error user=%d error=%v", user.ID, err)
		} else if text.IsSupported(stored) {
			return strings.ToLower(strings.TrimSpace(stored))
		}
		return text.ResolveTelegramLanguage(user.LanguageCode, a.cfg.DefaultLanguage)
	}
	return text.ResolveTelegramLanguage("", a.cfg.DefaultLanguage)
}

func (a *App) langForUserID(ctx context.Context, userID int64) string {
	stored, err := a.db.UserLanguage(ctx, userID)
	if err != nil {
		log.Printf("[LANGUAGE] lookup_error user=%d error=%v", userID, err)
	} else if text.IsSupported(stored) {
		return strings.ToLower(strings.TrimSpace(stored))
	}
	return text.ResolveTelegramLanguage("", a.cfg.DefaultLanguage)
}

func (a *App) isAdmin(user *models.User) bool {
	if a.cfg.DemoMode {
		return user != nil
	}
	return user != nil && user.ID == a.cfg.OwnerID
}

func (a *App) tonEnabledFor(user *models.User) bool {
	return a.cfg.DevEnableTON && a.isAdmin(user)
}

func (a *App) pendingVideoKey(ctx context.Context, userID int64) (string, error) {
	return a.db.Setting(ctx, fmt.Sprintf("pending_video:%d", userID), "")
}

func (a *App) setPendingVideoKey(ctx context.Context, userID int64, key string) error {
	return a.db.SetSetting(ctx, fmt.Sprintf("pending_video:%d", userID), key)
}

func (a *App) pendingImageKey(ctx context.Context, userID int64) (string, error) {
	return a.db.Setting(ctx, fmt.Sprintf("pending_image:%d", userID), "")
}

func (a *App) setPendingImageKey(ctx context.Context, userID int64, key string) error {
	return a.db.SetSetting(ctx, fmt.Sprintf("pending_image:%d", userID), key)
}

func (a *App) pendingTextKey(ctx context.Context, userID int64) (string, error) {
	return a.db.Setting(ctx, fmt.Sprintf("pending_text:%d", userID), "")
}

func (a *App) setPendingTextKey(ctx context.Context, userID int64, key string) error {
	return a.db.SetSetting(ctx, fmt.Sprintf("pending_text:%d", userID), key)
}

func (a *App) clearAdminPending(ctx context.Context, userID int64) error {
	if err := a.setPendingTextKey(ctx, userID, ""); err != nil {
		return err
	}
	if err := a.setPendingVideoKey(ctx, userID, ""); err != nil {
		return err
	}
	return a.setPendingImageKey(ctx, userID, "")
}

func (a *App) setMediaSetting(ctx context.Context, key, fileID string) error {
	if err := a.db.SetSetting(ctx, key, fileID); err != nil {
		return err
	}

	switch key {
	case "promotional_video":
		a.cfg.PromoVideoFileID = fileID
		if a.cfg.LocalizedPromoVideos == nil {
			a.cfg.LocalizedPromoVideos = map[string]string{}
		}
		for _, lang := range text.SupportedLanguageCodes() {
			if err := a.db.SetSetting(ctx, "promotional_video:"+lang, fileID); err != nil {
				return err
			}
			a.cfg.LocalizedPromoVideos[lang] = fileID
		}
		return nil
	default:
		return nil
	}
}

func (a *App) setImageSetting(ctx context.Context, key, fileID string) error {
	if err := a.db.SetSetting(ctx, key, fileID); err != nil {
		return err
	}

	switch key {
	case "verification_code_image":
		a.cfg.VerificationImageID = fileID
		return updateEnvValue(".env", "VERIFICATION_CODE_IMAGE_FILE_ID", fileID)
	case "gift_code_image":
		a.cfg.GiftCodeImageID = fileID
		return updateEnvValue(".env", "GIFT_CODE_IMAGE_FILE_ID", fileID)
	default:
		return nil
	}
}

func (a *App) setSubscriptionOption(ctx context.Context, key, value string) error {
	if err := a.db.SetSetting(ctx, key, value); err != nil {
		return err
	}

	switch key {
	case "plan_1m_usdc":
		a.cfg.Plan1MUSDC = value
		a.plans.SetAmount("1m", value)
		return nil
	case "plan_3m_usdc":
		a.cfg.Plan3MUSDC = value
		a.plans.SetAmount("3m", value)
		return nil
	case "plan_6m_usdc":
		a.cfg.Plan6MUSDC = value
		a.plans.SetAmount("6m", value)
		return nil
	case "plan_1m_stars":
		a.cfg.Plan1MStars = value
		a.plans.SetStarsAmount("1m", value)
		return nil
	case "plan_3m_stars":
		a.cfg.Plan3MStars = value
		a.plans.SetStarsAmount("3m", value)
		return nil
	case "plan_6m_stars":
		a.cfg.Plan6MStars = value
		a.plans.SetStarsAmount("6m", value)
		return nil
	case "plan_1m_usdt":
		a.cfg.Plan1MUSDT = value
		a.plans.SetUSDTAmount("1m", value)
		return nil
	case "plan_3m_usdt":
		a.cfg.Plan3MUSDT = value
		a.plans.SetUSDTAmount("3m", value)
		return nil
	case "plan_6m_usdt":
		a.cfg.Plan6MUSDT = value
		a.plans.SetUSDTAmount("6m", value)
		return nil
	case "gift_store_link":
		a.cfg.GiftStoreLink = value
		return nil
	case "plan_1m_gift_store_link":
		a.cfg.PlanGiftStoreLinks["1m"] = value
		return nil
	case "plan_3m_gift_store_link":
		a.cfg.PlanGiftStoreLinks["3m"] = value
		return nil
	case "plan_6m_gift_store_link":
		a.cfg.PlanGiftStoreLinks["6m"] = value
		return nil
	default:
		return nil
	}
}

func planSettingKey(slug, field string) string {
	return "plan_" + strings.TrimSuffix(slug, "m") + "m_" + field
}

func updateEnvValue(path, key, value string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var lines []string
	found := false
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, key+"=") {
			lines = append(lines, key+"="+value)
			found = true
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if !found {
		lines = append(lines, key+"="+value)
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}
