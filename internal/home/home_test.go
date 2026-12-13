package home

import (
	"testing"
	"time"
)

func TestDateLabelUsesTurkishMonths(t *testing.T) {
	tests := []struct {
		date time.Time
		want string
	}{
		{time.Date(2026, time.November, 12, 12, 0, 0, 0, time.Local), "12 Kas 2026"},
		{time.Date(2026, time.August, 8, 12, 0, 0, 0, time.Local), "8 Ağu 2026"},
		{time.Date(2026, time.January, 1, 12, 0, 0, 0, time.Local), "1 Oca 2026"},
	}
	for _, test := range tests {
		if got := DateLabel(test.date); got != test.want {
			t.Errorf("DateLabel(%s) = %q, beklenen %q", test.date, got, test.want)
		}
	}
}

func TestSampleContainsHomepageContent(t *testing.T) {
	sample := Sample()

	if sample.Name == "" || sample.SEOTitle == "" || sample.Standfirst == "" {
		t.Fatal("örnek ana sayfa temel metinleri eksik")
	}
	if len(sample.HeroLines) != 3 {
		t.Errorf("hero satırı = %d, beklenen 3", len(sample.HeroLines))
	}
	if len(sample.Works) != 3 {
		t.Errorf("iş sayısı = %d, beklenen 3", len(sample.Works))
	}
	if len(sample.Posts) != 4 {
		t.Errorf("yazı sayısı = %d, beklenen 4", len(sample.Posts))
	}
	if len(sample.Experience) != 4 {
		t.Errorf("deneyim satırı = %d, beklenen 4", len(sample.Experience))
	}
	if sample.Email == "" {
		t.Error("iletişim e-postası eksik")
	}
}
