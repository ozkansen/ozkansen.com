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

`DATABASE_URL` boş bırakılırsa geliştirmede örnek içerikle çalışır; üretimde zorunludur.

## İçerik modeli

- `homepage` tek satırlık ana sayfa içeriği: hero satırları, standfirst, hakkımda, şu an, deneyim, iletişim.
- `projects`: yayınlanan ve `featured` işler; ana sayfada sıralı ilk 3.
- `posts`: yayınlanan yazılar; en yeni 4.
- Migration'lar `internal/db/migrations` altında gömülüdür ve boot'ta uygulanır (`RUN_MIGRATIONS`).

Seed, `internal/home.Sample()` içeriğini kullanır. Yeni içerik için `cmd/seed` yerine ileride admin paneli (htmx) eklenecek.

## Komutlar

```bash
make dev        # izleyiciler
make build      # templ + tailwind + go build
make lint       # golangci-lint
go test ./...   # testler
```

## Tasarım sistemi

`design-system/` altında token'lar, bileşenler ve ekran şartnameleri var. Ana sayfa uygulaması `design-system/screens/home.md` ile eşleşir.

## Notlar

- Fontlar (Newsreader + Inter, Türkçe latin-ext) `static/fonts` altında subset WOFF olarak self-hosted.
- Public sayfada htmx yüklenmez; Alpine yalnızca e-posta kopyalama için kullanılır.
- `/projeler/{slug}`, `/yazilar/{slug}`, `/hakkimda`, `/rss.xml` sonraki fazda.
