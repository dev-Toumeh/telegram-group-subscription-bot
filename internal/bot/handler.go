package bot

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/db"
	paymentflow "wiki-subscription/internal/payment"
	"wiki-subscription/internal/text"
)

func (a *App) handleMessage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.From == nil {
		return
	}
	a.logIncomingMessage(update)

	user := update.Message.From
	lang := a.langFor(ctx, user)
	_ = a.db.UpsertUser(ctx, db.User{
		TelegramID:   user.ID,
		Username:     user.Username,
		FirstName:    user.FirstName,
		LastName:     user.LastName,
		LanguageCode: lang,
	})

	command := strings.TrimSpace(update.Message.Text)
	switch command {
	case "/start", "/user":
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		if !a.isAdmin(user) {
			_ = a.db.RecordStart(ctx, user.ID)
		}
		a.sendPromo(ctx, update.Message.Chat.ID, lang)
		return
	case "/admin":
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		_ = a.clearAdminPending(ctx, user.ID)
		if !a.isAdmin(user) {
			a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAdminOnly), nil)
			return
		}
		a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAdminMenu), adminKeyboard(lang))
		return
	case "/test":
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		a.sendPromo(ctx, update.Message.Chat.ID, lang)
		return
	}

	if attempt, err := a.flow.Attempt(ctx, user.ID); err == nil {
		switch attempt.Status {
		case "awaiting_reference":
			lang := a.langFor(ctx, user)
			value := strings.TrimSpace(update.Message.Text)
			if _, err := paymentflow.ValidateGiftCode(value); err == nil {
				if a.sendKnownReferenceFailure(ctx, update.Message.Chat.ID, lang, attempt) {
					return
				}
				a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageGiftCodeBeforeVerify), codePromptKeyboard(lang))
				return
			}

			plan, result, err := a.flow.HandleReference(ctx, user.ID, value)
			if err != nil {
				switch {
				case errors.Is(err, paymentflow.ErrVerifyLimitHit):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerifyLimitHit), backToMainMenuKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrInvalidLimitHit):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageInvalidLimitHit), backToMainMenuKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrInvalidGiftCodePattern):
					a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerificationCodeInvalid), codePromptKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrUnsupportedToken):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageUnsupportedToken, result.Token), backToMainMenuKeyboard(lang))
					return
				case errors.Is(err, paymentflow.ErrAmountTooLow):
					a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAmountTooLow, result.Amount, plan.AmountUSDC), backToMainMenuKeyboard(lang))
					return
				}
				a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageReferenceInvalid), codePromptKeyboard(lang))
				return
			}
			a.sendGiftCodeHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessagePromptSendCode, result.Token, result.Amount), backToMainMenuKeyboard(lang))
			return
		case "awaiting_code_prompt":
			lang := a.langFor(ctx, user)
			value := strings.TrimSpace(update.Message.Text)
			if _, err := paymentflow.ValidateGiftCode(value); err != nil {
				a.sendGiftCodeHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageGiftCodeInvalid), backToMainMenuKeyboard(lang))
				return
			}
			if err := a.flow.EnableCodeEntry(ctx, user.ID); err != nil {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
				return
			}
			a.handleGiftCode(ctx, update.Message.Chat.ID, user.ID, lang, value)
			return
		case "awaiting_code":
			lang := a.langFor(ctx, user)
			value := strings.TrimSpace(update.Message.Text)
			if paymentflow.IsNumericVerificationCode(value) {
				plan, result, err := a.flow.HandleVerificationCode(ctx, user.ID, value)
				if err != nil {
					switch {
					case errors.Is(err, paymentflow.ErrVerifyLimitHit):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerifyLimitHit), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrInvalidLimitHit):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageInvalidLimitHit), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrUnsupportedToken):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageUnsupportedToken, result.Token), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrAmountTooLow):
						a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageAmountTooLow, result.Amount, plan.AmountUSDC), backToMainMenuKeyboard(lang))
					case errors.Is(err, paymentflow.ErrInvalidGiftCodePattern):
						a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVerificationCodeInvalid), codePromptKeyboard(lang))
					default:
						a.sendVerificationHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageReferenceInvalid), codePromptKeyboard(lang))
					}
					return
				}
				a.sendGiftCodeHelp(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageSendRedeemCode, result.Token, result.Amount), backToMainMenuKeyboard(lang))
				return
			}
			a.handleGiftCode(ctx, update.Message.Chat.ID, user.ID, lang, value)
			return
		}
	}

	if a.isAdmin(user) {
		if pending, _ := a.pendingTextKey(ctx, user.ID); pending != "" {
			value := strings.TrimSpace(update.Message.Text)
			if err := a.savePendingTextSetting(ctx, pending, value); err != nil {
				a.sendText(ctx, update.Message.Chat.ID, err.Error(), adminReturnKeyboard(lang))
				return
			}
			_ = a.setPendingTextKey(ctx, user.ID, "")
			a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageSubscriptionOptionSaved), adminReturnKeyboard(lang))
			return
		}

		if pending, _ := a.pendingImageKey(ctx, user.ID); pending != "" {
			if len(update.Message.Photo) == 0 {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageExpectedImage), cancelAdminFlowKeyboard(lang))
				return
			}
			fileID := update.Message.Photo[len(update.Message.Photo)-1].FileID
			if err := a.setImageSetting(ctx, pending, fileID); err != nil {
				a.sendText(ctx, update.Message.Chat.ID, fmt.Sprintf("error: %v", err), cancelAdminFlowKeyboard(lang))
				return
			}
			_ = a.setPendingImageKey(ctx, user.ID, "")
			if pending == "verification_code_image" {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageImageSavedVerification), guidedImagesKeyboard(lang))
			} else {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageImageSavedGiftCode), guidedImagesKeyboard(lang))
			}
			return
		}

		if pending, _ := a.pendingVideoKey(ctx, user.ID); pending != "" {
			if update.Message.Video == nil {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageExpectedVideo), cancelAdminFlowKeyboard(lang))
				return
			}
			if err := a.setMediaSetting(ctx, pending, update.Message.Video.FileID); err != nil {
				a.sendText(ctx, update.Message.Chat.ID, fmt.Sprintf("error: %v", err), cancelAdminFlowKeyboard(lang))
				return
			}
			_ = a.setPendingVideoKey(ctx, user.ID, "")
			if pending == "promotional_video" {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVideoSavedPromo), videoKeyboard(lang))
			} else {
				a.sendText(ctx, update.Message.Chat.ID, text.Message(lang, text.MessageVideoSavedPurchase), videoKeyboard(lang))
			}
			return
		}
	}

	a.sendPromo(ctx, update.Message.Chat.ID, lang)
}

