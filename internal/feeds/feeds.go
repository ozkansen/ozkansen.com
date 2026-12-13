package feeds

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"ozkansen.com/internal/home"
)

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language"`
	LastBuildDate string    `xml:"lastBuildDate"`
	Items         []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// RSS, yayınlanan yazılardan RSS 2.0 dokümanı üretir.
func RSS(siteURL string, posts []home.PostDetail) ([]byte, error) {
	base := baseURL(siteURL)
	channel := rssChannel{
		Title:         "Özkan Şen — Yazılar",
		Link:          base + "/",
		Description:   "Dağıtık sistemler, kimlik doğrulama ve güvenlik üzerine yazılar.",
		Language:      "tr",
		LastBuildDate: time.Now().Format(time.RFC1123Z),
		Items:         make([]rssItem, 0, len(posts)),
	}

	for _, post := range posts {
		link := base + "/yazilar/" + post.Slug
		description := post.Excerpt
		if description == "" {
			description = post.Title
		}
		published := ""
		if post.PublishedAt != nil {
			published = post.PublishedAt.Format(time.RFC1123Z)
		}
		channel.Items = append(channel.Items, rssItem{
			Title:       post.Title,
			Link:        link,
			GUID:        link,
			Description: description,
			PubDate:     published,
		})
	}

	return marshal(rssFeed{Version: "2.0", Channel: channel})
}

type sitemapURLSet struct {
	XMLName xml.Name     `xml:"urlset"`
	Xmlns   string       `xml:"xmlns,attr"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

// Sitemap, ana sayfa ve yayınlanan detay sayfalarından sitemap üretir.
func Sitemap(siteURL string, items []home.SitemapItem) ([]byte, error) {
	base := baseURL(siteURL)
	seen := make(map[string]bool)
	urls := make([]sitemapURL, 0, len(items)+1)
	urls = append(urls, sitemapURL{Loc: base + "/", LastMod: time.Now().Format("2006-01-02")})

	for _, item := range items {
		if item.Path == "" || seen[item.Path] {
			continue
		}
		seen[item.Path] = true
		entry := sitemapURL{Loc: base + item.Path}
		if !item.LastMod.IsZero() {
			entry.LastMod = item.LastMod.Format("2006-01-02")
		}
		urls = append(urls, entry)
	}

	return marshal(sitemapURLSet{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  urls,
	})
}

// Robots, admin'i kapatan ve sitemap'e işaret eden robots.txt üretir.
func Robots(siteURL string) string {
	base := baseURL(siteURL)
	return fmt.Sprintf("User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /admin/\n\nSitemap: %s/sitemap.xml\n", base)
}

func marshal(value any) ([]byte, error) {
	body, err := xml.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), body...), nil
}

func baseURL(siteURL string) string {
	siteURL = strings.TrimSpace(siteURL)
	if siteURL == "" {
		siteURL = "http://localhost:8080"
	}
	return strings.TrimRight(siteURL, "/")
}
