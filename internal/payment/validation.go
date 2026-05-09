package payment

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var (
	ErrInvalidGiftCodePattern = errors.New("invalid gift code pattern")
	giftCodePattern           = regexp.MustCompile(`^[A-Za-z0-9]{16}$`)
	giftCodeLetterPattern     = regexp.MustCompile(`[A-Za-z]`)
	giftCodeDigitPattern      = regexp.MustCompile(`[0-9]`)
	numericGiftCodePattern    = regexp.MustCompile(`^[0-9]{16}$`)
)

func NormalizeGiftCode(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '-' {
			return -1
		}
		return r
	}, strings.TrimSpace(value))
}

func ValidateGiftCode(value string) (string, error) {
	normalized := NormalizeGiftCode(value)
	if !giftCodePattern.MatchString(normalized) || !giftCodeLetterPattern.MatchString(normalized) || !giftCodeDigitPattern.MatchString(normalized) {
		return "", ErrInvalidGiftCodePattern
	}
	return normalized, nil
}

func ValidateVerificationCode(value string) (string, error) {
	normalized := NormalizeGiftCode(value)
	if !numericGiftCodePattern.MatchString(normalized) {
		return "", ErrInvalidGiftCodePattern
	}
	return normalized, nil
}

func IsNumericVerificationCode(value string) bool {
	normalized := NormalizeGiftCode(value)
	return numericGiftCodePattern.MatchString(normalized)
}
