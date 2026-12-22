package demobot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/paymentvideo"
	applogging "wiki-subscription/internal/shared/logging"
)

func (a *App) editPaymentVideo(ctx context.Context, chatID int64, messageID int, method paymentvideo.Method, lang, caption string, markup models.ReplyMarkup, parseMode models.ParseMode) bool {
	asset, err := a.sessions.paymentVideos.Resolve(method, lang)
	if err != nil {
		applogging.Eventf("[PAYMENT_VIDEO] resolve_error method=%s language=%s error=%v", method, lang, err)
		return false
	}
	if asset.Fallback {
		applogging.Eventf("[PAYMENT_VIDEO] language_fallback method=%s requested=%s selected=%s", method, lang, asset.Language)
	}
	key := fmt.Sprintf("%s:%s:%s", method, asset.Language, asset.Fingerprint)
	if fileID := a.sessions.paymentVideoFileIDs.Get(key); fileID != "" {
		if _, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{ChatID: chatID, MessageID: messageID, Media: &models.InputMediaVideo{Media: fileID, Caption: caption, ParseMode: parseMode}, ReplyMarkup: markup}); err == nil {
			return true
		} else {
			applogging.Eventf("[PAYMENT_VIDEO] cached_file_id_rejected method=%s language=%s cause=%q", method, asset.Language, err)
		}
	}
	file, err := os.Open(asset.Path)
	if err != nil {
		applogging.Eventf("[PAYMENT_VIDEO] open_error method=%s language=%s path=%q error=%v", method, asset.Language, asset.Path, err)
		return false
	}
	message, editErr := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{ChatID: chatID, MessageID: messageID, Media: &models.InputMediaVideo{Media: "attach://" + filepath.Base(asset.Path), MediaAttachment: file, Caption: caption, ParseMode: parseMode, SupportsStreaming: true}, ReplyMarkup: markup})
	_ = file.Close()
	if editErr != nil {
		applogging.Eventf("[PAYMENT_VIDEO] render_error method=%s language=%s path=%q error=%v", method, asset.Language, asset.Path, editErr)
		return false
	}
	if message != nil && message.Video != nil && message.Video.FileID != "" {
		a.sessions.paymentVideoFileIDs.Set(key, message.Video.FileID)
	}
	return true
}
