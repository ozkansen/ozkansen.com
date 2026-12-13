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
		ExperienceNote:     "Dağıtık sistemler, kimlik doğrulama ve güvenlik altyapıları.",
		ExperienceCount:    "7+",
		ContactNote:        "Bir sistem, bir yazı ya da sadece merhaba.",
		Email:              "merhaba@ozkansen.com",
		OGImageURL:         "/static/img/og-default.png",
		GoogleVerification: "",
		BingVerification:   "",
		AboutPageMD: `Yedi yılı aşkın süredir dağıtık sistemler, kimlik doğrulama ve güvenlik altyapıları kuruyorum. İşin merkezinde her zaman aynı soru var: bu sistem, yük altında ve sınırları belirsizken de sakin kalabilir mi?

## Nasıl çalışırım

- Önce sınırları çizerim: hangi veri kimin sorumluluğunda, hangi karar nerede verilmeli?
- Sonra en küçük doğru çözümü kurarım; erken soyutlama yerine ölçülebilir sadeleştirme.
- Hatayı görünür kılarım: log, metrik ve izler aynı bağlamda okunmalı.
- Yazıyı da kod kadar ciddiye alırım; okunmayan bir karar, verilmemiş bir karardır.

## Şu an

Savunma sanayiinde backend sistemleri kuruyorum. Go, PostgreSQL ve Linux ana çalışma alanım; kimlik doğrulama ve gözlemlenebilirlik en çok eğildiğim başlıklar.

Bu sayfa bir CV değil; seçilmiş işlerin, yazıların ve yaklaşımın kısa bir dosyası.`,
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
				ContentMD: "## Bağlam\n\nKamuya açık bir API, günlük yoğun trafikte hem hızlı hem öngörülebilir olmak zorundaydı. Mevcut sürümde gecikme ve hata oranı birlikte yükseliyordu.\n\n## Yaklaşım\n\nSorguları sınırladım, sıcak yolları ayrı tuttum ve dağıtık izleme ekledim. Sürüm çıkışı geri alınabilir hale geldi.\n\n## Sonuç\n\nYüksek hacimde ölçülebilir gecikme ve kesintisiz sürüm.",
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
				ContentMD: "## Bağlam\n\nBirden fazla servis, aynı kullanıcıyı farklı biçimlerde doğruluyordu. Yetki kararları dağılmış, denetim izi parçalıydı.\n\n## Yaklaşım\n\nOIDC tabanlı tek bir oturum katmanı kurdum. Yetki kararlarını servis sınırlarında açık hale getirdim; her karar denetim izine yazıldı.\n\n## Sonuç\n\nOturum, yetki ve denetim izi tek çatıda; yeni servisler aynı katmanı kullanıyor.",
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
				ContentMD: "## Bağlam\n\nOlaylar farklı panellerde, farklı zaman dilimlerinde ve farklı kimliklerle görünüyordu. Tek bir isteğin peşinden gitmek dakikalar alıyordu.\n\n## Yaklaşım\n\nLog, metrik ve izleri ortak bir bağlam kimliği altında topladım. OpenTelemetry ile servis sınırlarını görünür kıldım.\n\n## Sonuç\n\nBir olay artık tek ekranda, uçtan uca izlenebiliyor.",
				Sector:    "Altyapı",
				Role:      "Backend",
				Year:      2023,
				Stack:     []string{"Go", "OpenTelemetry"},
				SortOrder: 3,
				Featured:  true,
			},
		},
		Posts: []Post{
			{
				Slug:           "graceful-shutdown",
				Title:          "Go’da graceful shutdown’ı doğru yapmak",
				Excerpt:        "Kapanma sinyalini doğru yakalamak ve uçuştaki istekleri kaybetmemek.",
				ContentMD:      "Bir kapanma sinyali geldiğinde süreç hemen ölmemeli. Yeni istekleri kapatıp uçuştaki istekleri beklemek gerekir.\n\n## Sıra\n\n1. Sinyali yakala.\n2. Dinleyiciyi kapat.\n3. Bağlantı havuzunu boşalt.\n4. Zaman aşımını logla.\n\n`context.WithTimeout` burada disiplin sağlar. Süre biterse kapanma zorlanır; ama önce elden gelen yapılır.\n\n## Sonuç\n\nKapanma sırasında tek bir istek bile yarıda kalmıyor.",
				PublishedAt:    sampleDate(2026, time.November, 12),
				ReadingMinutes: 2,
			},
			{
				Slug:           "log-satiri",
				Title:          "Bir log satırının peşinden",
				Excerpt:        "Tek bir log satırından başlayan bir üretim hikâyesi.",
				ContentMD:      "Üretimde tek bir log satırı, saatlerce süren bir kovalamacanın başlangıcı olabilir. Önemli olan satırın kendisi değil, taşıdığı bağlam.\n\n## Bağlam\n\nİstek kimliği, kullanıcı kimliği ve servis adı aynı satırda yoksa log okumak tahmine dönüşür.\n\n## Ders\n\nLog satırını yazarken bir sonraki okuyucuyu düşünmek, hata ayıklamayı dakikalara indiriyor.",
				PublishedAt:    sampleDate(2026, time.October, 3),
				ReadingMinutes: 1,
			},
			{
				Slug:           "kimlik-dogrulamada-yedi-hata",
				Title:          "Kimlik doğrulamada yedi yaygın hata",
				Excerpt:        "Oturum, yetki ve denetim izinde sık görülen tuzaklar.",
				ContentMD:      "Kimlik doğrulama, “giriş yapıldı mı” sorusundan çok daha fazlasıdır. Oturumun ömrü, yetkinin kapsamı ve kararın izi birlikte tasarlanmalıdır.\n\n## Yaygın tuzaklar\n\n- Oturumu yalnızca istemcide tutmak.\n- Yetkiyi kullanıcı adına göre vermek.\n- Denetim izini sonradan eklemeye çalışmak.\n- Süresi dolmuş oturumu sessizce yenilemek.\n\n## Yaklaşım\n\nHer karar tek bir yerde verilmeli ve aynı yerde kaydedilmeli.",
				PublishedAt:    sampleDate(2026, time.September, 21),
				ReadingMinutes: 3,
			},
			{
				Slug:           "sistemin-sinirlari",
				Title:          "Bir sistemin sınırlarını çizmek",
				Excerpt:        "Sorumlulukları ayırmanın sade bir yolu.",
				ContentMD:      "İyi bir sistem, ne yapmadığını da bilir. Sınırları çizmek, kod yazmaktan önce gelen bir tasarım kararıdır.\n\n## Üç soru\n\n1. Bu veri kimin sorumluluğunda?\n2. Bu karar nerede verilmeli?\n3. Hata olduğunda kim uyarılmalı?\n\nBu sorular netleşince servis sınırları da kendiliğinden netleşiyor.",
				PublishedAt:    sampleDate(2026, time.August, 8),
				ReadingMinutes: 1,
			},
		},
	}
}

func sampleDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.Local)
}
