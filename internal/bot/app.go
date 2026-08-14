package bot

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/analytics"
	"wiki-subscription/internal/db"
	"wiki-subscription/internal/payment"
	"wiki-subscription/internal/subscription"
	"wiki-subscription/internal/text"
	descriptiontranslation "wiki-subscription/internal/translation"
)

type Config struct {
	Token                      string
	PrivateChannelID           string
	OwnerID                    int64
	DatabasePath               string
	BinanceAPIKey              string
	BinanceAPISecret           string
	BinanceGiftCurrencies      string
	Plan1MUSDC                 string
	Plan3MUSDC                 string
	Plan6MUSDC                 string
	Plan1MTON                  string
	Plan3MTON                  string
	Plan6MTON                  string
	Plan1MUSDT                 string
	Plan3MUSDT                 string
	Plan6MUSDT                 string
	Plan1MStars                string
	Plan3MStars                string
	Plan6MStars                string
	TONReceiveAddress          string
	TONAPIKey                  string
	TONAPIBaseURL              string
	GiftStoreLink              string
	PlanGiftStoreLinks         map[string]string
	PlanPurchaseVideos         map[string]string
	PromoVideoFileID           string
	PurchaseVideoFileID        string
	VerificationImageID        string
	GiftCodeImageID            string
	GoogleCloudProject         string
	BotPlatformBaseURL         string
	GiftCardCredentialsURL     string
	TelegramWalletURL          string
	GiftCardCredentialsMessage string
	TelegramWalletMessage      string
	BotConfigAPIURL            string
	BotConfigAPIToken          string
	DebugLog                   bool
}

const defaultLanguage = "en"

const defaultBotPlatformBaseURL = "http://10.48.220.203:8080"

type App struct {
	cfg        Config
	db         *db.DB
	bot        *tgbot.Bot
	analytics  *analytics.Service
	payment    *payment.LinkService
	flow       *payment.FlowService
	plans      *subscription.Catalog
	translator descriptiontranslation.Service
}

func (a *App) paymentConfig(ctx context.Context) Config {
	return resolveBotConfigAPI(ctx, a.cfg)
}

func (a *App) paymentFlow(cfg Config) *payment.FlowService {
	binance := payment.NewBinanceClient(cfg.BinanceAPIKey, cfg.BinanceAPISecret, cfg.DebugLog)
	flow := payment.NewFlowService(a.db, binance, a.payment, a.plans)
	flow.SetAllowedTokens(cfg.BinanceGiftCurrencies)
	return flow
}

func (a *App) tonClient(cfg Config) *payment.TONClient {
	return payment.NewTONClient(cfg.TONAPIBaseURL, cfg.TONAPIKey)
}

func NewApp(ctx context.Context) (*App, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	configureLogging(cfg.DebugLog, cfg.Token)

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
		cfg:       cfg,
		db:        database,
		analytics: analytics.NewService(database),
		payment:   payment.NewLinkService(cfg.PrivateChannelID),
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
	app.flow.SetAllowedTokens(cfg.BinanceGiftCurrencies)
	if err := app.migrateLocalizedDescriptions(ctx); err != nil {
		log.Printf("[TRANSLATION] startup_migration_incomplete error=%v", err)
	}

	opts := []tgbot.Option{
		tgbot.WithHTTPClient(telegramPollTimeout, newTelegramHTTPClient()),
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
				message = redactSecret(message, cfg.Token, "<BOT_TOKEN>")
				log.Printf("[TELEGRAM_RAW] %s", message)
			}),
			tgbot.WithErrorsHandler(func(err error) {
				log.Printf("[TELEGRAM_ERROR] %s", redactSecret(err.Error(), cfg.Token, "<BOT_TOKEN>"))
			}),
		)
	}

	app.bot, err = tgbot.New(cfg.Token, opts...)
	if err != nil {
		return nil, err
	}

	return app, nil
}

