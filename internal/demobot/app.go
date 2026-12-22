package demobot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"

	normalbot "wiki-subscription/internal/bot"
	"wiki-subscription/internal/db"
	"wiki-subscription/internal/paymentvideo"
	"wiki-subscription/internal/text"
)

type config struct {
	Token        string
	ChannelID    string
	OwnerID      int64
	DebugLog     bool
	TemplatePath string
	SessionsDir  string
	SessionTTL   time.Duration
	Plans        map[string]string
}

type session struct {
	userID    int64
	db        *db.DB
	dbPath    string
	createdAt time.Time
	invite    string
	runtime   *normalbot.App
}

type manager struct {
	cfg                 config
	mu                  sync.Mutex
	sessions            map[int64]*session
	newRuntime          func(context.Context, normalbot.DemoRuntimeOptions) (*normalbot.App, error)
	paymentVideos       *paymentvideo.Resolver
	paymentVideoFileIDs *paymentvideo.FileIDCache
}

type App struct {
	cfg      config
	bot      *tgbot.Bot
	sessions *manager
}

func NewApp(ctx context.Context) (*App, error) {
	_ = godotenv.Load(".env")
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	normalbot.ConfigureLogging(cfg.DebugLog)
	if err := ensureTemplate(ctx, cfg.TemplatePath); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.SessionsDir, 0o755); err != nil {
		return nil, err
	}

	app := &App{cfg: cfg, sessions: &manager{cfg: cfg, sessions: map[int64]*session{}, paymentVideos: paymentvideo.New(os.Getenv("PAYMENT_VIDEOS_DIR")), paymentVideoFileIDs: paymentvideo.NewFileIDCache()}}
	opts := []tgbot.Option{
		tgbot.WithAllowedUpdates(tgbot.AllowedUpdates{"message", "callback_query", "pre_checkout_query", "chat_join_request"}),
		tgbot.WithErrorsHandler(func(err error) {
			log.Printf("[TELEGRAM_ERROR] %s", redactSecret(err.Error(), cfg.Token))
		}),
		tgbot.WithDefaultHandler(app.handleUpdate),
		tgbot.WithCallbackQueryDataHandler("superadmin:", tgbot.MatchTypePrefix, app.handleSuperadminCallback),
		tgbot.WithCallbackQueryDataHandler("demo:", tgbot.MatchTypePrefix, app.handleCallback),
		tgbot.WithCallbackQueryDataHandler("plan:", tgbot.MatchTypePrefix, app.handleCallback),
		tgbot.WithCallbackQueryDataHandler("admin:", tgbot.MatchTypePrefix, app.handleCallback),
		tgbot.WithCallbackQueryDataHandler("menu:", tgbot.MatchTypePrefix, app.handleCallback),
		tgbot.WithCallbackQueryDataHandler("payment:", tgbot.MatchTypePrefix, app.handleCallback),
	}
	if cfg.DebugLog {
		opts = append(opts,
			tgbot.WithDebug(),
			tgbot.WithDebugHandler(func(format string, args ...any) {
				log.Printf("[TELEGRAM_RAW] %s", redactSecret(fmt.Sprintf(format, args...), cfg.Token))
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
	log.Printf("[DEMO] starting channel=%s session_ttl=%s", a.cfg.ChannelID, a.cfg.SessionTTL)
	go a.cleanupLoop(ctx)
	a.bot.Start(ctx)
	return nil
}

func (a *App) handleUpdate(ctx context.Context, _ *tgbot.Bot, update *models.Update) {
	if update.ChatJoinRequest != nil {
		userID := update.ChatJoinRequest.From.ID
		s, err := a.sessions.forUser(ctx, userID)
		if err != nil {
			log.Printf("[DEMO] join_request_session_error user_id=%d error=%v", userID, err)
			return
		}
		s.runtime.HandleDemoUpdate(ctx, update)
		return
	}
	if update.PreCheckoutQuery != nil {
		if update.PreCheckoutQuery.From == nil {
			log.Printf("[PAYMENT] stars precheckout_reject reason=user_missing")
			return
		}
		userID := update.PreCheckoutQuery.From.ID
		s, err := a.sessions.forUser(ctx, userID)
		if err != nil {
			log.Printf("[PAYMENT] stars precheckout_session_error user_id=%d error=%v", userID, err)
			return
		}
		s.runtime.HandleDemoUpdate(ctx, update)
		return
	}
	if update.Message == nil || update.Message.From == nil {
		return
	}
	if a.handleSuperadminMessage(ctx, update) {
		return
	}
	s, err := a.sessions.forUser(ctx, update.Message.From.ID)
	if err != nil {
		log.Printf("[DEMO] session_start_error user_id=%d error=%v", update.Message.From.ID, err)
		a.send(update.Message.Chat.ID, "Demo session is unavailable. Please try again later.", nil)
		return
	}
	if update.Message.Text == "/start" {
		a.send(update.Message.Chat.ID, "This demo version lets creators test the subscription flow before using it with real customers.\n\nChoose a subscription plan, complete a simulated payment, receive a one-use link to the private demo channel, and test temporary access.", nil)
		a.send(update.Message.Chat.ID, fmt.Sprintf("Your changes and demo-channel access will be deleted when this %d-minute session ends.", int(a.cfg.SessionTTL.Minutes())), nil)
	}
	s.runtime.HandleDemoUpdate(ctx, update)
}

func (a *App) handleCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	user := update.CallbackQuery.From
	chatID := update.CallbackQuery.Message.Message.Chat.ID
	s, err := a.sessions.forUser(ctx, user.ID)
	if err != nil {
		a.send(chatID, "Demo session is unavailable. Please try again later.", nil)
		return
	}
	data := update.CallbackQuery.Data
	if strings.HasPrefix(data, "payment:usdt:") {
		slug := strings.TrimPrefix(data, "payment:usdt:")
		amount, ok := a.cfg.Plans[slug]
		if !ok {
			a.send(chatID, "This demo plan is unavailable.", nil)
		} else {
			lang := a.demoLanguage(ctx, s, user.LanguageCode)
			value := usdtDemoPaymentText(lang, slug, amount, user.ID)
			markup := usdtDemoKeyboard(lang, slug)
			if !a.editPaymentVideo(ctx, chatID, update.CallbackQuery.Message.Message.ID, paymentvideo.USDT, lang, value, markup, models.ParseModeHTML) {
				a.editOrSendHTML(chatID, update.CallbackQuery.Message.Message.ID, value, markup)
			}
		}
		_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{CallbackQueryID: update.CallbackQuery.ID})
		return
	}
	if strings.HasPrefix(data, "payment:stars:") {
		slug := strings.TrimPrefix(data, "payment:stars:")
		amount, ok := a.cfg.Plans[slug]
		if !ok {
			a.send(chatID, "This demo plan is unavailable.", nil)
		} else {
			lang := a.demoLanguage(ctx, s, user.LanguageCode)
			a.sendHTML(chatID, starsDemoPaymentText(lang, slug, amount), starsDemoKeyboard(lang, slug, amount))
		}
		_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{CallbackQueryID: update.CallbackQuery.ID})
		return
	}
	if strings.HasPrefix(data, "demo:usdt:wallet:") {
		_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            "Demo wallet only. No real transfer is created.",
			ShowAlert:       true,
		})
		return
	}
	if strings.HasPrefix(data, "demo:confirm:usdt:") {
		slug := strings.TrimPrefix(data, "demo:confirm:usdt:")
		a.confirmDemoUSDTPayment(ctx, chatID, user.ID, slug, s)
		_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{CallbackQueryID: update.CallbackQuery.ID})
		return
	}
	if strings.HasPrefix(data, "demo:confirm:stars:") {
		slug := strings.TrimPrefix(data, "demo:confirm:stars:")
		a.confirmDemoStarsPayment(ctx, chatID, user.ID, slug, s)
		_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{CallbackQueryID: update.CallbackQuery.ID})
		return
	}

	if s.runtime != nil {
		s.runtime.HandleDemoUpdate(ctx, update)
		return
	}
	switch {
	case strings.HasPrefix(data, "demo:plan:"):
		slug := strings.TrimPrefix(data, "demo:plan:")
		if _, ok := a.cfg.Plans[slug]; !ok {
			a.send(chatID, "This demo plan is unavailable.", nil)
			break
		}
		a.send(chatID, "Choose a demo payment method. No real payment will be made.", paymentKeyboard(slug))
	case strings.HasPrefix(data, "demo:gift:"):
		slug := strings.TrimPrefix(data, "demo:gift:")
		a.send(chatID, "Gift Card demo payment. No real code is checked and no request is sent to Binance.", confirmKeyboard("gift", slug))
	case strings.HasPrefix(data, "demo:stars:"):
		slug := strings.TrimPrefix(data, "demo:stars:")
		a.send(chatID, "Telegram Stars demo payment. No real Stars invoice is created.", confirmKeyboard("stars", slug))
	case strings.HasPrefix(data, "demo:confirm:"):
		parts := strings.Split(strings.TrimPrefix(data, "demo:confirm:"), ":")
		if len(parts) != 2 {
			break
		}
		a.confirmDemoPayment(ctx, chatID, user.ID, parts[1], "demo_"+parts[0])
	case data == "demo:menu":
		a.sendWelcome(chatID)
	case data == "demo:admin:plans":
		a.send(chatID, fmt.Sprintf("Demo subscription options\n\n1 month: %s\n3 months: %s\n6 months: %s\n\nThese values and changes are temporary for this demo session.", a.cfg.Plans["1m"], a.cfg.Plans["3m"], a.cfg.Plans["6m"]), adminBackKeyboard())
	case data == "demo:admin:customer":
		a.sendWelcome(chatID)
	case data == "demo:admin:menu":
		a.sendAdminDashboard(chatID)
	}
	_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{CallbackQueryID: update.CallbackQuery.ID})
}

