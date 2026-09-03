package i18n

import (
	"fmt"
	"strings"
)

var supported = map[string]string{
	"en": "English",
	"es": "Español",
	"pt": "Português",
}

// NormalizeCode maps input to a supported locale code.
func NormalizeCode(raw string) (string, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return "", fmt.Errorf("empty language code")
	}
	switch raw {
	case "en", "english":
		return "en", nil
	case "es", "spanish", "español", "espanol":
		return "es", nil
	case "pt", "pt-br", "portuguese", "português", "portugues":
		return "pt", nil
	}
	return "", fmt.Errorf("unsupported language %q", raw)
}

// SupportedCodes returns valid locale codes.
func SupportedCodes() []string {
	return []string{"en", "es", "pt"}
}

// ResolveLang picks locale: flag > configLang > default en.
func ResolveLang(flagLang, configLang string) (code string, src string, err error) {
	if flagLang != "" {
		code, err = NormalizeCode(flagLang)
		if err != nil {
			return "", "", err
		}
		return code, "flag", nil
	}
	if configLang != "" {
		code, err = NormalizeCode(configLang)
		if err == nil {
			return code, "config", nil
		}
	}
	return DefaultLocale, "default", nil
}

// SourceLabel returns translated source name for lang show.
func SourceLabel(src string) string {
	switch src {
	case "flag":
		return T("lang.source.flag")
	case "config":
		return T("lang.source.config")
	default:
		return T("lang.source.default")
	}
}
