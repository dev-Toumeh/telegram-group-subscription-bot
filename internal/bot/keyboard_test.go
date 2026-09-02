package bot

import (
	"testing"

	"github.com/go-telegram/bot/models"
)

func asInlineKeyboard(t *testing.T, markup models.ReplyMarkup) *models.InlineKeyboardMarkup {
	t.Helper()
	keyboard, ok := markup.(*models.InlineKeyboardMarkup)
	if !ok {
		t.Fatalf("markup type = %T, want *models.InlineKeyboardMarkup", markup)
	}
	return keyboard
}

func TestPlanKeyboardHidesSubscriptionManagementWithoutActiveSubscription(t *testing.T) {
	keyboard := asInlineKeyboard(t, planKeyboard("en", false))

	want := []string{"plan:1m", "plan:3m", "plan:6m", "menu:settings"}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestPlanKeyboardShowsSubscriptionManagementForActiveSubscriber(t *testing.T) {
	keyboard := asInlineKeyboard(t, planKeyboard("en", true))

	want := []string{"plan:1m", "plan:3m", "plan:6m", "menu:subscription", "menu:settings"}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestManageSubscriptionKeyboardHasJoinRequestAndMainMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, manageSubscriptionKeyboard("en"))

	want := []string{"menu:subscription:join", "menu:main"}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestOpenPrivateChannelKeyboardUsesProtectedLink(t *testing.T) {
	const link = "https://t.me/+protected"
	keyboard := asInlineKeyboard(t, openPrivateChannelKeyboard("en", link))

	if got := keyboard.InlineKeyboard[0][0].URL; got != link {
		t.Fatalf("open URL = %q, want %q", got, link)
	}
	if got := keyboard.InlineKeyboard[1][0].CallbackData; got != "menu:main" {
		t.Fatalf("main callback = %q, want menu:main", got)
	}
}

func TestPurchasedSubscriptionKeyboardHasManagementAndMainMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, purchasedSubscriptionKeyboard("en"))

	want := []string{"menu:subscription", "menu:main"}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestPaymentKeyboardHasSendCodeAndMainMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, paymentKeyboard("ar"))

	if len(keyboard.InlineKeyboard) != 2 {
		t.Fatalf("row count = %d, want 2", len(keyboard.InlineKeyboard))
	}
	if len(keyboard.InlineKeyboard[0]) != 1 || len(keyboard.InlineKeyboard[1]) != 1 {
		t.Fatal("each payment row should have exactly one button")
	}

	first := keyboard.InlineKeyboard[0][0]
	second := keyboard.InlineKeyboard[1][0]
	if first.CallbackData != "payment:send_code" {
		t.Fatalf("first callback = %q, want payment:send_code", first.CallbackData)
	}
	if second.CallbackData != "menu:main" {
		t.Fatalf("second callback = %q, want menu:main", second.CallbackData)
	}
}

func TestCodePromptKeyboardHasSkipVerificationAndMainMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, codePromptKeyboard("ar"))

	if len(keyboard.InlineKeyboard) != 2 {
		t.Fatalf("row count = %d, want 2", len(keyboard.InlineKeyboard))
	}
	if got := keyboard.InlineKeyboard[0][0].CallbackData; got != "payment:skip_verification" {
		t.Fatalf("first callback = %q, want payment:skip_verification", got)
	}
	if got := keyboard.InlineKeyboard[1][0].CallbackData; got != "menu:main" {
		t.Fatalf("second callback = %q, want menu:main", got)
	}
}

