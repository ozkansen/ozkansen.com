package pages

import "ozkansen.com/internal/views/ui"

// HomeView, ana sayfanın veri sözleşmesidir. Şimdilik SampleHome ile statik
// örnek veri taşır; içerik katmanı geldiğinde handler aynı struct'ı DB'den
// doldurur ve templ dosyaları değişmez.
type HomeView struct {
	Name            string
	HeroLines       []ui.HeroLine
	Standfirst      string
	About           string
	Status          ui.Status
	CoverWorks      []ui.WorkItem
	CoverPosts      []ui.PostItem
	Works           []ui.WorkItem
	Posts           []ui.PostItem
	Experience      []ui.ExperienceItem
	ExperienceNote  string
	ExperienceCount string
	ContactNote     string
	Email           string
	Socials         []ui.SocialLink
}

// SampleHome, tasarım önizlemesindeki içerikle aynı örnek veriyi döndürür.
// E-posta, sosyal URL'ler, üçüncü iş ve son iki yazı yer tutucudur.
func SampleHome() HomeView {
	works := []ui.WorkItem{
		{
			Number:  "01",
			Kicker:  "Kamu altyapısı · 2025",
			Title:   "Yüksek trafikli kamu API’si",
			Summary: "Yüksek hacim, ölçülebilir gecikme, kesintisiz sürüm.",
			Year:    "2025",
			Sector:  "Kamu",
			Stack:   "Go · PostgreSQL",
			Href:    "#isler",
		},
		{
			Number:  "02",
			Kicker:  "Güvenlik · 2024",
			Title:   "Sıfırdan kimlik doğrulama katmanı",
			Summary: "Oturum, yetki ve denetim izi tek çatıda.",
			Year:    "2024",
			Sector:  "Güvenlik",
			Stack:   "Go · OIDC · PostgreSQL",
			Href:    "#isler",
		},
		{
			Number:  "03",
			Kicker:  "Altyapı · 2023",
			Title:   "Gözlemlenebilirlik hattı",
			Summary: "Log, metrik ve izlerin tek akışı.",
			Year:    "2023",
			Sector:  "Altyapı",
			Stack:   "Go · OpenTelemetry",
			Href:    "#devam",
		},
	}

	posts := []ui.PostItem{
		{Title: "Go’da graceful shutdown’ı doğru yapmak", DateLabel: "12 Kas 2026", DateISO: "2026-11-12", Href: "#yazilar"},
		{Title: "Bir log satırının peşinden", DateLabel: "3 Eki 2026", DateISO: "2026-10-03", Href: "#yazilar"},
		{Title: "Kimlik doğrulamada yedi yaygın hata", DateLabel: "21 Eyl 2026", DateISO: "2026-09-21", Href: "#tum-yazilar"},
		{Title: "Bir sistemin sınırlarını çizmek", DateLabel: "8 Ağu 2026", DateISO: "2026-08-08", Href: "#tum-yazilar"},
	}

	return HomeView{
		Name: "Özkan Şen",
		HeroLines: []ui.HeroLine{
			{Text: "Yüksek trafikli"},
			{Text: "sistemleri", Emphasis: "sakin"},
			{Text: "tutarım."},
		},
		Standfirst: "Dağıtık servisler, kimlik doğrulama ve güvenlik üzerine çalışıyorum. Savunma sanayiinde yedi yılı aşkın süredir backend sistemleri kuruyorum.",
		About:      "Sistemleri sade, sınırları görünür ve hataları öngörülebilir kurmayı önemsiyorum. Kod kadar cümlenin de okunur olması benim için aynı işin parçası.",
		Status: ui.Status{
			Label: "Şu an",
			Main:  "Savunma sanayii · backend · 7+ yıl",
			Meta:  "Go · kimlik doğrulama · güvenlik",
		},
		CoverWorks: works[:2],
		Works:      works,
		CoverPosts: posts[:2],
		Posts:      posts,
		Experience: []ui.ExperienceItem{
			{Label: "Alan", Value: "Savunma sanayii"},
			{Label: "Rol", Value: "Backend"},
			{Label: "Süre", Value: "7+ yıl"},
			{Label: "Stack", Value: "Go · PostgreSQL · Linux"},
		},
		ExperienceNote:  "Dağıtık sistemler, kimlik doğrulama ve güvenlik altyapıları.",
		ExperienceCount: "7+",
		ContactNote:     "Bir sistem, bir yazı ya da sadece merhaba.",
		Email:           "merhaba@ozkansen.com",
		Socials: []ui.SocialLink{
			{Label: "GitHub", Href: "https://github.com/ozkansen", External: true},
			{Label: "LinkedIn", Href: "https://www.linkedin.com/in/ozkansen", External: true},
			{Label: "RSS", Href: "/rss.xml"},
		},
	}
}
