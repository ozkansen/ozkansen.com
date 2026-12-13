package home

import "time"

// Sample, veritabanı boşken ve seed sırasında kullanılan örnek içeriktir.
// E-posta, sosyal URL'ler ve üçüncü iş yer tutucudur.
func Sample() Home {
	return Home{
		Name:                   "Özkan Şen",
		SEOTitle:               "Özkan Şen — Backend sistemler ve güvenlik",
		SEODescription:         "Dağıtık sistemler, kimlik doğrulama ve güvenlik üzerine çalışan Özkan Şen'in kişisel dosyası.",
		FolioLeft:              "Dosya 01 · 2026",
		FolioRight:             "Backend / Güvenlik",
		ContinuationFolioLeft:  "Dosya 02 · Devam",
		ContinuationFolioRight: "İşler / Yazılar / Deneyim",
		HeroLines: []HeroLine{
			{Text: "Yüksek trafikli"},
			{Text: "sistemleri", Emphasis: "sakin"},
			{Text: "tutarım."},
		},
		Standfirst:     "Dağıtık servisler, kimlik doğrulama ve güvenlik üzerine çalışıyorum. Savunma sanayiinde yedi yılı aşkın süredir backend sistemleri kuruyorum.",
		About:          "Sistemleri sade, sınırları görünür ve hataları öngörülebilir kurmayı önemsiyorum. Kod kadar cümlenin de okunur olması benim için aynı işin parçası.",
		AboutLinkLabel: "Dosyayı aç",
		StatusLabel:    "Şu an",
		StatusMain:     "Savunma sanayii · backend · 7+ yıl",
		StatusMeta:     "Go · kimlik doğrulama · güvenlik",
		Experience: []Experience{
			{Label: "Alan", Value: "Savunma sanayii"},
			{Label: "Rol", Value: "Backend"},
			{Label: "Süre", Value: "7+ yıl"},
			{Label: "Stack", Value: "Go · PostgreSQL · Linux"},
		},
		ExperienceNote:  "Dağıtık sistemler, kimlik doğrulama ve güvenlik altyapıları.",
		ExperienceCount: "7+",
		ContactNote:     "Bir sistem, bir yazı ya da sadece merhaba.",
		Email:           "merhaba@ozkansen.com",
		Socials: []Social{
			{Label: "GitHub", Href: "https://github.com/ozkansen", External: true},
			{Label: "LinkedIn", Href: "https://www.linkedin.com/in/ozkansen", External: true},
			{Label: "RSS", Href: "/rss.xml"},
		},
		Works: []Work{
			{
				Slug:      "kamu-api",
				Title:     "Yüksek trafikli kamu API’si",
				Summary:   "Yüksek hacim, ölçülebilir gecikme, kesintisiz sürüm.",
				Sector:    "Kamu",
				Role:      "Backend lead",
				Year:      2025,
				Stack:     []string{"Go", "PostgreSQL"},
				SortOrder: 1,
				Featured:  true,
			},
			{
				Slug:      "kimlik-dogrulama",
				Title:     "Sıfırdan kimlik doğrulama katmanı",
				Summary:   "Oturum, yetki ve denetim izi tek çatıda.",
				Sector:    "Güvenlik",
				Role:      "Backend",
				Year:      2024,
				Stack:     []string{"Go", "OIDC", "PostgreSQL"},
				SortOrder: 2,
				Featured:  true,
			},
			{
				Slug:      "gozlemlenebilirlik",
				Title:     "Gözlemlenebilirlik hattı",
				Summary:   "Log, metrik ve izlerin tek akışı.",
				Sector:    "Altyapı",
				Role:      "Backend",
				Year:      2023,
				Stack:     []string{"Go", "OpenTelemetry"},
				SortOrder: 3,
				Featured:  true,
			},
		},
		Posts: []Post{
			{Slug: "graceful-shutdown", Title: "Go’da graceful shutdown’ı doğru yapmak", Excerpt: "Kapanma sinyalini doğru yakalamak ve uçuştaki istekleri kaybetmemek.", PublishedAt: sampleDate(2026, time.November, 12)},
			{Slug: "log-satiri", Title: "Bir log satırının peşinden", Excerpt: "Tek bir log satırından başlayan bir üretim hikâyesi.", PublishedAt: sampleDate(2026, time.October, 3)},
			{Slug: "kimlik-dogrulamada-yedi-hata", Title: "Kimlik doğrulamada yedi yaygın hata", Excerpt: "Oturum, yetki ve denetim izinde sık görülen tuzaklar.", PublishedAt: sampleDate(2026, time.September, 21)},
			{Slug: "sistemin-sinirlari", Title: "Bir sistemin sınırlarını çizmek", Excerpt: "Sorumlulukları ayırmanın sade bir yolu.", PublishedAt: sampleDate(2026, time.August, 8)},
		},
	}
}

func sampleDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.Local)
}