func (a *App) sendWelcome(chatID int64) {
	a.send(chatID, "This demo version lets creators test the subscription flow before using it with real customers.\n\nChoose a subscription plan, complete a simulated payment, receive a one-use link to the private demo channel, and test temporary access.", nil)
	a.send(chatID, fmt.Sprintf("Your changes and demo-channel access will be deleted when this %d-minute session ends.", int(a.cfg.SessionTTL.Minutes())), nil)
	a.send(chatID, "Choose a demo subscription plan:", planKeyboard(a.cfg.Plans))
}

func (a *App) sendAdminDashboard(chatID int64) {
	a.send(chatID, "Demo Admin Dashboard\n\nAll demo users can open this dashboard. Changes and demo access are deleted when the session ends.", adminKeyboard())
}

func (a *App) confirmDemoPayment(ctx context.Context, chatID, userID int64, slug, method string) {
	if _, ok := a.cfg.Plans[slug]; !ok {
		a.send(chatID, "This demo plan is unavailable.", nil)
		return
	}
	s, err := a.sessions.forUser(ctx, userID)
	if err != nil {
		a.send(chatID, "Demo session is unavailable. Please try again later.", nil)
		return
	}
	if s.invite != "" {
		a.send(chatID, "Your demo access is already active:\n"+s.invite, nil)
		return
	}
	if err := s.db.CreatePayment(ctx, db.PaymentRecord{UserID: userID, PlanSlug: slug, ReferenceNo: "demo-" + strconv.FormatInt(time.Now().UnixNano(), 10), Token: method, Amount: a.cfg.Plans[slug]}); err != nil {
		a.send(chatID, "Could not create the demo payment. Please try again.", nil)
		return
	}
	if err := s.db.UpsertSubscription(ctx, userID, slug, s.createdAt, s.createdAt.Add(a.cfg.SessionTTL)); err != nil {
		a.send(chatID, "Could not activate demo access. Please try again.", nil)
		return
	}
	invite, err := a.createInvite(ctx, userID, s.createdAt.Add(a.cfg.SessionTTL))
	if err != nil {
		log.Printf("[DEMO] invite_create_error user_id=%d error=%v", userID, err)
		a.send(chatID, "Demo payment confirmed, but the invite link could not be created. Please try again.", nil)
		return
	}
	a.sessions.setInvite(userID, invite)
	log.Printf("[DEMO] payment_confirmed user_id=%d plan=%s method=%s", userID, slug, method)
	a.send(chatID, "Demo payment confirmed. Join the private demo channel now:\n"+invite, nil)
}

