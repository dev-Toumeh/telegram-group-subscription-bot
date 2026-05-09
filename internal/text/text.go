package text

import "fmt"

func Button(lang string, key Key) string {
	if value, ok := buttons[key][normalize(lang)]; ok {
		return value
	}
	return string(key)
}

func Message(lang string, key Key, args ...any) string {
	value := string(key)
	if textSet, ok := messages[key]; ok {
		if translated, ok := textSet[normalize(lang)]; ok {
			value = translated
		}
	}
	if len(args) == 0 {
		return value
	}
	return fmt.Sprintf(value, args...)
}
