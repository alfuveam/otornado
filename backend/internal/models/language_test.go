package models

import "testing"

func TestNormalizeLanguage(t *testing.T) {
	cases := map[string]string{
		"pt-BR": "pt-BR", "pt": "pt-BR", "pt_br": "pt-BR", "PT-PT": "pt-BR",
		"en": "en", "en-US": "en", "es": "es", "es-ES": "es",
		"": "", "fr": "", "german": "",
	}
	for in, want := range cases {
		if got := NormalizeLanguage(in); got != want {
			t.Errorf("NormalizeLanguage(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPageLanguages(t *testing.T) {
	pages := []ReportPage{{Language: ""}, {Language: "en-US"}, {Language: "fr"}}
	PageLanguages(pages, "es")
	for i, want := range []string{"es", "en", "es"} {
		if pages[i].Language != want {
			t.Errorf("page %d language = %q, want %q", i, pages[i].Language, want)
		}
	}
}

func TestTranslationsClean(t *testing.T) {
	got := Translations{"pt": {Title: "A"}, "en-GB": {Title: "B"}, "xx": {Title: "C"}}.Clean()
	if len(got) != 2 || got["pt-BR"].Title != "A" || got["en"].Title != "B" {
		t.Errorf("Clean() = %v", got)
	}
}