func (a *App) confirmDemoUSDTPayment(ctx context.Context, chatID, userID int64, slug string, s *session) {
	if _, ok := a.cfg.Plans[slug]; !ok {
		a.send(chatID, "This demo plan is unavailable.", nil)
		return
	}
	invite, err := s.runtime.ConfirmDemoUSDTPayment(ctx, chatID, userID, slug)
	if err != nil {
		log.Printf("[DEMO] usdt_confirmation_error user_id=%d plan=%s error=%v", userID, slug, err)
		return
	}
	a.sessions.setInvite(userID, invite)
	log.Printf("[DEMO] payment_confirmed user_id=%d plan=%s method=demo_usdt", userID, slug)
}

func (a *App) confirmDemoStarsPayment(ctx context.Context, chatID, userID int64, slug string, s *session) {
	if _, ok := a.cfg.Plans[slug]; !ok {
		a.send(chatID, "This demo plan is unavailable.", nil)
		return
	}
	invite, err := s.runtime.ConfirmDemoStarsPayment(ctx, chatID, userID, slug)
	if err != nil {
		log.Printf("[DEMO] stars_confirmation_error user_id=%d plan=%s error=%v", userID, slug, err)
		return
	}
	a.sessions.setInvite(userID, invite)
	log.Printf("[PAYMENT] stars demo_payment_confirmed user_id=%d plan=%s", userID, slug)
}

