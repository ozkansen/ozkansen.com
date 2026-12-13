# ozkansen.com

Kişisel dosya: editoryal kapak + devam sayfası. Go + templ + chi + Tailwind v4 + Alpine.js.

## Hızlı başlangıç

```bash
cp .env.example .env
docker compose up -d db

set -a
source .env
set +a

go run ./cmd/seed   # örnek içerik (idempotent)
make dev            # templ + tailwind + air
```

`http://localhost:8080`

`http://localhost:8080/admin` — ilk açılışta `ADMIN_EMAIL` / `ADMIN_PASSWORD` ile yönetici oluşur. Örnek `.env` bilgileri: `ozkan@example.com` / `change-me-please-123`. Üretimde değiştir.

`DATABASE_URL` boş bırakılırsa geliştirmede örnek içerikle çalışır; üretimde zorunludur.

## İçerik modeli

- `homepage` tek satırlık ana sayfa içeriği: hero satırları, standfirst, hakkımda, şu an, deneyim, iletişim.
- `projects`: yayınlanan ve `featured` işler; ana sayfada sıralı ilk 3.
- `posts`: yayınlanan yazılar; en yeni 4.
- Migration'lar `internal/db/migrations` altında gömülüdür ve boot'ta uygulanır (`RUN_MIGRATIONS`).

Seed, `internal/home.Sample()` içeriğini kullanır. Günlük düzenleme `/admin/ana-sayfa` üzerinden yapılır.

## Yönetim

- `/admin/giris`: e-posta + şifre; argon2id hash, PostgreSQL oturumu, CSRF ve 5/15dk giriş sınırı.
- `/admin`: proje/yazı sayaçları.
- `/admin/ana-sayfa`: kapak, şu an, hakkımda, deneyim ve iletişim metinleri; proje sırası/öne çıkarma/yayın ve yazı yayın durumu.
- `/admin/projeler` ve `/admin/yazilar`: tam CRUD; Markdown içerik, slug, özet, sıra, durum. Yazı editöründe htmx canlı Markdown önizleme.
- `/admin/medya`: görsel yükleme, alt metin, kütüphane, Markdown kopyalama ve silme. Editörlerdeki “Görsel ekle” panelinden imlecin olduğu yere Markdown eklenir.
- `/admin/yonlendirmeler`: slug değişimlerinde oluşan 301 kayıtlarını görüntüleme/silme.
- `/admin/hesap`: şifre değiştirme; diğer oturumlar `session_epoch` ile düşer.
- Kaydetmeler htmx ile yerinde; formda kaydedilmemiş değişiklik uyarısı Alpine ile.
- Üretimde `__Host-session`, `Secure` ve `HttpOnly` çerez; `COOKIE_SECURE=true`.

## Medya

- `UPLOAD_DIR` (varsayılan `./uploads`); üretimde kalıcı volume kullan.
- En fazla 5 MB; JPEG, PNG, WebP, GIF. SVG reddedilir; alt metin zorunlu.
- JPEG/PNG yüklemeleri yeniden kodlanır (EXIF temizliği); WebP/GIF orijinal saklanır.
- `/uploads/{ad}` immutable cache ile sunulur; CSP yalnızca self görsellere izin verir.
- Markdown: `![alt](/uploads/ad.webp "caption")`; caption varsa `<figure>/<figcaption>` olarak render edilir, görseller lazy yüklenir.
- İçerikte kullanılan görsel silinemez; önce Markdown’dan kaldırılmalı.
- Görsele tıklayınca tam ekran inceleme açılır: +/−, tekerlek, sürükleme, “Sığdır”, “Orijinal” ve Esc. Klavye odağı overlay içinde kalır; kapanınca görsele döner.

## Public rotalar

- `/` kapak + devam sayfası.
- `/projeler/{slug}` ve `/yazilar/{slug}`: Markdown detay sayfaları, 404 fallback.
- `/hakkimda`: panelden düzenlenen Markdown biyografi.
- `/yazilar`: sayfalı yazı listesi.
- `/projeler`: sayfalı iş listesi.
- `/rss.xml`: son 20 yayın.
- `/sitemap.xml`: ana sayfa + hakkımda + yayınlanan proje/yazılar.
- `/robots.txt`: admin kapalı, sitemap işaretli.
- `/llms.txt`: AI ajanları için özet + bağlantı listesi.
- `/healthz`: DB ping (readiness).
- `SITE_URL` mutlak bağlantılar için kullanılır (üretimde `https://ozkansen.com`).

## Diller

- Yayında yalnızca **TR**; `/en` rotaları henüz açık değil.
- DB hazır: `posts`/`projects` üzerinde `locale` + `translation_key`, `homepage` üzerinde `locale`.
- URL planı hazır: `/en/work/{slug}`, `/en/writing/{slug}`, `/en/about`; TR URL’leri değişmedi.
- `hreflang`, `lang`, `og:locale`, tarih ve nav metinleri locale altyapısına bağlı.
- EN içerik eklenince ilgili satırlar `locale='en'` ve aynı `translation_key` ile oluşturulacak; TR sorguları etkilenmez.

## SEO

- Her public sayfada canonical, OG/Twitter, `og:image`.
- JSON-LD: ana sayfada `Person` + `WebSite`; yazıda `BlogPosting`; projede `CreativeWork`; detaylarda `BreadcrumbList`.
- `/admin/ana-sayfa` içinden düzenlenebilir: OG görseli URL’si, Google/Bing doğrulama kodları ve Hakkımda sayfası Markdown’ı.
- Varsayılan OG görseli: `static/img/og-default.png` (1200×630).

## Komutlar

```bash
make dev        # izleyiciler
make build      # templ + tailwind + go build
make lint       # golangci-lint
go test ./...   # testler
```

## Production

```bash
cp .env.example .env   # POSTGRES_PASSWORD, SITE_URL, COOKIE_SECURE, ADMIN_* güncelle
docker compose up -d --build
```

- `app` + `db` aynı compose’da; PostgreSQL 19 (`postgres:19-alpine`) kullanılır, migration’lar boot’ta uygulanır.
- `db` host’a port açmaz; yerel geliştirmedeki ayrı Postgres konteyneriyle çakışmaz. `psql` için `docker compose exec db psql -U ozkansen -d ozkansen`.
- `app` 8080’i kullanır; compose’tan önce yerel dev sunucusunu durdur.
- Boş veritabanında ana sayfa örnek içerikle oluşturulur; `/admin/ana-sayfa` üzerinden düzenle.
- PostgreSQL 17 veri dizini 19 ile doğrudan açılmaz; major yükseltmede `pg_dump` + restore gerekir.
- `uploads` adlı named volume medya dosyalarını taşır.
- TLS ters proxy’de sonlanıyorsa `SITE_URL=https://...` ve `COOKIE_SECURE=true` kullan.
- Yedek: `make backup` → `backups/db-*.sql.gz` + `backups/uploads-*.tar.gz`.
- `GET /healthz` DB erişimini kontrol eder.

## Tasarım sistemi

`design-system/` altında token'lar, bileşenler ve ekran şartnameleri var. Ana sayfa uygulaması `design-system/screens/home.md` ile eşleşir.

## Notlar

- Fontlar (Newsreader + Inter, Türkçe latin-ext) `static/fonts` altında subset WOFF olarak self-hosted.
- Public sayfada htmx yüklenmez; Alpine yalnızca e-posta kopyalama için kullanılır. Görsel inceleme `static/js/lightbox.js` ile çalışır.
- Markdown görselleri `/uploads` altında; harici görsel URL’leri CSP nedeniyle engellenir.
