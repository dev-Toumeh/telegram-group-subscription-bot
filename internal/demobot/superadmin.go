package demobot

import (
	"context"
	"fmt"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/db"
	"wiki-subscription/internal/text"
)

func (a *App) handleSuperadminMessage(ctx context.Context, update *models.Update) bool {
	message := update.Message
	if message == nil || message.From == nil {
		return false
	}
	if strings.TrimSpace(message.Text) == "/superadmin" {
		if !a.isSuperadmin(message.From.ID) {
			a.send(message.Chat.ID, "This command is available only to the demo owner.", nil)
			return true
		}
		if database, err := a.openTemplate(ctx); err == nil {
			_ = database.SetSetting(ctx, superadminPendingVideoKey(message.From.ID), "")
			_ = database.SetSetting(ctx, superadminPendingTextKey(message.From.ID), "")
			_ = database.Close()
		}
		a.send(message.Chat.ID, "Demo Template Superadmin\n\nChanges apply only to sessions created after this update.", superadminMenu())
		return true
	}
	if !a.isSuperadmin(message.From.ID) {
		return false
	}

	database, err := a.openTemplate(ctx)
	if err != nil {
		a.send(message.Chat.ID, "The demo template database is unavailable.", nil)
		return true
	}
	defer database.Close()

	videoKey, err := database.Setting(ctx, superadminPendingVideoKey(message.From.ID), "")
	if err != nil || videoKey == "" {
		textKey, textErr := database.Setting(ctx, superadminPendingTextKey(message.From.ID), "")
		if textErr != nil || textKey == "" {
			return false
		}
		if strings.HasPrefix(strings.TrimSpace(message.Text), "/") || strings.TrimSpace(message.Text) == "" {
			a.send(message.Chat.ID, "Send the text for the selected language, or use /superadmin to cancel.", nil)
			return true
		}
		if err := saveTemplateValue(ctx, database, textKey, strings.TrimSpace(message.Text)); err != nil {
			a.send(message.Chat.ID, "Could not save the template text. Please try again.", nil)
			return true
		}
		_ = database.SetSetting(ctx, superadminPendingTextKey(message.From.ID), "")
		_ = database.Checkpoint(ctx)
		a.send(message.Chat.ID, "✅ Default template text saved. Future demo sessions will use it.", superadminMenu())
		return true
	}

	if message.Video == nil {
		a.send(message.Chat.ID, "Send a video for the selected language, or use /superadmin to cancel.", nil)
		return true
	}
	if err := saveTemplateValue(ctx, database, videoKey, message.Video.FileID); err != nil {
		a.send(message.Chat.ID, "Could not save the template video. Please try again.", nil)
		return true
	}
	_ = database.SetSetting(ctx, superadminPendingVideoKey(message.From.ID), "")
	_ = database.Checkpoint(ctx)
	a.send(message.Chat.ID, "✅ Default template video saved. Future demo sessions will use it.", superadminMenu())
	return true
}

func (a *App) handleSuperadminCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	query := update.CallbackQuery
	chatID := query.Message.Message.Chat.ID
	if !a.isSuperadmin(query.From.ID) {
		a.send(chatID, "This menu is available only to the demo owner.", nil)
		_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{CallbackQueryID: query.ID})
		return
	}

	data := query.Data
	switch {
	case data == "superadmin:menu":
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Demo Template Superadmin\n\nChanges apply only to sessions created after this update.", superadminMenu())
	case data == "superadmin:advertisement":
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Update default advertisement content.", superadminAdvertisementMenu())
	case data == "superadmin:advertisement:video":
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Choose the language for the advertisement video.", superadminLanguageMenu("superadmin:advertisement:video:", "superadmin:advertisement"))
	case data == "superadmin:advertisement:text":
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Choose the language for the advertisement text.", superadminLanguageMenu("superadmin:advertisement:text:", "superadmin:advertisement"))
	case strings.HasPrefix(data, "superadmin:advertisement:video:"):
		a.beginSuperadminInput(ctx, chatID, query.From.ID, strings.TrimPrefix(data, "superadmin:advertisement:video:"), "promotional_video", true)
	case strings.HasPrefix(data, "superadmin:advertisement:text:"):
		a.beginSuperadminInput(ctx, chatID, query.From.ID, strings.TrimPrefix(data, "superadmin:advertisement:text:"), "landing_page_description", false)
	case data == "superadmin:purchase":
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Update default gift-card purchase content.", superadminPurchaseMenu())
	case data == "superadmin:purchase:video":
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Choose the language for the shared purchase video.", superadminLanguageMenu("superadmin:purchase:video:", "superadmin:purchase"))
	case strings.HasPrefix(data, "superadmin:purchase:video:"):
		a.beginSuperadminInput(ctx, chatID, query.From.ID, strings.TrimPrefix(data, "superadmin:purchase:video:"), "purchase_video", true)
	case data == "superadmin:purchase:text":
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Choose the subscription duration for the purchase text.", superadminPlanMenu())
	case strings.HasPrefix(data, "superadmin:purchase:text:plan:"):
		slug := strings.TrimPrefix(data, "superadmin:purchase:text:plan:")
		a.editSuperadmin(ctx, chatID, query.Message.Message.ID, "Choose the language for the "+slug+" purchase text.", superadminLanguageMenu("superadmin:purchase:text:"+slug+":", "superadmin:purchase:text"))
	case strings.HasPrefix(data, "superadmin:purchase:text:"):
		parts := strings.Split(strings.TrimPrefix(data, "superadmin:purchase:text:"), ":")
		if len(parts) == 2 {
			a.beginSuperadminInput(ctx, chatID, query.From.ID, parts[1], "plan_"+parts[0]+"_gift_card_description", false)
		}
	}
	_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{CallbackQueryID: query.ID})
}