func (a *App) Run(ctx context.Context) error {
	defer a.db.Close()
	if a.translator != nil {
		defer a.translator.Close()
	}
	log.Printf("[APP] starting bot debug_log=%v database=%s private_channel_configured=%v local_binance_configured=%v managed_payment_api_configured=%v", a.cfg.DebugLog, a.cfg.DatabasePath, strings.TrimSpace(a.cfg.PrivateChannelID) != "", localGiftCardCredentialsConfigured(a.cfg), strings.TrimSpace(a.cfg.BotConfigAPIURL) != "" && strings.TrimSpace(a.cfg.BotConfigAPIToken) != "")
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
		Token:                 os.Getenv("BOT_TOKEN"),
		PrivateChannelID:      os.Getenv("PRIVATE_CHANNEL_ID"),
		OwnerID:               ownerID,
		DatabasePath:          defaultString(os.Getenv("DATABASE_PATH"), "./data/bot.db"),
		BinanceAPIKey:         os.Getenv("BINANCE_API_KEY"),
		BinanceAPISecret:      os.Getenv("BINANCE_API_SECRET"),
		BinanceGiftCurrencies: os.Getenv("BINANCE_GIFT_CURRENCIES"),
		TONReceiveAddress:     os.Getenv("TON_RECEIVE_ADDRESS"),
		TONAPIKey:             os.Getenv("TON_API_KEY"),
		TONAPIBaseURL:         os.Getenv("TON_API_BASE_URL"),
		PlanGiftStoreLinks:    make(map[string]string),
		PlanPurchaseVideos:    make(map[string]string),
		GoogleCloudProject:    os.Getenv("GOOGLE_CLOUD_PROJECT"),
		BotPlatformBaseURL:    defaultString(os.Getenv("BOT_PLATFORM_BASE_URL"), defaultString(os.Getenv("HTTP_PUBLIC_BASE_URL"), defaultBotPlatformBaseURL)),
		BotConfigAPIURL:       os.Getenv("BOT_CONFIG_API_URL"),
		BotConfigAPIToken:     os.Getenv("BOT_CONFIG_API_TOKEN"),
		DebugLog:              parseBool(os.Getenv("DEBUG_LOG")),
	}

	if cfg.Token == "" {
		return Config{}, fmt.Errorf("BOT_TOKEN is required")
	}
	return cfg, nil
}

func loadRuntimeSettings(ctx context.Context, database *db.DB, cfg *Config) error {
	var err error
	if cfg.Plan1MUSDC, err = database.Setting(ctx, "plan_1m_usdc", ""); err != nil {
		return err
	}
	if cfg.Plan3MUSDC, err = database.Setting(ctx, "plan_3m_usdc", ""); err != nil {
		return err
	}
	if cfg.Plan6MUSDC, err = database.Setting(ctx, "plan_6m_usdc", ""); err != nil {
		return err
	}
	if cfg.Plan1MTON, err = database.Setting(ctx, "plan_1m_ton", ""); err != nil {
		return err
	}
	if cfg.Plan3MTON, err = database.Setting(ctx, "plan_3m_ton", ""); err != nil {
		return err
	}
	if cfg.Plan6MTON, err = database.Setting(ctx, "plan_6m_ton", ""); err != nil {
		return err
	}
	if cfg.Plan1MUSDT, err = database.Setting(ctx, "plan_1m_usdt", ""); err != nil {
		return err
	}
	if cfg.Plan3MUSDT, err = database.Setting(ctx, "plan_3m_usdt", ""); err != nil {
		return err
	}
	if cfg.Plan6MUSDT, err = database.Setting(ctx, "plan_6m_usdt", ""); err != nil {
		return err
	}
	if cfg.Plan1MStars, err = database.Setting(ctx, "plan_1m_stars", ""); err != nil {
		return err
	}
	if cfg.Plan3MStars, err = database.Setting(ctx, "plan_3m_stars", ""); err != nil {
		return err
	}
	if cfg.Plan6MStars, err = database.Setting(ctx, "plan_6m_stars", ""); err != nil {
		return err
	}
	if cfg.GiftStoreLink, err = database.Setting(ctx, "gift_store_link", ""); err != nil {
		return err
	}
	for _, slug := range []string{"1m", "3m", "6m"} {
		if cfg.PlanGiftStoreLinks[slug], err = database.Setting(ctx, planSettingKey(slug, "gift_store_link"), ""); err != nil {
			return err
		}
		if cfg.PlanPurchaseVideos[slug], err = database.Setting(ctx, planSettingKey(slug, "purchase_video"), ""); err != nil {
			return err
		}
	}
	if cfg.PromoVideoFileID, err = database.Setting(ctx, "promotional_video", ""); err != nil {
		return err
	}
	if cfg.PurchaseVideoFileID, err = database.Setting(ctx, "purchase_video", ""); err != nil {
		return err
	}
	if cfg.VerificationImageID, err = database.Setting(ctx, "verification_code_image", ""); err != nil {
		return err
	}
	if cfg.GiftCodeImageID, err = database.Setting(ctx, "gift_code_image", ""); err != nil {
		return err
	}
	return nil
}

