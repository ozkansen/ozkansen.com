package pages

import (
	"fmt"
	"strconv"

	"ozkansen.com/internal/home"
	"ozkansen.com/internal/i18n"
	"ozkansen.com/internal/views/layout"
	"ozkansen.com/internal/views/ui"
)

func WritingItems(posts []home.PostDetail, locale i18n.Locale) []ui.PostItem {
	items := make([]ui.PostItem, 0, len(posts))
	for _, post := range posts {
		dateLabel := ""
		dateISO := ""
		if post.PublishedAt != nil {
			dateLabel = i18n.DateLabel(locale, *post.PublishedAt)
			dateISO = post.PublishedAt.Format("2006-01-02")
		}
		items = append(items, ui.PostItem{
			Title:     post.Title,
			Excerpt:   post.Excerpt,
			DateLabel: dateLabel,
			DateISO:   dateISO,
			Href:      i18n.PostPath(locale, post.Slug),
		})
	}
	return items
}

func ProjectItems(projects []home.Project, locale i18n.Locale) []ui.WorkItem {
	items := make([]ui.WorkItem, 0, len(projects))
	for index, project := range projects {
		year := ""
		if project.Year > 0 {
			year = strconv.Itoa(project.Year)
		}
		items = append(items, ui.WorkItem{
			Number:  fmt.Sprintf("%02d", index+1),
			Kicker:  joinNonEmpty(project.Sector, year),
			Title:   project.Title,
			Summary: project.Summary,
			Year:    year,
			Sector:  project.Sector,
			Stack:   joinNonEmpty(project.Stack...),
			Href:    i18n.ProjectPath(locale, project.Slug),
		})
	}
	return items
}

func WritingIndexMeta(page int, site home.SiteMeta, siteURL string) layout.Meta {
	name := siteName(site)
	return layout.Meta{
		Title:              indexTitle("Yazılar", page, name),
		Description:        "Dağıtık sistemler, kimlik doğrulama ve güvenlik üzerine yazılar.",
		Name:               name,
		Canonical:          indexCanonical(siteURL, i18n.WritingIndexPath(i18n.TR), page),
		PersonURL:          absoluteURL(siteURL, "/"),
		OGImage:            siteOGImage(siteURL, site),
		OGType:             "website",
		GoogleVerification: site.GoogleVerification,
		BingVerification:   site.BingVerification,
		Locale:             i18n.TR,
		Alternates:         selfAlternates(absoluteURL(siteURL, i18n.WritingIndexPath(i18n.TR))),
	}
}

func ProjectIndexMeta(page int, site home.SiteMeta, siteURL string) layout.Meta {
	name := siteName(site)
	return layout.Meta{
		Title:              indexTitle("İşler", page, name),
		Description:        "Seçili backend, kimlik doğrulama ve altyapı işleri.",
		Name:               name,
		Canonical:          indexCanonical(siteURL, i18n.ProjectIndexPath(i18n.TR), page),
		PersonURL:          absoluteURL(siteURL, "/"),
		OGImage:            siteOGImage(siteURL, site),
		OGType:             "website",
		GoogleVerification: site.GoogleVerification,
		BingVerification:   site.BingVerification,
		Locale:             i18n.TR,
		Alternates:         selfAlternates(absoluteURL(siteURL, i18n.ProjectIndexPath(i18n.TR))),
	}
}

func indexTitle(label string, page int, name string) string {
	if page > 1 {
		return label + " — Sayfa " + strconv.Itoa(page) + " — " + name
	}
	return label + " — " + name
}

func indexCanonical(siteURL, path string, page int) string {
	canonical := absoluteURL(siteURL, path)
	if page > 1 {
		canonical += "?sayfa=" + strconv.Itoa(page)
	}
	return canonical
}
