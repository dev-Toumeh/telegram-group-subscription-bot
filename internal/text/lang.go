package text

import "strings"

type Lang string

const (
	AR Lang = "ar"
	DE Lang = "de"
	EN Lang = "en"
	ES Lang = "es"
	FR Lang = "fr"
)

var supportedLanguages = []Lang{EN, DE, AR, ES, FR}

type Key string

func normalize(lang string) Lang {
	value := Lang(strings.ToLower(strings.TrimSpace(lang)))
	switch value {
	case AR, DE, EN, ES, FR:
		return value
	default:
		return EN
	}
}

func IsSupported(lang string) bool {
	value := strings.ToLower(strings.TrimSpace(lang))
	for _, supported := range supportedLanguages {
		if value == string(supported) {
			return true
		}
	}
	return false
}

func SupportedLanguageCodes() []string {
	result := make([]string, 0, len(supportedLanguages))
	for _, lang := range supportedLanguages {
		result = append(result, string(lang))
	}
	return result
}

func ResolveTelegramLanguage(raw, fallback string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	for _, lang := range supportedLanguages {
		if strings.HasPrefix(value, string(lang)) {
			return string(lang)
		}
	}
	if IsSupported(fallback) {
		return strings.ToLower(strings.TrimSpace(fallback))
	}
	return string(EN)
}