func (a *App) handleGiftCode(ctx context.Context, chatID int64, userID int64, lang, value string) {
	outcome, err := a.flow.HandleCode(ctx, userID, value, a.bot)
	if err != nil {
		if errors.Is(err, paymentflow.ErrRedeemLimitHit) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemLimitHit), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrInvalidLimitHit) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInvalidLimitHit), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrInvalidGiftCodePattern) {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageGiftCodeInvalid), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrUnsupportedToken) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageUnsupportedToken, outcome.Token), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrAmountTooLow) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageAmountTooLow, outcome.Amount, outcome.RequiredAmount), backToMainMenuKeyboard(lang))
			return
		}
		if errors.Is(err, paymentflow.ErrInviteLink) {
			a.sendText(ctx, chatID, text.Message(lang, text.MessageInviteLinkFailed, outcome.ExpiresAt.Format("2006-01-02")), backToMainMenuKeyboard(lang))
			return
		}
		a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageRedeemFailed), backToMainMenuKeyboard(lang))
		return
	}
	a.sendText(ctx, chatID, text.Message(lang, text.MessageRedeemSuccess, outcome.InviteLink, outcome.ExpiresAt.Format("2006-01-02")), nil)
}

func (a *App) handleMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "menu")

	user := &update.CallbackQuery.From
	lang := a.langFor(ctx, user)
	if update.CallbackQuery.Data == "menu:main" {
		_ = a.db.ClearPaymentAttempt(ctx, user.ID)
		a.replaceWithPromo(ctx, update.CallbackQuery.Message.Message.Chat.ID, update.CallbackQuery.Message.Message.ID, lang)
	}

	_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "", err)
}

