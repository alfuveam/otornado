package models

import "strings"

// DefaultLanguage is used for documents created before languages existed
// and whenever the client sends no (or an unknown) language.
const DefaultLanguage = "pt-BR"

// SupportedLanguages are the document languages; they match the interface
// locale codes of the frontend (i18n/locales).
var SupportedLanguages = []string{"pt-BR", "en", "es"}

// NormalizeLanguage maps a language tag to one of SupportedLanguages
// ("pt", "pt-br", "en-US", "es_ES"...). It returns "" when unsupported.
func NormalizeLanguage(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(tag, "_", "-")))
	if i := strings.Index(tag, "-"); i >= 0 {
		tag = tag[:i]
	}
	switch tag {
	case "pt":
		return "pt-BR"
	case "en":
		return "en"
	case "es":
		return "es"
	}
	return ""
}

// LocalizedText is the title and description of one language version.
type LocalizedText struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Translations maps a language code to the title and description of that
// version. The main language (Language field) also lives in Title/Description.
type Translations map[string]LocalizedText

// Clean drops unsupported languages and normalizes the codes.
func (t Translations) Clean() Translations {
	out := Translations{}
	for code, text := range t {
		if lang := NormalizeLanguage(code); lang != "" {
			out[lang] = text
		}
	}
	return out
}

// PageLanguages fills missing page languages with the document's main
// language (pages saved before versions existed) and normalizes the rest.
func PageLanguages(pages []ReportPage, main string) {
	if NormalizeLanguage(main) == "" {
		main = DefaultLanguage
	}
	for i := range pages {
		if lang := NormalizeLanguage(pages[i].Language); lang != "" {
			pages[i].Language = lang
		} else {
			pages[i].Language = NormalizeLanguage(main)
		}
	}
}

// LanguageInstruction tells an AI model which language to write in. It is
// empty for unknown languages, so the model keeps following the input text.
func LanguageInstruction(tag string) string {
	names := map[string]string{"pt-BR": "Brazilian Portuguese", "en": "English", "es": "Spanish"}
	name, ok := names[NormalizeLanguage(tag)]
	if !ok {
		return ""
	}
	return "Write every text you return in " + name + "."
}
