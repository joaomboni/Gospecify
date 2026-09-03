package i18n

// LanguageOption describes a selectable CLI language.
type LanguageOption struct {
	Label string
	Code  string
}

// LanguageOptions returns display labels for the interactive language picker.
func LanguageOptions() []LanguageOption {
	return []LanguageOption{
		{Label: "English (en)", Code: "en"},
		{Label: "Español (es)", Code: "es"},
		{Label: "Português (pt)", Code: "pt"},
	}
}
