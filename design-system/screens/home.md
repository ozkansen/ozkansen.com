# home

# Ana Sayfa — Kapak + Devam

**Durum:** Uygulandı — templ + Tailwind + Alpine
**Kapsam:** `/` — herkese açık ana sayfa
**Kaynak:** `design-system/preview/source.html` (onaylanan görsel referans)

## 1. Amaç

Ziyaretçi ilk ekranda kim olduğunu, ne yaptığını ve şu an nerede durduğunu anlar. İlk ekran bir dergi kapağı gibi tek ekranda kapanır; hemen altında aynı dosyanın devamı gelir: tüm işler, yazılar, deneyim ve iletişim. Yüksek çözünürlüklü ekranlarda kapak sonsuz gerilmez; devam sayfası görünür.

## 2. Yapı

```
Masthead
Kapak (min 100svh - header, max 860px)
  HeroStatement      8 kolon
  AboutNote          hero altında
  StatusBand         hero'nun dibinde
  Index (teaser)     4 kolon
    Seçili işler     2 öğe
    Yazılar          2 öğe
Devam (Continuation Sheet)
  Folio: DOSYA 02 · DEVAM
  Tüm işler          3 öğe, tam genişlik ledger
  Yazılar            4 öğe
  Deneyim            4 satır (alan/rol/süre/stack)
  İletişim           büyük e-posta + sosyal
FooterRail           telif + başa dön
```

## 3. Yerleşim ve ölçüler

- Kapak: 12 kolon; hero `1 / 9`, index `9 / 13`. 900px altında tek kolon.
- Maksimum genişlik: 1160px; 1600px+ için 1320px. Gutter `clamp(1.25rem, 3vw, 2.75rem)`.
- Kapak yüksekliği: `min(calc(100svh - header), 860px)`. 1440x900'de header + kapak = 900px; devam tam katlanın altında başlar. 1200px+ yükseklikte DOSYA 02 etiketi ilk ekranın altında görünür.
- 1600px+ genişlikte hero `clamp(5.5rem, 6.2vw, 6.5rem)` (max 104px).
- Devam: tam genişlik; ledger satırı `4.5rem | 1fr | 13rem | auto`; yazı/deneyim `7fr / 5fr`; iletişim `1fr / auto`.
- Bölüm aralığı: masaüstü 64px civarı; devam bloğu `clamp(4rem, 8vh, 7rem)`.

## 4. Bileşenler ve tokenlar

| Bileşen | Kullanım | Ana tokenlar |
|---|---|---|
| Masthead | Wordmark, 3 nav + İletişim | `color.canvas`, `color.border.base`, `color.accent.primary` |
| HeroStatement | Tek h1 + standfirst | `typography.hero.*`, `typography.standfirst.*`, `layout.reading` |
| StatusBand | Şu an bilgisi | `color.accent.primary`, `color.accent.contrast` |
| SectionLabel | Bölüm başlığı + sayaç | `typography.label.*`, `color.border.base` |
| IndexItem | Kapak teaser satırı | `typography.display.family`, `color.accent.primary`, `motion.fast` |
| WorkLedgerRow | Devam iş satırı | `typography.display.family`, `color.border.base`, `spacing.xl` |
| ExperienceStrip | Alan/rol/süre/stack | `typography.display.family`, `typography.label.*` |
| ContactBlock | E-posta + sosyal | `color.accent.primary`, `typography.display.family` |
| FooterRail | Telif + başa dön | `color.text.secondary`, `color.accent.primary` |

Kart, gölge, gradyan ve yuvarlak yüzey yok. Tek dolgu alanı yeşil StatusBand'dır.

## 5. İçerik

- h1: "Yüksek trafikli sistemleri sakin tutarım." — "sakin" italik.
- Standfirst: "Dağıtık servisler, kimlik doğrulama ve güvenlik üzerine çalışıyorum. Savunma sanayiinde yedi yılı aşkın süredir backend sistemleri kuruyorum."
- Hakkımda notu: sistemleri sade, sınırları görünür kurma yaklaşımı; "Dosyayı aç" bağlantısı.
- Status: "Savunma sanayii · backend · 7+ yıl" + "Go · kimlik doğrulama · güvenlik".
- Kapak işleri: kamu API'si, kimlik doğrulama katmanı.
- Kapak yazıları: graceful shutdown, log satırı.
- Devam işleri: yukarıdakiler + gözlemlenebilirlik hattı.
- Devam yazıları: 4 öğe (kapaktaki 2 + 2 yeni).
- Deneyim: Alan / Savunma sanayii; Rol / Backend; Süre / 7+ yıl; Stack / Go · PostgreSQL · Linux.
- İletişim: büyük e-posta bağlantısı; GitHub, LinkedIn, RSS.
- **Uygulama öncesi doğrulanacak yer tutucular:** e-posta adresi, iş yılları, üçüncü iş başlığı, son iki yazı başlığı/tarihi, sosyal URL'ler.

