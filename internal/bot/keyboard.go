package bot

import (
	"fmt"

	"github.com/go-telegram/bot/models"

	"wiki-subscription/internal/text"
)

// gramPaymentEnabled keeps the completed Gram payment flow dormant until it is
// intentionally enabled again. Revert the dedicated hiding commit to restore it.
const gramPaymentEnabled = false

func planKeyboard(lang string, activeSubscription bool) models.ReplyMarkup {
	keyboard := [][]models.InlineKeyboardButton{
		[]models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonSubscribeOneMonth), CallbackData: "plan:1m"}},
		[]models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonSubscribeThreeMonths), CallbackData: "plan:3m"}},
		[]models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonSubscribeSixMonths), CallbackData: "plan:6m"}},
	}
	if activeSubscription {
		keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonManageSubscription), CallbackData: "menu:subscription"}})
	}
	keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonSettings), CallbackData: "menu:settings"}})
	return &models.InlineKeyboardMarkup{InlineKeyboard: keyboard}
}

func userSettingsKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonLanguages), CallbackData: "menu:settings:language"}},
			{{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"}},
		},
	}
}

func userLanguageKeyboard(lang string) models.ReplyMarkup {
	return languageSelectionKeyboard("menu:settings:language:", "menu:settings", lang)
}

func manageSubscriptionKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonRequestJoinLink), CallbackData: "menu:subscription:join"}},
			{{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"}},
		},
	}
}

func openPrivateChannelKeyboard(lang, link string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonOpenPrivateChannel), URL: link}},
			{{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"}},
		},
	}
}

func purchasedSubscriptionKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonManageSubscription), CallbackData: "menu:subscription"}},
			{{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"}},
		},
	}
}

func landingPageKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonPromotionalVideo), CallbackData: "admin:landing_page:promo_video"}},
			{{Text: text.Button(lang, text.ButtonLandingPageDescription), CallbackData: "admin:landing_page:description"}},
			{{Text: text.Button(lang, text.ButtonAdminMenu), CallbackData: "admin:menu"}},
		},
	}
}

func landingPagePromptKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonBack), CallbackData: "admin:landing_page"}},
		},
	}
}

func adminKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonSubscriptionOverview), CallbackData: "admin:overview"}},
			{{Text: text.Button(lang, text.ButtonRevenue), CallbackData: "admin:revenue"}},
			{{Text: text.Button(lang, text.ButtonPurchases), CallbackData: "admin:purchases"}},
			{{Text: text.Button(lang, text.ButtonVisitsAnalytics), CallbackData: "admin:visits"}},
			{{Text: text.Button(lang, text.ButtonManualLinks), CallbackData: "admin:manual_links"}},
			{{Text: text.Button(lang, text.ButtonSubscriptionOptions), CallbackData: "admin:subscription_options"}},
			{{Text: text.Button(lang, text.ButtonUpdateLandingPage), CallbackData: "admin:landing_page"}},
			{{Text: text.Button(lang, text.ButtonSettings), CallbackData: "admin:settings"}},
		},
	}
}

func paymentMethodKeyboard(lang, planSlug string, admin bool) models.ReplyMarkup {
	return paymentMethodKeyboardOptions(lang, planSlug, admin, true, false)
}

func paymentMethodKeyboardOptions(lang, planSlug string, admin, giftCardsEnabled, usdtEnabled bool) models.ReplyMarkup {
	keyboard := [][]models.InlineKeyboardButton{}
	if giftCardsEnabled {
		keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonPayGiftCard), CallbackData: "payment:gift_card:" + planSlug}})
	}
	if usdtEnabled {
		keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonPayUSDT), CallbackData: "payment:usdt:" + planSlug}})
	}
	keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonPayStars), CallbackData: "payment:stars:" + planSlug}})
	if admin && gramPaymentEnabled {
		keyboard = append(keyboard,
			[]models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonPayTelegramWallet), CallbackData: "payment:ton:" + planSlug}},
		)
	}
	keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"}})
	return &models.InlineKeyboardMarkup{InlineKeyboard: keyboard}
}

func tonPaymentKeyboard(lang, walletURL string) models.ReplyMarkup {
	return externalPaymentKeyboard(lang, walletURL, "payment:ton_check")
}

func usdtPaymentKeyboard(lang, walletURL string) models.ReplyMarkup {
	return externalPaymentKeyboard(lang, walletURL, "payment:usdt_check")
}

func externalPaymentKeyboard(lang, walletURL, checkCallback string) models.ReplyMarkup {
	keyboard := [][]models.InlineKeyboardButton{}
	if walletURL != "" {
		keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonOpenWallet), URL: walletURL}})
	}
	keyboard = append(keyboard,
		[]models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonCheckPayment), CallbackData: checkCallback}},
		[]models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"}},
	)
	return &models.InlineKeyboardMarkup{InlineKeyboard: keyboard}
}

func subscriptionOptionsKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonSubscribeOneMonth), CallbackData: "admin:subscription:plan:1m"}},
			{{Text: text.Button(lang, text.ButtonSubscribeThreeMonths), CallbackData: "admin:subscription:plan:3m"}},
			{{Text: text.Button(lang, text.ButtonSubscribeSixMonths), CallbackData: "admin:subscription:plan:6m"}},
			{{Text: text.Button(lang, text.ButtonAdminMenu), CallbackData: "admin:menu"}},
		},
	}
}

func manualLinksKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonSubscribeOneMonth), CallbackData: "admin:manual_link:1m"}},
			{{Text: text.Button(lang, text.ButtonSubscribeThreeMonths), CallbackData: "admin:manual_link:3m"}},
			{{Text: text.Button(lang, text.ButtonSubscribeSixMonths), CallbackData: "admin:manual_link:6m"}},
			{{Text: text.Button(lang, text.ButtonAdminMenu), CallbackData: "admin:menu"}},
		},
	}
}

func manualLinkCreatedKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonBack), CallbackData: "admin:manual_links"}},
		},
	}
}

func planSubscriptionOptionsKeyboard(lang, slug string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonPriceOneMonth), CallbackData: "admin:subscription:price:" + slug}},
			{{Text: text.Button(lang, text.ButtonGiftStoreLink), CallbackData: "admin:subscription:gift_store_link:" + slug}},
			{{Text: text.Button(lang, text.ButtonPriceStars), CallbackData: "admin:subscription:stars_price:" + slug}},
			{{Text: text.Button(lang, text.ButtonPriceUSDT), CallbackData: "admin:subscription:usdt_price:" + slug}},
			{{Text: text.Button(lang, text.ButtonBack), CallbackData: "admin:subscription_options"}},
		},
	}
}

func giftStoreLinksKeyboard(lang, slug string, stores []giftStoreLink) models.ReplyMarkup {
	rows := [][]models.InlineKeyboardButton{
		{{Text: text.Button(lang, text.ButtonAddGiftStoreLink), CallbackData: "admin:subscription:gift_store_link:add:" + slug}},
	}
	for index, store := range stores {
		label := store.Label
		if label == "" {
			label = store.URL
		}
		label = truncateButtonText(label, 42)
		rows = append(rows, []models.InlineKeyboardButton{{
			Text:         "❌ " + label,
			CallbackData: fmt.Sprintf("admin:subscription:gift_store_link:delete:%s:%d", slug, index),
		}})
	}
	rows = append(rows, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonBack), CallbackData: "admin:subscription:plan:" + slug}})
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func truncateButtonText(value string, maximum int) string {
	characters := []rune(value)
	if len(characters) <= maximum {
		return value
	}
	return string(characters[:maximum-1]) + "…"
}

func planOptionPromptKeyboard(lang, slug string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonCancel), CallbackData: "admin:subscription:plan:" + slug}},
		},
	}
}

func paymentCredentialsKeyboard(lang, setupURL, slug string) models.ReplyMarkup {
	keyboard := [][]models.InlineKeyboardButton{}
	if validHTTPURL(setupURL) {
		keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonSetPaymentCredentials), URL: setupURL}})
	}
	keyboard = append(keyboard, []models.InlineKeyboardButton{{Text: text.Button(lang, text.ButtonBack), CallbackData: "admin:subscription:plan:" + slug}})
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: keyboard,
	}
}

func languageKeyboard(lang string) models.ReplyMarkup {
	return languageSelectionKeyboard("admin:language:", "admin:settings", lang)
}

func languageSelectionKeyboard(prefix, backCallback, lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		{{Text: "English 🇬🇧", CallbackData: prefix + "en"}, {Text: "Deutsch 🇩🇪", CallbackData: prefix + "de"}},
		{{Text: "العربية 🇸🇦", CallbackData: prefix + "ar"}, {Text: "Español 🇪🇸", CallbackData: prefix + "es"}},
		{{Text: "Français 🇫🇷", CallbackData: prefix + "fr"}},
		{{Text: text.Button(lang, text.ButtonBack), CallbackData: backCallback}},
	}}
}

func settingsKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonLanguages), CallbackData: "admin:settings:languages"}},
			{{Text: text.Button(lang, text.ButtonAdminMenu), CallbackData: "admin:menu"}},
		},
	}
}

func guidedImagesKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonVerificationImage), CallbackData: "admin:image:verification"}},
			{{Text: text.Button(lang, text.ButtonGiftCodeImage), CallbackData: "admin:image:gift_code"}},
			{{Text: text.Button(lang, text.ButtonBack), CallbackData: "admin:settings"}},
			{{Text: text.Button(lang, text.ButtonAdminMenu), CallbackData: "admin:menu"}},
		},
	}
}

func cancelAdminFlowKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonCancel), CallbackData: "admin:cancel"}},
		},
	}
}

func videoKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonPromotionalVideo), CallbackData: "admin:video:promo"}},
			{{Text: text.Button(lang, text.ButtonBack), CallbackData: "admin:settings"}},
			{{Text: text.Button(lang, text.ButtonAdminMenu), CallbackData: "admin:menu"}},
		},
	}
}

func adminReturnKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: text.Button(lang, text.ButtonAdminMenu), CallbackData: "admin:menu"}},
		},
	}
}

func backToMainMenuKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"},
			},
		},
	}
}

func paymentKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: text.Button(lang, text.ButtonSendCode), CallbackData: "payment:send_code"},
			},
			{
				{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"},
			},
		},
	}
}

func codePromptKeyboard(lang string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: text.Button(lang, text.ButtonSkipVerification), CallbackData: "payment:skip_verification"},
			},
			{
				{Text: text.Button(lang, text.ButtonMainMenu), CallbackData: "menu:main"},
			},
		},
	}
}