func (a *App) createInvite(ctx context.Context, userID int64, expiresAt time.Time) (string, error) {
	invite, err := a.bot.CreateChatInviteLink(ctx, &tgbot.CreateChatInviteLinkParams{
		ChatID:      a.cfg.ChannelID,
		Name:        fmt.Sprintf("demo-%d", userID),
		ExpireDate:  int(expiresAt.Unix()),
		MemberLimit: 1,
	})
	if err != nil {
		return "", err
	}
	return invite.InviteLink, nil
}

func (a *App) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for _, s := range a.sessions.expired(time.Now().UTC()) {
				a.closeSession(ctx, s)
			}
		}
	}
}

func (a *App) closeSession(ctx context.Context, s *session) {
	if s.runtime != nil {
		s.runtime.ExpireDemoAccess(ctx, s.userID)
	}
	if s.invite != "" {
		_, _ = a.bot.RevokeChatInviteLink(ctx, &tgbot.RevokeChatInviteLinkParams{ChatID: a.cfg.ChannelID, InviteLink: s.invite})
		_, _ = a.bot.BanChatMember(ctx, &tgbot.BanChatMemberParams{ChatID: a.cfg.ChannelID, UserID: s.userID, RevokeMessages: false})
		_, _ = a.bot.UnbanChatMember(ctx, &tgbot.UnbanChatMemberParams{ChatID: a.cfg.ChannelID, UserID: s.userID, OnlyIfBanned: true})
	}
	if s.runtime != nil {
		_ = s.runtime.CloseDemoRuntime()
	}
	_ = s.db.Close()
	_ = os.Remove(s.dbPath)
	_ = os.Remove(s.dbPath + "-wal")
	_ = os.Remove(s.dbPath + "-shm")
	log.Printf("[DEMO] session_ended user_id=%d ended_at=%s", s.userID, time.Now().UTC().Format(time.RFC3339))
}

func (m *manager) forUser(ctx context.Context, userID int64) (*session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.sessions[userID]; s != nil {
		return s, nil
	}
	now := time.Now().UTC()
	path := filepath.Join(m.cfg.SessionsDir, fmt.Sprintf("session-%d-%d.db", userID, now.UnixNano()))
	if err := checkpointTemplate(ctx, m.cfg.TemplatePath); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(m.cfg.TemplatePath)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return nil, err
	}
	database, err := db.Open(path)
	if err != nil {
		return nil, err
	}
	createRuntime := m.newRuntime
	if createRuntime == nil {
		createRuntime = normalbot.NewDemoRuntime
	}
	runtime, err := createRuntime(ctx, normalbot.DemoRuntimeOptions{BotToken: m.cfg.Token, ChannelID: m.cfg.ChannelID, DatabasePath: path, SessionExpires: now.Add(m.cfg.SessionTTL), Plan1M: m.cfg.Plans["1m"], Plan3M: m.cfg.Plans["3m"], Plan6M: m.cfg.Plans["6m"], PaymentVideoResolver: m.paymentVideos, PaymentVideoCache: m.paymentVideoFileIDs})
	if err != nil {
		_ = database.Close()
		return nil, err
	}
	s := &session{userID: userID, db: database, dbPath: path, createdAt: now, runtime: runtime}
	m.sessions[userID] = s
	log.Printf("[DEMO] session_started user_id=%d started_at=%s", userID, now.Format(time.RFC3339))
	return s, nil
}

