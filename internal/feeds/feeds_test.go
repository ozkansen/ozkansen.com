package feeds

import (
	"strings"
	"testing"
	"time"

	"ozkansen.com/internal/home"
)

func TestRSSContainsPostAndEscapes(t *testing.T) {
	published := time.Date(2026, time.November, 12, 12, 0, 0, 0, time.UTC)
	body, err := RSS("https://example.com/", []home.PostDetail{{
		Slug:        "graceful-shutdown",
		Title:       "Shutdown & kapanma",
		Excerpt:     "Kısa özet",
		PublishedAt: &published,
	}})
	if err != nil {
		t.Fatalf("RSS: %v", err)
	}
	xml := string(body)
	for _, want := range []string{
		"<rss",
		"https://example.com/yazilar/graceful-shutdown",
		"Shutdown &amp; kapanma",
		"12 Nov 2026",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("RSS %q içermiyor", want)
		}
	}
}

func TestSitemapContainsHomeAndDetails(t *testing.T) {
	body, err := Sitemap("https://example.com", []home.SitemapItem{
		{Path: "/projeler/kamu-api"},
		{Path: "/yazilar/graceful-shutdown", LastMod: time.Date(2026, time.November, 12, 0, 0, 0, 0, time.UTC)},
	})
	if err != nil {
		t.Fatalf("Sitemap: %v", err)
	}
	xml := string(body)
	for _, want := range []string{
		"<urlset",
		"https://example.com/",
		"https://example.com/projeler/kamu-api",
		"https://example.com/yazilar/graceful-shutdown",
		"<lastmod>2026-11-12</lastmod>",
	} {
		if !strings.Contains(xml, want) {
			t.Errorf("sitemap %q içermiyor", want)
		}
	}
}

func TestRobotsDisallowsAdmin(t *testing.T) {
	body := Robots("https://example.com/")
	if !strings.Contains(body, "Disallow: /admin") {
		t.Error("robots admin'i kapatmıyor")
	}
	if !strings.Contains(body, "Sitemap: https://example.com/sitemap.xml") {
		t.Error("robots sitemap'e işaret etmiyor")
	}
}