## 6. Durumlar ve etkileşim

- Bağlantılar: hover'da renk/alt çizgi; klavye odağında 2px yeşil dış halka.
- IndexItem / WorkLedgerRow: hover/odakta numara ve ok yeşil; başlık 3-4px sağa; 140ms; yalnız renk/transform.
- Mobil menü yok; üç bağlantı satır içinde. JS yalnız gerekli değilse eklenmez.
- `prefers-reduced-motion: reduce` tüm geçişleri ve yumuşak kaydırmayı kapatır.
- Önizlemedeki Sıkı/Ferah düğmesi ürüne dahil değildir.

## 7. Duyarlı davranış

- **1600px+:** genişlik 1320px, hero max 104px; kapak 860px'te sabit.
- **1440×900:** kapak tam ekran; devam katlanın altında.
- **1200px+ yükseklik:** kapak 860px; DOSYA 02 etiketi görünür.
- **900px altı:** tek kolon; kapak doğal yükseklik; devam altında; deneyim üst kural alır.
- **640px altı:** masthead iki satır; status band yığılır; ledger 3 kolon; başlık 1.4rem.
- **480px altı:** hero 2.75rem; yazı satırı tek kolon; e-posta 1.9rem.

## 8. Erişilebilirlik

- Tek h1; devamda sıralı h2'ler. Atlama bağlantısı, `lang="tr"`.
- Görünür odak: 2px `color.focus`, 3px offset. Yeşil zemin üzerinde krem odak.
- Kontrast: ana metin 16:1, ikincil 5.6:1, yeşil/kağıt 8:1, krem/yeşil 8.3:1.
- Satırın tamamı tek bağlantı; numara ve ok `aria-hidden`; deneyim `dl/dt/dd`.
- Dokunma hedefleri 24x24px üstü; nav/footer bağlantılarına dikey padding.

## 9. Kabul ölçütleri

- 1440×900'de kapak tam viewport; yatay kaydırma yok.
- 1200px+ yükseklikte "DOSYA 02 · DEVAM" ilk ekranda görünür.
- 1600px+ genişlikte içerik 1320px ve hero 104px; taşma yok.
- 390px'de tek kolon; metin kesilmez; e-posta ve ledger okunur.
- Lighthouse: Accessibility 100, Best Practices 100; SEO gerçek sunucuda robots/sitemap ile 100 hedefi.
- Tüm içerikte işveren/müşteri adı yok; CV yok.

## 10. Uygulama notları

- **Bileşenler:** `internal/views/ui/components.templ`; ana sayfa `internal/views/pages/home.templ`; kabuk `internal/views/layout/base.templ`.
- **Veri sözleşmesi:** `pages.HomeView` + `pages.SampleHome`; içerik katmanı geldiğinde handler aynı struct'ı DB'den doldurur.
- **Fontlar:** Newsreader 400 normal/italic + Inter 400/500, Türkçe latin-ext korunarak subset WOFF. Toplam ~173 KB. WOFF2'ye geçiş ayrı optimizasyon.
- **Alpine:** yalnızca e-posta kopyalama; htmx public sayfada yüklenmiyor.
- **Doğrulama:** 1440×900'de kapak 900px'te biter; 1920×1080'de devam etiketi görünür; 390px'de tek kolon. Lighthouse A11y/Best Practices/SEO: 100/100/100.
- **Bekleyen rotalar:** `/projeler/{slug}`, `/yazilar/{slug}`, `/hakkimda`, `/rss.xml`; kart başlıkları şimdilik sayfa içi çapa kullanıyor.
- **Yer tutucular:** e-posta, sosyal URL'ler, üçüncü iş ve son iki yazı.