func (a *App) beginSuperadminInput(ctx context.Context, chatID, userID int64, lang, key string, video bool) {
	if !text.IsSupported(lang) {
		a.send(chatID, "Unsupported language.", nil)
		return
	}
	database, err := a.openTemplate(ctx)
	if err != nil {
		a.send(chatID, "The demo template database is unavailable.", nil)
		return
	}
	defer database.Close()
	target := key + ":" + lang
	if video {
		_ = database.SetSetting(ctx, superadminPendingTextKey(userID), "")
		_ = database.SetSetting(ctx, superadminPendingVideoKey(userID), target)
		a.send(chatID, "Send the "+languageName(lang)+" video now.", nil)
		return
	}
	_ = database.SetSetting(ctx, superadminPendingVideoKey(userID), "")
	_ = database.SetSetting(ctx, superadminPendingTextKey(userID), target)
	a.send(chatID, "Send the "+languageName(lang)+" text now. It will be saved exactly as entered; no automatic translation is used.", nil)
}

func (a *App) openTemplate(ctx context.Context) (*db.DB, error) {
	return db.Open(a.cfg.TemplatePath)
}

func (a *App) isSuperadmin(userID int64) bool { return userID == a.cfg.OwnerID }

func saveTemplateValue(ctx context.Context, database *db.DB, key, value string) error {
	if err := database.SetSetting(ctx, key, value); err != nil {
		return err
	}
	if strings.HasSuffix(key, ":en") {
		return database.SetSetting(ctx, strings.TrimSuffix(key, ":en"), value)
	}
	return nil
}

func superadminPendingVideoKey(userID int64) string {
	return fmt.Sprintf("superadmin:pending_video:%d", userID)
}
func superadminPendingTextKey(userID int64) string {
	return fmt.Sprintf("superadmin:pending_text:%d", userID)
}

func (a *App) editSuperadmin(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{ChatID: chatID, MessageID: messageID, Text: value, ReplyMarkup: markup})
	if err != nil {
		a.send(chatID, value, markup)
	}
}

func superadminMenu() models.ReplyMarkup {
	return inline("Advertisement content", "superadmin:advertisement", "Gift-card purchase content", "superadmin:purchase")
}

func superadminAdvertisementMenu() models.ReplyMarkup {
	return inline("Update advertisement video", "superadmin:advertisement:video", "Update advertisement text", "superadmin:advertisement:text", "Back", "superadmin:menu")
}

func superadminPurchaseMenu() models.ReplyMarkup {
	return inline("Update purchase video", "superadmin:purchase:video", "Update purchase text", "superadmin:purchase:text", "Back", "superadmin:menu")
}

func superadminPlanMenu() models.ReplyMarkup {
	return inline("1 month", "superadmin:purchase:text:plan:1m", "3 months", "superadmin:purchase:text:plan:3m", "6 months", "superadmin:purchase:text:plan:6m", "Back", "superadmin:purchase")
}

func superadminLanguageMenu(prefix, back string) models.ReplyMarkup {
	buttons := make([]models.InlineKeyboardButton, 0, len(text.SupportedLanguageCodes()))
	for _, lang := range text.SupportedLanguageCodes() {
		buttons = append(buttons, models.InlineKeyboardButton{Text: languageName(lang), CallbackData: prefix + lang})
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{buttons[0:2], buttons[2:4], {buttons[4]}, {{Text: "Back", CallbackData: back}}}}
}

func inline(values ...string) models.ReplyMarkup {
	rows := make([][]models.InlineKeyboardButton, 0, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		rows = append(rows, []models.InlineKeyboardButton{{Text: values[i], CallbackData: values[i+1]}})
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func languageName(lang string) string {
	switch lang {
	case "en":
		return "English 🇬🇧"
	case "de":
		return "Deutsch 🇩🇪"
	case "ar":
		return "العربية 🇸🇦"
	case "es":
		return "Español 🇪🇸"
	case "fr":
		return "Français 🇫🇷"
	default:
		return lang
	}
}