func TestAdminKeyboardHasPromotionalVideoOption(t *testing.T) {
	keyboard := asInlineKeyboard(t, adminKeyboard("en"))

	want := []string{
		"admin:overview",
		"admin:revenue",
		"admin:purchases",
		"admin:visits",
		"admin:manual_links",
		"admin:subscription_options",
		"admin:landing_page",
		"admin:settings",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if len(keyboard.InlineKeyboard[i]) != 1 {
			t.Fatalf("row %d button count = %d, want 1", i, len(keyboard.InlineKeyboard[i]))
		}
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestManualLinksKeyboardHasPlanOptionsAndAdminMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, manualLinksKeyboard("en"))

	want := []string{
		"admin:manual_link:1m",
		"admin:manual_link:3m",
		"admin:manual_link:6m",
		"admin:menu",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestManualLinkCreatedKeyboardReturnsToPreviousMarkup(t *testing.T) {
	keyboard := asInlineKeyboard(t, manualLinkCreatedKeyboard("en"))

	if len(keyboard.InlineKeyboard) != 1 || len(keyboard.InlineKeyboard[0]) != 1 {
		t.Fatalf("keyboard dimensions = %d rows, want one button", len(keyboard.InlineKeyboard))
	}
	if got := keyboard.InlineKeyboard[0][0].CallbackData; got != "admin:manual_links" {
		t.Fatalf("callback = %q, want admin:manual_links", got)
	}
}

func TestPaymentMethodKeyboardDoesNotShowLegacyTONOption(t *testing.T) {
	keyboard := asInlineKeyboard(t, paymentMethodKeyboard("en", "3m", true))

	want := []string{
		"payment:gift_card:3m",
		"payment:stars:3m",
		"menu:main",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestPaymentMethodKeyboardForUserHidesTONWallet(t *testing.T) {
	keyboard := asInlineKeyboard(t, paymentMethodKeyboard("en", "3m", false))

	want := []string{
		"payment:gift_card:3m",
		"payment:stars:3m",
		"menu:main",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestPaymentMethodKeyboardShowsUSDTWhenEnabled(t *testing.T) {
	keyboard := asInlineKeyboard(t, paymentMethodKeyboardOptions("en", "3m", false, true))

	want := []string{
		"payment:gift_card:3m",
		"payment:usdt:3m",
		"payment:stars:3m",
		"menu:main",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
	if got := keyboard.InlineKeyboard[1][0].Text; got != "💎 Pay with USDT (Crypto)" {
		t.Fatalf("USDT payment label = %q", got)
	}
}

func TestUSDTPaymentKeyboardHasURLCheckAndMainMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, usdtPaymentKeyboard("en", "ton://transfer/UQTEST"))

	if got := keyboard.InlineKeyboard[0][0].URL; got != "ton://transfer/UQTEST" {
		t.Fatalf("wallet URL = %q", got)
	}
	wantCallbacks := []string{"payment:usdt_check", "menu:main"}
	for i, callback := range wantCallbacks {
		if got := keyboard.InlineKeyboard[i+1][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestTONPaymentKeyboardHasURLCheckAndMainMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, tonPaymentKeyboard("en", "ton://transfer/UQTEST"))

	if got := keyboard.InlineKeyboard[0][0].URL; got != "ton://transfer/UQTEST" {
		t.Fatalf("wallet URL = %q", got)
	}
	if got := keyboard.InlineKeyboard[1][0].CallbackData; got != "payment:ton_check" {
		t.Fatalf("check callback = %q", got)
	}
	if got := keyboard.InlineKeyboard[2][0].CallbackData; got != "menu:main" {
		t.Fatalf("main callback = %q", got)
	}
}

func TestSettingsKeyboardHasLanguagesAndAdminMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, settingsKeyboard("ar"))

	want := []string{
		"admin:settings:languages",
		"admin:menu",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestUserSettingsKeyboardHasLanguagesAndMainMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, userSettingsKeyboard("fr"))

	want := []string{"menu:settings:language", "menu:main"}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestLanguageKeyboardsOfferAllSupportedLanguages(t *testing.T) {
	for name, markup := range map[string]models.ReplyMarkup{
		"user":  userLanguageKeyboard("en"),
		"admin": languageKeyboard("en"),
	} {
		keyboard := asInlineKeyboard(t, markup)
		var callbacks []string
		for _, row := range keyboard.InlineKeyboard {
			for _, button := range row {
				callbacks = append(callbacks, button.CallbackData)
			}
		}
		for _, language := range []string{"en", "de", "ar", "es", "fr"} {
			found := false
			for _, callback := range callbacks {
				if callback == map[string]string{"user": "menu:settings:language:", "admin": "admin:language:"}[name]+language {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s keyboard missing %s", name, language)
			}
		}
	}
}

func TestGuidedImagesKeyboardHasImageOptionsAndBackButtons(t *testing.T) {
	keyboard := asInlineKeyboard(t, guidedImagesKeyboard("ar"))

	want := []string{
		"admin:image:verification",
		"admin:image:gift_code",
		"admin:settings",
		"admin:menu",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestCancelAdminFlowKeyboardHasCancel(t *testing.T) {
	keyboard := asInlineKeyboard(t, cancelAdminFlowKeyboard("ar"))

	want := []string{
		"admin:cancel",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestVideoKeyboardHasPromoOptionAndAdminMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, videoKeyboard("ar"))

	want := []string{
		"admin:video:promo",
		"admin:settings",
		"admin:menu",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if len(keyboard.InlineKeyboard[i]) != 1 {
			t.Fatalf("row %d button count = %d, want 1", i, len(keyboard.InlineKeyboard[i]))
		}
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestAdminReturnKeyboardReturnsToAdminMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, adminReturnKeyboard("ar"))

	if len(keyboard.InlineKeyboard) != 1 {
		t.Fatalf("row count = %d, want 1", len(keyboard.InlineKeyboard))
	}
	if got := keyboard.InlineKeyboard[0][0].CallbackData; got != "admin:menu" {
		t.Fatalf("callback = %q, want admin:menu", got)
	}
}

func TestSubscriptionOptionsKeyboardHasEditableOptions(t *testing.T) {
	keyboard := asInlineKeyboard(t, subscriptionOptionsKeyboard("ar"))

	want := []string{
		"admin:subscription:plan:1m",
		"admin:subscription:plan:3m",
		"admin:subscription:plan:6m",
		"admin:menu",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestPlanSubscriptionOptionsKeyboardHasPlanEditableOptions(t *testing.T) {
	keyboard := asInlineKeyboard(t, planSubscriptionOptionsKeyboard("ar", "3m"))

	want := []string{
		"admin:subscription:price:3m",
		"admin:subscription:stars_price:3m",
		"admin:subscription:usdt_price:3m",
		"admin:subscription:gift_store_link:3m",
		"admin:subscription_options",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for i, callback := range want {
		if got := keyboard.InlineKeyboard[i][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", i, got, callback)
		}
	}
}

func TestGiftStoreLinksKeyboardSupportsAddDeleteAndBack(t *testing.T) {
	keyboard := asInlineKeyboard(t, giftStoreLinksKeyboard("en", "3m", []giftStoreLink{
		{Label: "Primary", URL: "https://one.example"},
		{URL: "https://two.example"},
	}))
	want := []string{
		"admin:subscription:gift_store_link:add:3m",
		"admin:subscription:gift_store_link:delete:3m:0",
		"admin:subscription:gift_store_link:delete:3m:1",
		"admin:subscription:plan:3m",
	}
	if len(keyboard.InlineKeyboard) != len(want) {
		t.Fatalf("row count = %d, want %d", len(keyboard.InlineKeyboard), len(want))
	}
	for index, callback := range want {
		if got := keyboard.InlineKeyboard[index][0].CallbackData; got != callback {
			t.Fatalf("callback %d = %q, want %q", index, got, callback)
		}
	}
}
