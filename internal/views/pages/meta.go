package pages

import (
	"strings"

	"ozkansen.com/internal/home"
	"ozkansen.com/internal/views/layout"
)

func siteName(site home.SiteMeta) string {
	if strings.TrimSpace(site.Name) != "" {
		return site.Name
	}
	return "Özkan Şen"
}

func siteOGImage(siteURL string, site home.SiteMeta) string {
	return absoluteURL(siteURL, defaultOGImage(site.OGImageURL))
}

func ProjectMeta(project home.Project, site home.SiteMeta, siteURL string) layout.Meta {
	name := siteName(site)
	return layout.Meta{
		Title:              project.Title + " — " + name,
		Description:        project.Summary,
		Name:               name,
		Canonical:          absoluteURL(siteURL, "/projeler/"+project.Slug),
		PersonURL:          absoluteURL(siteURL, "/"),
		OGImage:            siteOGImage(siteURL, site),
		OGType:             "article",
		GoogleVerification: site.GoogleVerification,
		BingVerification:   site.BingVerification,
	}
}

func PostMeta(post home.PostDetail, site home.SiteMeta, siteURL string) layout.Meta {
	name := siteName(site)
	description := post.Excerpt
	if description == "" {
		description = site.Description
	}
	return layout.Meta{
		Title:              post.Title + " — " + name,
		Description:        description,
		Name:               name,
		Canonical:          absoluteURL(siteURL, "/yazilar/"+post.Slug),
		PersonURL:          absoluteURL(siteURL, "/"),
		OGImage:            siteOGImage(siteURL, site),
		OGType:             "article",
		GoogleVerification: site.GoogleVerification,
		BingVerification:   site.BingVerification,
	}
}

func AboutMeta(view HomeView) layout.Meta {
	name := view.Name
	if strings.TrimSpace(name) == "" {
		name = "Özkan Şen"
	}
	return layout.Meta{
		Title:              "Hakkımda — " + name,
		Description:        view.SEODescription,
		Name:               name,
		Canonical:          absoluteURL(view.SiteURL, "/hakkimda"),
		PersonURL:          absoluteURL(view.SiteURL, "/"),
		OGImage:            absoluteURL(view.SiteURL, view.OGImage),
		OGType:             "profile",
		GoogleVerification: view.GoogleVerification,
		BingVerification:   view.BingVerification,
	}
}