func parseOwnerID(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("OWNER_ID must be a positive Telegram user ID")
	}
	return id, nil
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

const telegramPollTimeout = time.Minute

func newTelegramHTTPClient() *http.Client {
	// The production network advertises IPv6 routes and DNS servers that can
	// disappear while IPv4 remains healthy. Keep Telegram polling on IPv4 so a
	// broken IPv6 route cannot make the running service appear frozen.
	dnsDialer := &net.Dialer{Timeout: 5 * time.Second}
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			if net.ParseIP(host).To4() == nil {
				return nil, fmt.Errorf("IPv6 DNS server is disabled for Telegram: %s", host)
			}
			dnsNetwork := "udp4"
			if strings.HasPrefix(network, "tcp") {
				dnsNetwork = "tcp4"
			}
			return dnsDialer.DialContext(ctx, dnsNetwork, address)
		},
	}
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Resolver:  resolver,
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, _ string, address string) (net.Conn, error) {
		return dialer.DialContext(ctx, "tcp4", address)
	}
	transport.ResponseHeaderTimeout = telegramPollTimeout + 5*time.Second

	return &http.Client{
		Transport: transport,
		Timeout:   telegramPollTimeout + 10*time.Second,
	}
}

func configureLogging(debugEnabled bool, token string) {
	if err := os.MkdirAll("logs", 0755); err != nil {
		log.Printf("[APP] log directory error=%v", err)
		return
	}
	importantLog, err := os.OpenFile("logs/important.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("[APP] important log file error=%v", err)
		return
	}

	outputs := []io.Writer{
		os.Stdout,
		&importantLogWriter{out: importantLog},
	}
	if debugEnabled {
		debugLog, err := os.OpenFile("logs/debug.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("[APP] debug log file error=%v", err)
		} else {
			outputs = append(outputs, debugLog)
		}
	}
	// Redact at the output boundary so library errors and future log calls are
	// protected even when they do not pass through the Telegram debug handler.
	log.SetOutput(&secretRedactingWriter{
		out:         io.MultiWriter(outputs...),
		secret:      token,
		replacement: "<BOT_TOKEN>",
	})
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Printf("[APP] important file logging enabled path=logs/important.log")
	if debugEnabled {
		log.Printf("[APP] debug file logging enabled path=logs/debug.log")
	}
}

type secretRedactingWriter struct {
	out         io.Writer
	secret      string
	replacement string
}

func (w *secretRedactingWriter) Write(p []byte) (int, error) {
	redacted := redactSecret(string(p), w.secret, w.replacement)
	if _, err := io.WriteString(w.out, redacted); err != nil {
		return 0, err
	}
	return len(p), nil
}

func redactSecret(value, secret, replacement string) string {
	if secret == "" {
		return value
	}
	return strings.ReplaceAll(value, secret, replacement)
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
		return resolveUserLanguage(user.LanguageCode)
	}
	return resolveUserLanguage("")
}

func (a *App) langForUserID(ctx context.Context, userID int64) string {
	stored, err := a.db.UserLanguage(ctx, userID)
	if err != nil {
		log.Printf("[LANGUAGE] lookup_error user=%d error=%v", userID, err)
	} else if text.IsSupported(stored) {
		return strings.ToLower(strings.TrimSpace(stored))
	}
	return resolveUserLanguage("")
}

func resolveUserLanguage(telegramLanguage string) string {
	return text.ResolveTelegramLanguage(telegramLanguage, defaultLanguage)
}

func (a *App) isAdmin(user *models.User) bool {
	return user != nil && user.ID == a.cfg.OwnerID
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
		return nil
	case "purchase_video":
		a.cfg.PurchaseVideoFileID = fileID
		return nil
	case "plan_1m_purchase_video":
		a.cfg.PlanPurchaseVideos["1m"] = fileID
		return nil
	case "plan_3m_purchase_video":
		a.cfg.PlanPurchaseVideos["3m"] = fileID
		return nil
	case "plan_6m_purchase_video":
		a.cfg.PlanPurchaseVideos["6m"] = fileID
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
		return nil
	case "gift_code_image":
		a.cfg.GiftCodeImageID = fileID
		return nil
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
	case "plan_1m_ton":
		a.cfg.Plan1MTON = value
		a.plans.SetTONAmount("1m", value)
		return nil
	case "plan_3m_ton":
		a.cfg.Plan3MTON = value
		a.plans.SetTONAmount("3m", value)
		return nil
	case "plan_6m_ton":
		a.cfg.Plan6MTON = value
		a.plans.SetTONAmount("6m", value)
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