func (a *App) sendPromo(ctx context.Context, chatID int64, lang string) {
	if a.cfg.PromoVideoFileID != "" {
		_, err := a.bot.SendVideo(ctx, &tgbot.SendVideoParams{
			ChatID:      chatID,
			Video:       &models.InputFileString{Data: a.cfg.PromoVideoFileID},
			Caption:     text.Message(lang, text.MessagePromoDescription),
			ReplyMarkup: planKeyboard(lang),
		})
		a.logTelegram("SendVideo(promo)", chatID, 0, text.Message(lang, text.MessagePromoDescription), planKeyboard(lang), err)
		return
	}

	a.sendText(ctx, chatID, text.Message(lang, text.MessagePromoVideoMissing)+"\n\n"+text.Message(lang, text.MessagePromoDescription), planKeyboard(lang))
}

func (a *App) sendPurchaseInfo(ctx context.Context, chatID int64, lang, caption string, markup models.ReplyMarkup) {
	if a.cfg.PurchaseVideoFileID != "" {
		_, err := a.bot.SendVideo(ctx, &tgbot.SendVideoParams{
			ChatID:      chatID,
			Video:       &models.InputFileString{Data: a.cfg.PurchaseVideoFileID},
			Caption:     caption,
			ReplyMarkup: markup,
		})
		a.logTelegram("SendVideo(purchase)", chatID, 0, caption, markup, err)
		return
	}

	a.sendText(ctx, chatID, text.Message(lang, text.MessagePurchaseVideoMissing)+"\n\n"+caption, markup)
}

func (a *App) replaceWithPromo(ctx context.Context, chatID int64, messageID int, lang string) {
	if a.cfg.PromoVideoFileID != "" {
		_, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{
			ChatID:    chatID,
			MessageID: messageID,
			Media: &models.InputMediaVideo{
				Media:   a.cfg.PromoVideoFileID,
				Caption: text.Message(lang, text.MessagePromoDescription),
			},
			ReplyMarkup: planKeyboard(lang),
		})
		a.logTelegram("EditMessageMedia(promo)", chatID, messageID, text.Message(lang, text.MessagePromoDescription), planKeyboard(lang), err)
		return
	}

	value := text.Message(lang, text.MessagePromoVideoMissing) + "\n\n" + text.Message(lang, text.MessagePromoDescription)
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: planKeyboard(lang),
	})
	a.logTelegram("EditMessageText(promo)", chatID, messageID, value, planKeyboard(lang), err)
}

func (a *App) replaceWithPurchase(ctx context.Context, chatID int64, messageID int, lang, planSlug, caption string) {
	videoFileID := a.planPurchaseVideo(planSlug)
	if videoFileID != "" {
		_, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{
			ChatID:    chatID,
			MessageID: messageID,
			Media: &models.InputMediaVideo{
				Media:   videoFileID,
				Caption: caption,
			},
			ReplyMarkup: paymentKeyboard(lang),
		})
		a.logTelegram("EditMessageMedia(purchase)", chatID, messageID, caption, paymentKeyboard(lang), err)
		return
	}

	value := text.Message(lang, text.MessagePurchaseVideoMissing) + "\n\n" + caption
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: paymentKeyboard(lang),
	})
	a.logTelegram("EditMessageText(purchase)", chatID, messageID, value, paymentKeyboard(lang), err)
}

func (a *App) sendText(ctx context.Context, chatID int64, value string, markup models.ReplyMarkup) {
	_, err := a.bot.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      chatID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("SendMessage", chatID, 0, value, markup, err)
}

func (a *App) replaceAdminText(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(admin)", chatID, messageID, value, markup, err)
}

func (a *App) sendVerificationHelp(ctx context.Context, chatID int64, value string, markup models.ReplyMarkup) {
	a.sendImageText(ctx, chatID, a.cfg.VerificationImageID, value, markup)
}

func (a *App) sendGiftCodeHelp(ctx context.Context, chatID int64, value string, markup models.ReplyMarkup) {
	a.sendImageText(ctx, chatID, a.cfg.GiftCodeImageID, value, markup)
}