func (m *manager) setInvite(userID int64, invite string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.sessions[userID]; s != nil {
		s.invite = invite
	}
}

func (m *manager) expired(now time.Time) []*session {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []*session
	for userID, s := range m.sessions {
		if !now.Before(s.createdAt.Add(m.cfg.SessionTTL)) {
			delete(m.sessions, userID)
			result = append(result, s)
		}
	}
	return result
}

func ensureTemplate(ctx context.Context, path string) error {
	_, statErr := os.Stat(path)
	created := os.IsNotExist(statErr)
	database, err := db.Open(path)
	if err != nil {
		return err
	}
	defer database.Close()
	if created {
		if err := database.SetDefaultLanguage(ctx, "en"); err != nil {
			return err
		}
	}
	if err := database.SeedDemoData(ctx); err != nil {
		return err
	}
	return database.Checkpoint(ctx)
}

func loadConfig() (config, error) {
	ownerID, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("OWNER_ID")), 10, 64)
	if err != nil || ownerID <= 0 {
		return config{}, fmt.Errorf("OWNER_ID must be a positive Telegram user ID")
	}
	ttl, err := time.ParseDuration(defaultValue(os.Getenv("DEMO_SESSION_TTL"), "30m"))
	if err != nil || ttl <= 0 {
		return config{}, fmt.Errorf("DEMO_SESSION_TTL must be a positive duration")
	}
	cfg := config{
		Token: os.Getenv("BOT_TOKEN"), ChannelID: os.Getenv("PRIVATE_CHANNEL_ID"), OwnerID: ownerID,
		DebugLog:     parseBool(os.Getenv("DEBUG_LOG")),
		TemplatePath: defaultValue(os.Getenv("DEMO_TEMPLATE_DB_PATH"), "./data/demo-template.db"), SessionsDir: defaultValue(os.Getenv("DEMO_SESSIONS_DIR"), "./data/demo-sessions"), SessionTTL: ttl,
		Plans: map[string]string{"1m": defaultValue(os.Getenv("DEMO_PLAN_1M"), "10"), "3m": defaultValue(os.Getenv("DEMO_PLAN_3M"), "20"), "6m": defaultValue(os.Getenv("DEMO_PLAN_6M"), "30")},
	}
	if cfg.Token == "" || cfg.ChannelID == "" || cfg.TemplatePath == "" || cfg.SessionsDir == "" {
		return config{}, fmt.Errorf("BOT_TOKEN and PRIVATE_CHANNEL_ID are required")
	}
	return cfg, nil
}

func parseBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func redactSecret(value, secret string) string {
	if strings.TrimSpace(secret) == "" {
		return value
	}
	return strings.ReplaceAll(value, secret, "<BOT_TOKEN>")
}

func checkpointTemplate(ctx context.Context, path string) error {
	database, err := db.Open(path)
	if err != nil {
		return err
	}
	defer database.Close()
	return database.Checkpoint(ctx)
}

func defaultValue(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func (a *App) send(chatID int64, value string, markup models.ReplyMarkup) {
	_, _ = a.bot.SendMessage(context.Background(), &tgbot.SendMessageParams{ChatID: chatID, Text: value, ReplyMarkup: markup})
}

func (a *App) sendHTML(chatID int64, value string, markup models.ReplyMarkup) {
	_, _ = a.bot.SendMessage(context.Background(), &tgbot.SendMessageParams{ChatID: chatID, Text: value, ParseMode: models.ParseModeHTML, ReplyMarkup: markup})
}

func (a *App) editOrSendHTML(chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	_, err := a.bot.EditMessageText(context.Background(), &tgbot.EditMessageTextParams{ChatID: chatID, MessageID: messageID, Text: value, ParseMode: models.ParseModeHTML, ReplyMarkup: markup})
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "message is not modified") {
		_, _ = a.bot.DeleteMessage(context.Background(), &tgbot.DeleteMessageParams{ChatID: chatID, MessageID: messageID})
		a.sendHTML(chatID, value, markup)
	}
}

