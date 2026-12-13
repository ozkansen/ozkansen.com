package layout

import "ozkansen.com/internal/i18n"

// Meta, public sayfaların head/SEO bilgisini taşır. Boş alanlar basılmaz.
type Meta struct {
	Title              string
	Description        string
	Name               string
	Canonical          string
	PersonURL          string
	OGImage            string
	OGType             string
	GoogleVerification string
	BingVerification   string
	NoIndex            bool
	Locale             i18n.Locale
	Alternates         []Alternate
}

type Alternate struct {
	Lang string
	Href string
}

func langTag(locale i18n.Locale) string {
	return i18n.For(locale).LangTag
}

func ogLocale(locale i18n.Locale) string {
	return i18n.For(locale).OGLocale
}

func isContentLocale(lang string) bool {
	return lang == string(i18n.TR) || lang == string(i18n.EN)
}

func ogType(value string) string {
	if value == "" {
		return "website"
	}
	return value
}

func twitterCard(image string) string {
	if image == "" {
		return "summary"
	}
	return "summary_large_image"
}