func (a *App) sendImageText(ctx context.Context, chatID int64, imageFileID, value string, markup models.ReplyMarkup) {
	if strings.TrimSpace(imageFileID) == "" {
		a.sendText(ctx, chatID, value, markup)
		return
	}

	_, err := a.bot.SendPhoto(ctx, &tgbot.SendPhotoParams{
		ChatID:      chatID,
		Photo:       &models.InputFileString{Data: imageFileID},
		Caption:     value,
		ReplyMarkup: markup,
	})
	a.logTelegram("SendPhoto", chatID, 0, value, markup, err)
}

func (a *App) replaceWithVerificationHelp(ctx context.Context, chatID int64, messageID int, value string, markup models.ReplyMarkup) {
	imageFileID := strings.TrimSpace(a.cfg.VerificationImageID)
	if imageFileID != "" {
		_, err := a.bot.EditMessageMedia(ctx, &tgbot.EditMessageMediaParams{
			ChatID:    chatID,
			MessageID: messageID,
			Media: &models.InputMediaPhoto{
				Media:   imageFileID,
				Caption: value,
			},
			ReplyMarkup: markup,
		})
		a.logTelegram("EditMessageMedia(verification)", chatID, messageID, value, markup, err)
		return
	}

	_, err := a.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   messageID,
		Text:        value,
		ReplyMarkup: markup,
	})
	a.logTelegram("EditMessageText(verification)", chatID, messageID, value, markup, err)
}

func (a *App) handlePlan(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "plan")

	user := &update.CallbackQuery.From
	lang := a.langFor(ctx, user)
	chatID := update.CallbackQuery.Message.Message.Chat.ID
	_ = a.setPendingTextKey(ctx, user.ID, "")
	_ = a.setPendingVideoKey(ctx, user.ID, "")
	plan, err := a.flow.Start(ctx, user.ID, strings.TrimPrefix(update.CallbackQuery.Data, "plan:"))
	if err != nil {
		if strings.Contains(err.Error(), "plan amount missing") {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePlanAmountMissing), nil)
		} else {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
		}
	} else {
		slug := strings.TrimPrefix(update.CallbackQuery.Data, "plan:")
		a.replaceWithPurchase(ctx, chatID, update.CallbackQuery.Message.Message.ID, lang, slug, text.Message(lang, text.MessageSendReference, plan.AmountUSDC, giftStoreLinkForDisplay(a.planGiftStoreLink(slug))))
	}
	_, answerErr := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
		Text:            "OK",
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "OK", answerErr)
}

func (a *App) handlePaymentCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "payment")

	user := &update.CallbackQuery.From
	lang := a.langFor(ctx, user)
	chatID := update.CallbackQuery.Message.Message.Chat.ID

	switch update.CallbackQuery.Data {
	case "payment:send_code", "payment:start_code":
		attempt, err := a.flow.Attempt(ctx, user.ID)
		if err != nil {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
		} else if attempt.Status == "awaiting_reference" {
			if a.sendKnownReferenceFailure(ctx, chatID, lang, attempt) {
				break
			}
			a.sendVerificationHelp(ctx, chatID, text.Message(lang, text.MessageSendReferenceFirst), codePromptKeyboard(lang))
		} else if attempt.Status == "awaiting_code" {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
		} else if err := a.flow.EnableCodeEntry(ctx, user.ID); err != nil {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
		} else {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
		}
	case "payment:skip_verification":
		attempt, err := a.flow.Attempt(ctx, user.ID)
		if err != nil {
			a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), nil)
		} else if attempt.Status == "awaiting_reference" {
			if a.sendKnownReferenceFailure(ctx, chatID, lang, attempt) {
				break
			}
			if err := a.flow.EnableCodeEntryFromReference(ctx, user.ID); err != nil {
				a.sendText(ctx, chatID, text.Message(lang, text.MessagePaymentTryLater), backToMainMenuKeyboard(lang))
			} else {
				a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
			}
		} else if attempt.Status == "awaiting_code" {
			a.sendGiftCodeHelp(ctx, chatID, text.Message(lang, text.MessageSendGiftCodeDirect), backToMainMenuKeyboard(lang))
		}
	}

	_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "", err)
}

