# Design decisions

These decisions preserve user intent across future design and implementation work.

## Initial direction

- **visual-direction:** "Editoryal 'dosya kapağı': kağıt zemin, mürekkep metin, tek koyu yeşil vurgu; sakin ama keskin." — Kullanıcı mevcut koyu demo yerine onaylı editoryal yönü seçti.
- **homepage-scope:** "Ana sayfa tek ekranda öz: isim, konum cümlesi, şu an, 2 seçili iş, 2 yazı, iletişim." — Kullanıcı 'ilgi çekici kompakt' istedi ve tek ekran seçeneğini seçti.
- **density:** "Kompakt ama sıkışık değil: sıkı ızgara, kısa metin, 4px taban, küçük gövde yazısı yok." — Kompaktlık talebinin okunabilirliği feda etmeden yorumu.
- **theme:** "Yalnızca açık tema; karanlık tema v1 dışı." — Onaylı tasarım dokümanındaki karar; CSP/FOUC karmaşasını erteler.
- **typography:** "Newsreader display + Inter gövde; latin-ext, self-hosted woff2." — Onaylı görsel dil; üçüncü font ailesi eklenmez.
- **accent:** "Tek vurgu: koyu yeşil #1F5136; bağlantı, şerit ve odak aynı rolden türetilir." — Onaylı palet; birden fazla accent yok.
- **surfaces:** "Kart, gölge, gradyan ve yuvarlak yüzey yok; 1px kurallar ve düz bloklar." — Editoryal baskı hissi ve generic kart estetiğinden kaçınma.
- **motion:** "140-220ms; yalnız opacity/renk/transform; prefers-reduced-motion kapatır." — Onaylı hareket bütçesi.
- **content:** "Türkçe; CV yok; işveren/müşteri adı yok; sektör + rol + yıl." — Onaylı gizlilik ve içerik ilkeleri.

## 2026-12-13 — Yüksek çözünürlüklü ve uzun ekranlar için kapak yüksekliğini sınırla; 1600px+ genişlikte içerik ve hero ölçeğini büyüt; kapak altında ikinci dosya bölümüne yer aç.

Yüksek çözünürlükte kapak 860px'te sabitlenir; 1600px+ için genişlik 1320px ve hero 104px'e kadar büyür. Kapak altında tüm işler, yazılar, deneyim ve iletişimden oluşan ikinci dosya bölümü akar.

- Version: 0.2.0 (MINOR)
- Token: `layout.maxWide`
- Token: `layout.coverMax`
- Token: `typography.hero.sizeWide`
- Token: `breakpoints.xl`

## 2026-12-13 — Onaylanan kapak + devam sayfası yapısını, yüksek çözünürlük davranışını ve yeni bileşenleri tasarım sistemine kaydet.

Ana sayfa kapak + devam sayfası olarak ikiye ayrıldı: kapak 860px'te sabit, altında tüm işler, yazılar, deneyim ve iletişim. 1600px+ için genişlik 1320px ve hero 104px.

- Version: 0.3.0 (MINOR)

