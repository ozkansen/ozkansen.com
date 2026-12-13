package ui

// HeroLine, ana sayfa başlığının tek satırını temsil eder. Emphasis doluysa
// satırın sonundaki bu kelime italik serif olarak vurgulanır.
type HeroLine struct {
	Text     string
	Emphasis string
}

// WorkItem, kapaktaki IndexItem ve devam sayfasındaki WorkLedgerRow için
// ortak iş görünümüdür. Href şimdilik sayfa içi çapa; proje detay rotası
// eklendiğinde /projeler/{slug} ile değiştirilecek.
type WorkItem struct {
	Number  string
	Kicker  string
	Title   string
	Summary string
	Year    string
	Sector  string
	Stack   string
	Href    string
}

// PostItem, yazı listesi satırıdır. DateISO <time datetime> için kullanılır.
type PostItem struct {
	Title     string
	Excerpt   string
	DateLabel string
	DateISO   string
	Href      string
}

// ExperienceItem, şirket adı vermeden alan/rol/süre/stack özetidir.
type ExperienceItem struct {
	Label string
	Value string
}

// SocialLink, iletişim bloğundaki dış bağlantıdır.
type SocialLink struct {
	Label    string
	Href     string
	External bool
}

// Status, kapaktaki yeşil "Şu an" şeridinin içeriğidir.
type Status struct {
	Label string
	Main  string
	Meta  string
}
