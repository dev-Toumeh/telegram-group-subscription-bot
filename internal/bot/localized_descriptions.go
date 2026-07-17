package bot

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"wiki-subscription/internal/text"
)

var errTranslationUnavailable = errors.New("automatic translation is unavailable")

func localizedDescriptionKeys() []string {
	return []string{
		"landing_page_description",
		planSettingKey("1m", "gift_card_description"),
		planSettingKey("3m", "gift_card_description"),
		planSettingKey("6m", "gift_card_description"),
	}
}

func isLocalizedDescriptionKey(key string) bool {
	for _, candidate := range localizedDescriptionKeys() {
		if key == candidate {
			return true
		}
	}
	return false
}

func (a *App) saveLocalizedDescription(ctx context.Context, key, source string) error {
	if a.translator == nil {
		return errTranslationUnavailable
	}
	translationCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	result, err := a.translator.Translate(translationCtx, source, text.SupportedLanguageCodes())
	if err != nil {
		return fmt.Errorf("%w: %v", errTranslationUnavailable, err)
	}
	detected := text.ResolveTelegramLanguage(result.DetectedLanguage, "")
	if text.IsSupported(result.DetectedLanguage) {
		result.Values[detected] = strings.TrimSpace(source)
	}
	for _, lang := range text.SupportedLanguageCodes() {
		if strings.TrimSpace(result.Values[lang]) == "" {
			return fmt.Errorf("%w: missing %s translation", errTranslationUnavailable, lang)
		}
	}
	return a.db.SetLocalizedSetting(ctx, key, strings.TrimSpace(source), result.DetectedLanguage, result.Values)
}

func (a *App) migrateLocalizedDescriptions(ctx context.Context) error {
	if a.translator == nil {
		return nil
	}
	var failures []string
	for _, key := range localizedDescriptionKeys() {
		complete, err := a.db.HasCompleteLocalizedSetting(ctx, key, text.SupportedLanguageCodes())
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", key, err))
			continue
		}
		if complete {
			continue
		}
		legacy, err := a.db.Setting(ctx, key, "")
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", key, err))
			continue
		}
		if strings.TrimSpace(legacy) == "" {
			continue
		}
		if err := a.saveLocalizedDescription(ctx, key, legacy); err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", key, err))
			continue
		}
		log.Printf("[TRANSLATION] migrated key=%s", key)
	}
	if len(failures) > 0 {
		return errors.New(strings.Join(failures, "; "))
	}
	return nil
}
