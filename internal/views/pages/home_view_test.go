package pages

import "testing"

func TestHomeViewFromSample(t *testing.T) {
	view := SampleHome()

	if view.Name != "Özkan Şen" {
		t.Errorf("Name = %q", view.Name)
	}
	if view.SEOTitle == "" || view.SEODescription == "" {
		t.Error("SEO alanları boş")
	}
	if len(view.HeroLines) != 3 {
		t.Errorf("hero satırı = %d, beklenen 3", len(view.HeroLines))
	}
	if len(view.CoverWorks) != 2 || len(view.Works) != 3 {
		t.Errorf("kapak işi = %d / tüm işler = %d, beklenen 2 / 3", len(view.CoverWorks), len(view.Works))
	}
	if len(view.CoverPosts) != 2 || len(view.Posts) != 4 {
		t.Errorf("kapak yazısı = %d / tüm yazılar = %d, beklenen 2 / 4", len(view.CoverPosts), len(view.Posts))
	}

	firstWork := view.Works[0]
	if firstWork.Number != "01" || firstWork.Kicker != "Kamu · 2025" {
		t.Errorf("ilk iş numarası/kicker = %q / %q", firstWork.Number, firstWork.Kicker)
	}
	if firstWork.Stack != "Go · PostgreSQL" {
		t.Errorf("ilk iş stack = %q", firstWork.Stack)
	}

	firstPost := view.Posts[0]
	if firstPost.DateLabel != "12 Kas 2026" || firstPost.DateISO != "2026-11-12" {
		t.Errorf("ilk yazı tarihi = %q / %q", firstPost.DateLabel, firstPost.DateISO)
	}

	if view.Status.Label != "Şu an" || view.Status.Main == "" {
		t.Errorf("status = %+v", view.Status)
	}
	if len(view.Socials) != 3 {
		t.Errorf("sosyal bağlantı = %d, beklenen 3", len(view.Socials))
	}
}
