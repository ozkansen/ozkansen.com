package i18n

import (
	"strings"
	"time"
)

// Locale, desteklenen içerik dilidir. Şimdilik yalnızca TR yayınlanır;
// EN altyapıda hazırdır.
type Locale string

const (
	TR      Locale = "tr"
	EN      Locale = "en"
	Default Locale = TR
)

type Strings struct {
	LangTag     string
	OGLocale    string
	NavWorks    string
	NavWriting  string
	NavAbout    string
	NavContact  string
	BackToTop   string
	ReadingTime string
}

func For(locale Locale) Strings {
	if locale == EN {
		return Strings{
			LangTag:     "en",
			OGLocale:    "en_US",
			NavWorks:    "Work",
			NavWriting:  "Writing",
			NavAbout:    "About",
			NavContact:  "Contact",
			BackToTop:   "Back to top",
			ReadingTime: "min read",
		}
	}
	return Strings{
		LangTag:     "tr",
		OGLocale:    "tr_TR",
		NavWorks:    "İşler",
		NavWriting:  "Yazılar",
		NavAbout:    "Hakkımda",
		NavContact:  "İletişim",
		BackToTop:   "Başa dön",
		ReadingTime: "dk okuma",
	}
}

func IsSupported(locale Locale) bool {
	return locale == TR || locale == EN
}

var trMonths = [...]string{
	"Oca", "Şub", "Mar", "Nis", "May", "Haz",
	"Tem", "Ağu", "Eyl", "Eki", "Kas", "Ara",
}

var enMonths = [...]string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

func DateLabel(locale Locale, t time.Time) string {
	t = t.Local()
	if locale == EN {
		return t.Format("2 ") + enMonths[t.Month()-1] + t.Format(" 2006")
	}
	return t.Format("2 ") + trMonths[t.Month()-1] + t.Format(" 2006")
}

func HomePath(locale Locale) string {
	if locale == EN {
		return "/en"
	}
	return "/"
}

func ProjectIndexPath(locale Locale) string {
	if locale == EN {
		return "/en/work"
	}
	return "/projeler"
}

func WritingIndexPath(locale Locale) string {
	if locale == EN {
		return "/en/writing"
	}
	return "/yazilar"
}

func ProjectPath(locale Locale, slug string) string {
	if locale == EN {
		return "/en/work/" + slug
	}
	return "/projeler/" + slug
}

func PostPath(locale Locale, slug string) string {
	if locale == EN {
		return "/en/writing/" + slug
	}
	return "/yazilar/" + slug
}

func AboutPath(locale Locale) string {
	if locale == EN {
		return "/en/about"
	}
	return "/hakkimda"
}

// FromPath, şimdilik yalnızca /en önekini ayırır; dil yönlendirmesi bu
// fazda devreye alınmaz.
func FromPath(path string) Locale {
	if path == "/en" || strings.HasPrefix(path, "/en/") {
		return EN
	}
	return TR
}