func (a *App) sendKnownReferenceFailure(ctx context.Context, chatID int64, lang string, attempt db.PaymentAttempt) bool {
	switch attempt.ErrorText {
	case "unsupported token":
		a.sendText(ctx, chatID, text.Message(lang, text.MessageUnsupportedToken, attempt.Token), backToMainMenuKeyboard(lang))
		return true
	case "amount too low":
		plan, _ := a.plans.Get(attempt.PlanSlug)
		a.sendText(ctx, chatID, text.Message(lang, text.MessageAmountTooLow, attempt.Amount, plan.AmountUSDC), backToMainMenuKeyboard(lang))
		return true
	default:
		return false
	}
}

func (a *App) handleAdminCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil || update.CallbackQuery.Message.Message == nil {
		return
	}
	a.logCallback(update, "admin")
	user := &update.CallbackQuery.From
	if !a.isAdmin(user) {
		_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            text.Message(a.langFor(ctx, user), text.MessageAdminOnly),
			ShowAlert:       true,
		})
		a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, text.Message(a.langFor(ctx, user), text.MessageAdminOnly), err)
		return
	}

	lang := a.langFor(ctx, user)
	chatID := update.CallbackQuery.Message.Message.Chat.ID
	messageID := update.CallbackQuery.Message.Message.ID
	data := update.CallbackQuery.Data

	switch {
	case data == "admin:menu":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageAdminMenu), adminKeyboard(lang))
	case data == "admin:cancel":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageAdminMenu), adminKeyboard(lang))
	case data == "admin:overview":
		report, err := a.analytics.SubscriptionOverview(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:revenue":
		report, err := a.analytics.RevenueOverview(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:purchases":
		report, err := a.analytics.PurchasesOverview(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:visits":
		report, err := a.analytics.VisitsReport(ctx, lang)
		if err != nil {
			report = fmt.Sprintf("error: %v", err)
		}
		a.replaceAdminText(ctx, chatID, messageID, report, adminReturnKeyboard(lang))
	case data == "admin:settings":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSettingsTitle), settingsKeyboard(lang))
	case data == "admin:settings:languages":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageLanguagesTitle), languageKeyboard(lang))
	case data == "admin:settings:guided_images":
		_ = a.clearAdminPending(ctx, user.ID)
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageGuidedImagesTitle), guidedImagesKeyboard(lang))
	case data == "admin:videos":
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageVideosPlaceholder), videoKeyboard(lang))
	case data == "admin:subscription_options":
		a.replaceAdminText(ctx, chatID, messageID, a.subscriptionOptionsText(lang), subscriptionOptionsKeyboard(lang))
	case strings.HasPrefix(data, "admin:subscription:plan:"):
		slug := strings.TrimPrefix(data, "admin:subscription:plan:")
		a.replaceAdminText(ctx, chatID, messageID, a.planSubscriptionOptionsText(lang, slug), planSubscriptionOptionsKeyboard(lang, slug))
	case strings.HasPrefix(data, "admin:subscription:price:"):
		slug := strings.TrimPrefix(data, "admin:subscription:price:")
		_ = a.setPendingTextKey(ctx, user.ID, planPriceSettingKey(slug))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPlanPrice), cancelAdminFlowKeyboard(lang))
	case strings.HasPrefix(data, "admin:subscription:video:"):
		slug := strings.TrimPrefix(data, "admin:subscription:video:")
		_ = a.setPendingVideoKey(ctx, user.ID, planSettingKey(slug, "purchase_video"))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPurchaseVideo), cancelAdminFlowKeyboard(lang))
	case strings.HasPrefix(data, "admin:subscription:gift_store_link:"):
		slug := strings.TrimPrefix(data, "admin:subscription:gift_store_link:")
		_ = a.setPendingTextKey(ctx, user.ID, planSettingKey(slug, "gift_store_link"))
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendGiftStoreLink), cancelAdminFlowKeyboard(lang))
	case data == "admin:image:verification":
		_ = a.clearAdminPending(ctx, user.ID)
		_ = a.setPendingImageKey(ctx, user.ID, "verification_code_image")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendVerificationImage), cancelAdminFlowKeyboard(lang))
	case data == "admin:image:gift_code":
		_ = a.clearAdminPending(ctx, user.ID)
		_ = a.setPendingImageKey(ctx, user.ID, "gift_code_image")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendGiftCodeImage), cancelAdminFlowKeyboard(lang))
	case data == "admin:language:ar":
		_ = a.db.SetDefaultLanguage(ctx, "ar")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageLanguageUpdatedAR), adminReturnKeyboard(lang))
	case data == "admin:language:en":
		_ = a.db.SetDefaultLanguage(ctx, "en")
		a.replaceAdminText(ctx, chatID, messageID, text.Message("en", text.MessageLanguageUpdatedEN), adminReturnKeyboard("en"))
	case data == "admin:video:promo":
		_ = a.setPendingVideoKey(ctx, user.ID, "promotional_video")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPromoVideo), cancelAdminFlowKeyboard(lang))
	case data == "admin:video:purchase":
		_ = a.setPendingVideoKey(ctx, user.ID, "purchase_video")
		a.replaceAdminText(ctx, chatID, messageID, text.Message(lang, text.MessageSendPurchaseVideo), cancelAdminFlowKeyboard(lang))
	}

	_, err := b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
	a.logCallbackAnswer("AnswerCallbackQuery", update.CallbackQuery.ID, "", err)
}

