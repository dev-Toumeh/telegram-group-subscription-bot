package bot

import (
	"fmt"
	"strings"

	"github.com/go-telegram/bot/models"

	applogging "wiki-subscription/internal/shared/logging"
)

func (a *App) logIncomingMessage(update *models.Update) {
	if !a.cfg.DebugLog || update == nil || update.Message == nil {
		return
	}
	message := update.Message
	fromID := int64(0)
	username := ""
	if message.From != nil {
		fromID = message.From.ID
		username = message.From.Username
	}
	kind := "message"
	value := message.Text
	if message.Video != nil {
		kind = "video"
		value = message.Video.FileID
	} else if len(message.Photo) > 0 {
		kind = "photo"
		value = message.Photo[len(message.Photo)-1].FileID
	}
	applogging.Eventf("[TELEGRAM] incoming update_id=%d chat=%d user=%d username=%s kind=%s text=%q", update.ID, message.Chat.ID, fromID, username, kind, value)
}

func (a *App) logCallback(update *models.Update, handler string) {
	if !a.cfg.DebugLog || update == nil || update.CallbackQuery == nil {
		return
	}
	query := update.CallbackQuery
	chatID := int64(0)
	messageID := 0
	if query.Message.Message != nil {
		chatID = query.Message.Message.Chat.ID
		messageID = query.Message.Message.ID
	}
	applogging.Eventf("[TELEGRAM] callback handler=%s update_id=%d callback_id=%s chat=%d message=%d user=%d username=%s data=%q", handler, update.ID, query.ID, chatID, messageID, query.From.ID, query.From.Username, query.Data)
}

func (a *App) logTelegram(method string, chatID int64, messageID int, text string, markup models.ReplyMarkup, err error) {
	if !a.cfg.DebugLog && err == nil {
		return
	}
	status := "success"
	if err != nil {
		status = "error"
		if isExpectedTelegramEditMismatch(method, err) {
			status = "warning"
		}
	}
	applogging.Eventf("[TELEGRAM] outgoing method=%s status=%s chat=%d message=%d text=%q markup=%s error=%v", method, status, chatID, messageID, text, markupSummary(markup), err)
}

func isExpectedTelegramEditMismatch(method string, err error) bool {
	if err == nil || !strings.HasPrefix(method, "EditMessage") {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "there is no text in the message to edit")
}

func (a *App) logCallbackAnswer(method string, callbackID string, text string, err error) {
	if !a.cfg.DebugLog && err == nil {
		return
	}
	status := "success"
	if err != nil {
		status = "error"
	}
	applogging.Eventf("[TELEGRAM] outgoing method=%s status=%s callback_id=%s text=%q error=%v", method, status, callbackID, text, err)
}

func markupSummary(markup models.ReplyMarkup) string {
	if markup == nil {
		return "nil"
	}
	keyboard, ok := markup.(*models.InlineKeyboardMarkup)
	if !ok {
		return fmt.Sprintf("%T", markup)
	}
	rows := make([]string, 0, len(keyboard.InlineKeyboard))
	for _, row := range keyboard.InlineKeyboard {
		buttons := make([]string, 0, len(row))
		for _, button := range row {
			buttons = append(buttons, fmt.Sprintf("%s=>%s", button.Text, button.CallbackData))
		}
		rows = append(rows, "["+strings.Join(buttons, ", ")+"]")
	}
	return strings.Join(rows, " ")
}
