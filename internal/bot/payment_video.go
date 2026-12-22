package bot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/paymentvideo"
	applogging "wiki-subscription/internal/shared/logging"
)

func (a *App) replaceWithPaymentVideo(ctx context.Context, chatID int64, messageID int, method paymentvideo.Method, lang, caption string, markup models.ReplyMarkup, parseMode models.ParseMode) bool {
	if a.paymentVideos == nil {
		a.paymentVideos = paymentvideo.New(os.Getenv("PAYMENT_VIDEOS_DIR"))
	}
	asset, err := a.paymentVideos.Resolve(method, lang)
	if err != nil {
		applogging.Eventf("[PAYMENT_VIDEO] resolve_error method=%s language=%s error=%v", method, lang, err)
		return false
	}
	if asset.Fallback {
		applogging.Eventf("[PAYMENT_VIDEO] language_fallback method=%s requested=%s selected=%s", method, lang, asset.Language)
	}

	cacheKey := fmt.Sprintf("payment_video_file_id:%s:%s:%s", method, asset.Language, asset.Fingerprint)
	fileID, cacheErr := a.cachedVideoFileID(ctx, cacheKey)
	if cacheErr != nil {
		applogging.Eventf("[PAYMENT_VIDEO] cache_lookup_error method=%s language=%s error=%v", method, asset.Language, cacheErr)
	}
	if fileID != "" {
		if _, editErr := a.editPaymentVideo(ctx, chatID, messageID, fileID, nil, caption, markup, parseMode); editErr == nil {
			return true
		} else {
			applogging.Eventf("[PAYMENT_VIDEO] cached_file_id_rejected method=%s language=%s cause=%q", method, asset.Language, editErr)
		}
	}

	file, openErr := os.Open(asset.Path)
	if openErr != nil {
		applogging.Eventf("[PAYMENT_VIDEO] open_error method=%s language=%s path=%q error=%v", method, asset.Language, asset.Path, openErr)
		return false
	}
	message, editErr := a.editPaymentVideo(ctx, chatID, messageID, "attach://"+filepath.Base(asset.Path), file, caption, markup, parseMode)
	closeErr := file.Close()
	if editErr != nil {
		applogging.Eventf("[PAYMENT_VIDEO] render_error method=%s language=%s path=%q error=%v", method, asset.Language, asset.Path, editErr)
		return false
	}
	if closeErr != nil {
		applogging.Eventf("[PAYMENT_VIDEO] close_error method=%s language=%s path=%q error=%v", method, asset.Language, asset.Path, closeErr)
	}
	if message == nil || message.Video == nil || message.Video.FileID == "" {
		applogging.Eventf("[PAYMENT_VIDEO] cache_response_error method=%s language=%s error=Telegram response did not contain a video file ID", method, asset.Language)
		return true
	}
	if err := a.cacheVideoFileID(ctx, cacheKey, message.Video.FileID); err != nil {
		applogging.Eventf("[PAYMENT_VIDEO] cache_save_error method=%s language=%s error=%v", method, asset.Language, err)
	}
	return true
}

func (a *App) cachedVideoFileID(ctx context.Context, key string) (string, error) {
	if a.paymentVideoFileIDs != nil {
		return a.paymentVideoFileIDs.Get(key), nil
	}
	return a.db.Setting(ctx, key, "")
}

func (a *App) cacheVideoFileID(ctx context.Context, key, fileID string) error {
	if a.paymentVideoFileIDs != nil {
		a.paymentVideoFileIDs.Set(key, fileID)
		return nil
	}
	return a.db.SetSetting(ctx, key, fileID)
}

func (a *App) replacePaymentTextFallback(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup, parseMode models.ParseMode) {
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{ChatID: chatID, MessageID: messageID, Text: value, ParseMode: parseMode, ReplyMarkup: markup})
	a.logTelegram("EditMessageText(payment_video_fallback)", chatID, messageID, value, markup, err)
	if err == nil || strings.Contains(strings.ToLower(err.Error()), "message is not modified") {
		return
	}
	if _, deleteErr := a.bot.DeleteMessage(ctx, &tgbot.DeleteMessageParams{ChatID: chatID, MessageID: messageID}); deleteErr != nil {
		applogging.Eventf("[PAYMENT_VIDEO] fallback_delete_error chat=%d message=%d error=%v", chatID, messageID, deleteErr)
	}
	_, sendErr := a.bot.SendMessage(ctx, &tgbot.SendMessageParams{ChatID: chatID, Text: value, ParseMode: parseMode, ReplyMarkup: markup})
	a.logTelegram("SendMessage(payment_video_fallback)", chatID, 0, value, markup, sendErr)
}

func (a *App) editPaymentVideo(ctx context.Context, chatID int64, messageID int, media string, attachment *os.File, caption string, markup models.ReplyMarkup, parseMode models.ParseMode) (*models.Message, error) {
	message, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{
		ChatID:    chatID,
		MessageID: messageID,
		Media: &models.InputMediaVideo{
			Media:             media,
			MediaAttachment:   attachment,
			Caption:           caption,
			ParseMode:         parseMode,
			SupportsStreaming: true,
		},
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageMedia(payment_video)", chatID, messageID, caption, markup, err)
	return message, err
}
