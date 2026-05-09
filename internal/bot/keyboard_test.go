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

func TestSettingsKeyboardHasLanguagesGuidedImagesAndAdminMenu(t *testing.T) {
	keyboard := asInlineKeyboard(t, settingsKeyboard("ar"))

	want := []string{
		"admin:settings:languages",
		"admin:settings:guided_images",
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

func TestGuidedImagesKeyboardHasImageOptionsAndBackButtons(t *testing.T) {
	keyboard := asInlineKeyboard(t, guidedImagesKeyboard("ar"))

	want := []string{
		"admin:image:verification",
		"admin:image:gift_code",
		"admin:settings",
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

func TestCancelAdminFlowKeyboardHasOnlyCancel(t *testing.T) {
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
		"admin:subscription:video:3m",
		"admin:subscription:gift_store_link:3m",
		"admin:subscription_options",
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
