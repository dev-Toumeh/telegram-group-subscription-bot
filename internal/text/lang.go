package text

type Lang string

const (
	AR Lang = "ar"
	EN Lang = "en"
)

type Key string

func normalize(lang string) Lang {
	switch Lang(lang) {
	case EN:
		return EN
	default:
		return AR
	}
}