func (a *App) subscriptionOptionsText(lang string) string {
	return text.Message(lang, text.MessageSubscriptionOptions)
}

func (a *App) planSubscriptionOptionsText(lang, slug string) string {
	return text.Message(
		lang,
		text.MessagePlanSubscriptionOptions,
		planLabel(lang, slug),
		emptyDash(a.planPrice(slug)),
		configuredLabel(lang, a.planPurchaseVideo(slug) != ""),
		emptyDash(a.planGiftStoreLink(slug)),
	)
}

func (a *App) savePendingTextSetting(ctx context.Context, key, value string) error {
	switch key {
	case "plan_1m_usdc", "plan_3m_usdc", "plan_6m_usdc":
		if _, err := strconv.ParseFloat(value, 64); err != nil || strings.HasPrefix(value, "-") || value == "" {
			return fmt.Errorf("invalid price")
		}
	case "plan_1m_gift_store_link", "plan_3m_gift_store_link", "plan_6m_gift_store_link":
		if !strings.HasPrefix(value, "https://") && !strings.HasPrefix(value, "http://") {
			return fmt.Errorf("invalid link")
		}
	default:
		return fmt.Errorf("unknown setting")
	}
	return a.setSubscriptionOption(ctx, key, value)
}

func emptyDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func giftStoreLinkForDisplay(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func (a *App) planPrice(slug string) string {
	switch slug {
	case "1m":
		return a.cfg.Plan1MUSDC
	case "3m":
		return a.cfg.Plan3MUSDC
	case "6m":
		return a.cfg.Plan6MUSDC
	default:
		return ""
	}
}

func (a *App) planGiftStoreLink(slug string) string {
	if value := strings.TrimSpace(a.cfg.PlanGiftStoreLinks[slug]); value != "" {
		return value
	}
	return a.cfg.GiftStoreLink
}

func (a *App) planPurchaseVideo(slug string) string {
	if value := strings.TrimSpace(a.cfg.PlanPurchaseVideos[slug]); value != "" {
		return value
	}
	return a.cfg.PurchaseVideoFileID
}

func planPriceSettingKey(slug string) string {
	switch slug {
	case "1m":
		return "plan_1m_usdc"
	case "3m":
		return "plan_3m_usdc"
	case "6m":
		return "plan_6m_usdc"
	default:
		return ""
	}
}

func planLabel(lang, slug string) string {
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

func configuredLabel(lang string, configured bool) string {
	if configured {
		if lang == string(text.EN) {
			return "configured"
		}
		return "مضبوط"
	}
	if lang == string(text.EN) {
		return "not configured"
	}
	return "غير مضبوط"
}
