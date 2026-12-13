package pages

import (
	"fmt"
	"strconv"
	"strings"

	"ozkansen.com/internal/home"
	"ozkansen.com/internal/i18n"
	"ozkansen.com/internal/views/ui"
)

// HomeView, ana sayfanın templ sözleşmesidir. İçerik kaynağı (örnek veri veya
// PostgreSQL) değişse de templ dosyaları bu modeli görür.
type HomeView struct {
	Name                   string
	SEOTitle               string
	SEODescription         string
	FolioLeft              string
	FolioRight             string
	ContinuationFolioLeft  string
	ContinuationFolioRight string
	HeroLines              []ui.HeroLine
	Standfirst             string
	About                  string
	AboutLinkLabel         string
	Status                 ui.Status
	CoverWorks             []ui.WorkItem
	CoverPosts             []ui.PostItem
	Works                  []ui.WorkItem
	Posts                  []ui.PostItem
	Experience             []ui.ExperienceItem
	ExperienceNote         string
	ExperienceCount        string
	ContactNote            string
	Email                  string
	Socials                []ui.SocialLink
	OGImage                string
	GoogleVerification     string
	BingVerification       string
	AboutPageMD            string
	SameAs                 []string
	SiteURL                string
	Locale                 i18n.Locale
}

// SampleHome, DB yokken kullanılan örnek görünümü üretir.
func SampleHome() HomeView {
	return HomeViewFrom(home.Sample())
}

func defaultOGImage(value string) string {
	if value == "" {
		return "/static/img/og-default.png"
	}
	return value
}

// HomeViewFrom, içerik katmanı modelini templ modeline çevirir.
func HomeViewFrom(h home.Home) HomeView {
	return HomeViewFor(h, i18n.TR)
}

// HomeViewFor, içerik modelini belirli bir locale için görünüme çevirir.
func HomeViewFor(h home.Home, locale i18n.Locale) HomeView {
	works := make([]ui.WorkItem, 0, len(h.Works))
	for index, work := range h.Works {
		year := ""
		if work.Year > 0 {
			year = strconv.Itoa(work.Year)
		}
		works = append(works, ui.WorkItem{
			Number:  fmt.Sprintf("%02d", index+1),
			Kicker:  joinNonEmpty(work.Sector, year),
			Title:   work.Title,
			Summary: work.Summary,
			Year:    year,
			Sector:  work.Sector,
			Stack:   strings.Join(work.Stack, " · "),
			Href:    i18n.ProjectPath(locale, work.Slug),
		})
	}

	posts := make([]ui.PostItem, 0, len(h.Posts))
	for _, post := range h.Posts {
		posts = append(posts, ui.PostItem{
			Title:     post.Title,
			DateLabel: home.DateLabel(post.PublishedAt),
			DateISO:   post.PublishedAt.Format("2006-01-02"),
			Href:      i18n.PostPath(locale, post.Slug),
		})
	}

	experience := make([]ui.ExperienceItem, 0, len(h.Experience))
	for _, item := range h.Experience {
		experience = append(experience, ui.ExperienceItem{Label: item.Label, Value: item.Value})
	}

	socials := make([]ui.SocialLink, 0, len(h.Socials))
	sameAs := make([]string, 0, len(h.Socials))
	for _, link := range h.Socials {
		socials = append(socials, ui.SocialLink{Label: link.Label, Href: link.Href, External: link.External})
		if link.External && strings.HasPrefix(link.Href, "http") {
			sameAs = append(sameAs, link.Href)
		}
	}

	coverWorks := firstN(works, 2)
	coverPosts := firstN(posts, 2)

	return HomeView{
		Name:                   h.Name,
		SEOTitle:               h.SEOTitle,
		SEODescription:         h.SEODescription,
		FolioLeft:              h.FolioLeft,
		FolioRight:             h.FolioRight,
		ContinuationFolioLeft:  h.ContinuationFolioLeft,
		ContinuationFolioRight: h.ContinuationFolioRight,
		HeroLines:              toHeroLines(h.HeroLines),
		Standfirst:             h.Standfirst,
		About:                  h.About,
		AboutLinkLabel:         h.AboutLinkLabel,
		Status: ui.Status{
			Label: h.StatusLabel,
			Main:  h.StatusMain,
			Meta:  h.StatusMeta,
		},
		CoverWorks:         coverWorks,
		CoverPosts:         coverPosts,
		Works:              works,
		Posts:              posts,
		Experience:         experience,
		ExperienceNote:     h.ExperienceNote,
		ExperienceCount:    h.ExperienceCount,
		ContactNote:        h.ContactNote,
		Email:              h.Email,
		Socials:            socials,
		OGImage:            defaultOGImage(h.OGImageURL),
		GoogleVerification: h.GoogleVerification,
		BingVerification:   h.BingVerification,
		AboutPageMD:        h.AboutPageMD,
		SameAs:             sameAs,
		SiteURL:            "http://localhost:8080",
		Locale:             locale,
	}
}

func toHeroLines(lines []home.HeroLine) []ui.HeroLine {
	result := make([]ui.HeroLine, 0, len(lines))
	for _, line := range lines {
		result = append(result, ui.HeroLine{Text: line.Text, Emphasis: line.Emphasis})
	}
	return result
}

func joinNonEmpty(parts ...string) string {
	nonEmpty := make([]string, 0, len(parts))
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			nonEmpty = append(nonEmpty, part)
		}
	}
	return strings.Join(nonEmpty, " · ")
}

func firstN[T any](items []T, n int) []T {
	if len(items) <= n {
		return items
	}
	return items[:n]
}
