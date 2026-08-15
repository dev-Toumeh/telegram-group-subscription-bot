package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	applogging "wiki-subscription/internal/shared/logging"
	"wiki-subscription/internal/text"
)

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
	source = strings.TrimSpace(source)
	values := make(map[string]string, len(text.SupportedLanguageCodes()))
	for _, lang := range text.SupportedLanguageCodes() {
		values[lang] = source
	}

	detectedLanguage := ""
	if a.translator != nil {
		translationCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		result, err := a.translator.Translate(translationCtx, source, text.SupportedLanguageCodes())
		if err != nil {
			applogging.Eventf("[TRANSLATION] fallback_to_source key=%s error=%v", key, err)
		} else {
			detectedLanguage = result.DetectedLanguage
			for _, lang := range text.SupportedLanguageCodes() {
				if translated := strings.TrimSpace(result.Values[lang]); translated != "" {
					values[lang] = translated
				}
			}
			detected := text.ResolveTelegramLanguage(detectedLanguage, "")
			if text.IsSupported(detectedLanguage) {
				values[detected] = source
			}
		}
	} else {
		applogging.Eventf("[TRANSLATION] fallback_to_source key=%s reason=translator_unavailable", key)
	}
	return a.db.SetLocalizedSetting(ctx, key, source, detectedLanguage, values)
}

func (a *App) migrateLocalizedDescriptions(ctx context.Context) error {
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
		applogging.Eventf("[TRANSLATION] migrated key=%s", key)
	}
	if len(failures) > 0 {
		return errors.New(strings.Join(failures, "; "))
	}
	return nil
}