func (a *App) demoLanguage(ctx context.Context, s *session, telegramLanguage string) string {
	lang, err := s.db.UserLanguage(ctx, s.userID)
	if err == nil && text.IsSupported(lang) {
		return lang
	}
	return text.ResolveTelegramLanguage(telegramLanguage, "en")
}

func planKeyboard(plans map[string]string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{{{Text: "1 month demo", CallbackData: "demo:plan:1m"}}, {{Text: "3 months demo", CallbackData: "demo:plan:3m"}}, {{Text: "6 months demo", CallbackData: "demo:plan:6m"}}}}
}

func paymentKeyboard(slug string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{{{Text: "Pay with Gift Card (Demo)", CallbackData: "demo:gift:" + slug}}, {{Text: "Pay with Telegram Stars (Demo)", CallbackData: "demo:stars:" + slug}}, {{Text: "Main menu", CallbackData: "demo:menu"}}}}
}

func confirmKeyboard(method, slug string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: "Confirm demo payment", CallbackData: "demo:confirm:" + method + ":" + slug}},
		{{Text: "Main menu", CallbackData: "demo:menu"}},
	}}
}

func usdtDemoKeyboard(lang, slug string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: text.Button(lang, text.ButtonOpenWallet), CallbackData: "demo:usdt:wallet:" + slug}},
		{{Text: text.Button(lang, text.ButtonCheckPayment), CallbackData: "demo:confirm:usdt:" + slug}},
		{{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"}},
	}}
}

func starsDemoKeyboard(lang, slug, amount string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: starsDemoPayButton(lang, amount), CallbackData: "demo:confirm:stars:" + slug}},
	}}
}

func starsDemoPaymentText(lang, slug, amount string) string {
	title := text.Message(lang, text.MessageStarsInvoiceTitle, demoPlanLabel(lang, slug))
	description := text.Message(lang, text.MessageStarsInvoiceDescription)
	switch lang {
	case string(text.AR):
		return fmt.Sprintf("⭐ <b>%s</b>\n\n%s\n\nالمبلغ: <b>%s ⭐</b>", title, description, amount)
	case string(text.DE):
		return fmt.Sprintf("⭐ <b>%s</b>\n\n%s\n\nBetrag: <b>%s ⭐</b>", title, description, amount)
	case string(text.ES):
		return fmt.Sprintf("⭐ <b>%s</b>\n\n%s\n\nImporte: <b>%s ⭐</b>", title, description, amount)
	case string(text.FR):
		return fmt.Sprintf("⭐ <b>%s</b>\n\n%s\n\nMontant : <b>%s ⭐</b>", title, description, amount)
	default:
		return fmt.Sprintf("⭐ <b>%s</b>\n\n%s\n\nAmount: <b>%s ⭐</b>", title, description, amount)
	}
}

func starsDemoPayButton(lang, amount string) string {
	switch lang {
	case string(text.AR):
		return fmt.Sprintf("⭐ دفع %s نجمة", amount)
	case string(text.DE):
		return fmt.Sprintf("⭐ %s Stars bezahlen", amount)
	case string(text.ES):
		return fmt.Sprintf("⭐ Pagar %s Stars", amount)
	case string(text.FR):
		return fmt.Sprintf("⭐ Payer %s Stars", amount)
	default:
		return fmt.Sprintf("⭐ Pay %s Stars", amount)
	}
}

func usdtDemoPaymentText(lang, slug, amount string, userID int64) string {
	address := "UQBA7D0VvGQ5MzDnKj8nF3pYx6tR2cW9aH4sL1eJ0uI5oPkQ"
	digest := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", userID, slug)))
	comment := fmt.Sprintf("SGB-%d-%s", userID, strings.ToUpper(hex.EncodeToString(digest[:3])))
	return text.Message(lang, text.MessageUSDTPaymentInstructions, demoPlanLabel(lang, slug), amount, address, comment)
}

func demoPlanLabel(lang, slug string) string {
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

func adminKeyboard() models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: "Subscription options", CallbackData: "demo:admin:plans"}},
		{{Text: "Test customer flow", CallbackData: "demo:admin:customer"}},
	}}
}

func adminBackKeyboard() models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: "Back to Admin Dashboard", CallbackData: "demo:admin:menu"}},
	}}
}
