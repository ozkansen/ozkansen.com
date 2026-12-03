# Kişisel Blog + Yönetim Paneli — Tasarım Dokümanı

**Tarih:** 2026-12-03
**Durum:** Onaylandı
**Kapsam:** ozkansen.com — PostgreSQL'e bağlı, yönetim panelli, editoryal tasarımlı kişisel blog

---

## 1. Amaç ve gerekçe

Mevcut yarım kalmış iskeleti (Go + templ + chi + Tailwind v4 + Alpine + htmx; sağlam middleware, test, Docker temeli) gerçek bir kişisel bloga çevirmek. İçerik PostgreSQL'de tutulur; tek yazar tarayıcıdan yazı/proje yayınlar. Amaç, yayınlama maliyetini "dosya ekle → build → deploy"dan "giriş yap → yaz → yayınla"ya indirmek ve siteyi canlı tutmak.

Önceki `2026-12-02-personal-site-design.md` dokümanı Markdown + `go:embed` ve "CMS/admin yok" diyordu; bu yönde **geçersizdir**. Yalnızca editoryal görsel dil, ton ve içerik ilkeleri (CV yok, kimlik sızdırmayan içerik) korunur.

## 2. Hedefler / hedef olmayanlar / anti-hedefler

**Hedefler**

- Public: ana sayfa, yazı listesi, yazı detayı, etiket, projeler, proje detayı, hakkımda, RSS, sitemap, robots, markalı 404.
- Admin: yazı, proje, etiket, medya, sayfa ve ayar CRUD'u; canlı Markdown önizleme; taslak/yayın akışı.
- PostgreSQL tek doğru kaynak; migration'lar gömülü ve boot'ta uygulanır.
- Erişilebilir (WCAG 2.2 AA), hızlı (Lighthouse Perf ≥95, A11y 100, SEO 100), editoryal tasarım.
- Güvenli oturum, CSRF, rate limit, doğrulanmış görsel yükleme.
- `docker compose up` ile app + db; ilk admin otomatik.
- Mevcut test disiplini korunur, yeni katmanlar test edilir.

**Hedef olmayanlar (v1)**

- Çok kullanıcı/rol, yorum, bülten, i18n, karanlık tema, SPA.
- Üçüncü taraf script/CDN/analytics, harici font servisi.
- S3/object storage, CDN.
- Public full-text arama, revizyon geçmişi, zamanlanmış yayın.
- Medya için gelişmiş görsel editörü (kırpma, filtre).

**Anti-hedefler** (teknik olarak çalışsa da başarısız sayılır)

- Generic dev-portfolio görünümü (koyu zemin + neon accent + şablon hero).
- Derme çatma, stillenmemiş admin.
- Markdown dışı ham HTML enjeksiyonu veya doğrulanmamış dosya yükleme.
- Düzenleme sırasında içerik kaybı.
- Manuel DB adımı gerektiren deploy.

## 3. Kısıtlar

- Stack korunur: Go 1.27, templ, chi, Tailwind v4, Alpine 3.17.5, htmx 4.0.1.
- Tek yazar / tek admin. Arayüz Türkçe.
- Üçüncü taraf frontend varlığı yok; fontlar self-hosted.
- Mevcut `SecureHeaders`, `Logger`, `Recoverer`, `assets`, test ve Docker disiplini korunur.
- Tek binary; admin aynı binary içinde ayrı middleware grubunda. İleride ayrı porta/subdomain'e taşınabilir.
- PostgreSQL 17.

## 4. Yaklaşımlar

### A. Katmanlı monolit + sqlc (seçilen)

`cmd/web` composition root; `internal/{config,db,store,blog,auth,markdown,media,handlers,views}`. Sorgular sqlc ile üretilir, şema goose ile yönetilir, pgx/v5 havuzu kullanılır.

- **Artı:** Tip güvenli sorgular, test edilebilir servis katmanı, içerik türleri büyüdükçe dağılmaz; mevcut kod kalitesine uyar.
- **Eksi:** Kod üretme adımı ve daha fazla dosya.

### B. Pragmatik tek paket

Elle SQL + templ, servis katmanı yok.

- **Artı:** İlk yazıya en hızlı yol.
- **Eksi:** SQL ile HTTP iç içe geçer; proje/medya/etiket eklenince bakımı zorlaşır.

### C. Public + admin ayrı uygulama

Aynı repoda iki binary, iki port.

- **Artı:** Yüzey ayrımı, admin'i ağ seviyesinde kısıtlama.
- **Eksi:** İki deploy/config/migration; kişisel blog için fazla.

**Karar:** A. C ile çelişmez; admin ayrı middleware grubunda tutulur, ileride taşınabilir.

## 5. Veri modeli (PostgreSQL)

| Tablo | Alanlar |
|---|---|
| `users` | `id uuid pk`, `email citext unique`, `password_hash text`, `name text`, `session_epoch int default 0`, `created_at`, `updated_at`, `last_login_at` |
| `sessions` | scs şeması: `token text pk`, `data bytea`, `expiry timestamptz` |
| `posts` | `id uuid pk`, `slug text unique`, `title`, `excerpt`, `content_md`, `cover_media_id uuid null`, `status text check ('draft','published')`, `published_at timestamptz null`, `reading_minutes int`, `author_id uuid`, `created_at`, `updated_at` |
| `tags` | `id uuid pk`, `slug text unique`, `name text` |
| `post_tags` | `post_id`, `tag_id`, `pk(post_id, tag_id)` |
| `projects` | `id uuid pk`, `slug text unique`, `title`, `summary`, `content_md`, `sector`, `role`, `year int`, `stack text[]`, `cover_media_id uuid null`, `sort_order int`, `published bool`, `created_at`, `updated_at` |
| `pages` | `id uuid pk`, `slug text unique`, `title`, `content_md`, `created_at`, `updated_at` |
| `media` | `id uuid pk`, `stored_name text unique`, `original_name`, `mime`, `size_bytes`, `width int null`, `height int null`, `alt_text text not null default ''`, `created_at`, `uploaded_by uuid` |
| `settings` | `key text pk`, `value text` |
| `redirects` | `id uuid pk`, `from_path text unique`, `to_path text`, `created_at` |

**Kararlar**

- Markdown tek kaynak; HTML saklanmaz, okuma anında render edilir. Böylece renderer değişince içerik yeniden üretilmez ve HTML/Markdown drift'i olmaz.
- `cover_media_id` FK `ON DELETE RESTRICT`; kapak olarak kullanılan medya silinemez.
- `session_epoch`: şifre değişince artırılır; eski oturumlar `RequireAdmin`'de düşer.
- `published_at` yalnızca yayına alınınca yazılır; taslakta `NULL`.
- Etiket slug'ı oluşturulduktan sonra sabittir; yalnızca adı değişir (kırık link olmaz).

**İndeksler**

`posts(status, published_at desc)`, `posts(slug)`, `projects(published, sort_order)`, `media(created_at desc)`, `redirects(from_path)`.

**Seed**

`cmd/seed` örnek yazı/proje/etiket ve admin oluşturur; geliştirme ve demo için. Üretimde admin bootstrap env ile yapılır.

## 6. URL şeması

**Public**

| Yol | İçerik |
|---|---|
| `/` | Hero + son yazılar + öne çıkan projeler |
| `/yazilar` | Yazı listesi, 10/sayfa, `?sayfa=N` |
| `/yazilar/{slug}` | Yazı detayı |
| `/etiket/{slug}` | Etikete göre yazılar |
| `/projeler` | Proje listesi |
| `/projeler/{slug}` | Proje detayı |
| `/hakkimda` | `pages` kaydından |
| `/{slug}` | Diğer sayfalar (rezerve slug korumalı) |
| `/rss.xml` | RSS 2.0, son 20 yayın |
| `/sitemap.xml` | Dinamik |
| `/robots.txt` | Statik |
| `/healthz` | DB ping (liveness/readiness) |

Rezerve slug'lar: `admin`, `yazilar`, `projeler`, `etiket`, `hakkimda` (nav'da ayrıca bağlanır), `static`, `uploads`, `rss.xml`, `sitemap.xml`, `robots.txt`, `healthz`, `api`. Sayfa kaydında bu slug'lar reddedilir.

**Admin**

| Yol | İçerik |
|---|---|
| `/admin` | Dashboard |
| `/admin/giris`, `/admin/cikis` | Login/logout |
| `/admin/yazilar` | Liste + arama/filtre |
| `/admin/yazilar/yeni`, `/admin/yazilar/{id}/duzenle` | Editör |
| `/admin/yazilar/onizleme` | htmx preview fragment |
| `/admin/projeler`, `/admin/projeler/yeni`, `/admin/projeler/{id}/duzenle` | Proje CRUD |
| `/admin/etiketler` | Etiket CRUD |
| `/admin/medya` | Medya kütüphanesi + upload |
| `/admin/sayfalar`, `/admin/sayfalar/{id}/duzenle` | Sayfa CRUD |
| `/admin/ayarlar` | Site ayarları + yönlendirmeler |
| `/admin/hesap` | Şifre değiştirme |

Admin içinde uuid, public'te slug kullanılır.

## 7. Mimari ve paketler

```
cmd/web/                 composition root: config, logger, pool, migrate, router, shutdown
cmd/seed/                örnek içerik + admin oluşturma
internal/config/         env parse + doğrulama
internal/db/             pgxpool, gömülü goose migration, ping
internal/store/          sqlc üretimi, queries/*.sql, Querier arayüzü
internal/blog/           Post/Project/Page/Tag servisleri, slugify, okuma süresi, sayfalama, redirect
internal/auth/           scs manager, argon2id, login/logout, CSRF, rate limit, RequireAdmin
internal/markdown/       goldmark + Chroma renderer
internal/media/          upload doğrulama, varyant üretimi, disk saklama, servis
internal/handlers/       public + admin handler'ları, CSRF/RequireAdmin middleware
internal/views/layout/   Head, Public/Admin kabukları
internal/views/ui/       SectionLabel, PostCard, ProjectCard, Tag, Pagination, Prose, Flash
internal/views/pages/    public sayfalar
internal/views/admin/    admin sayfaları
internal/assets/         mevcut
internal/httputil/       mevcut
internal/middleware/     mevcut
```

**Bağımlılıklar**

- `github.com/jackc/pgx/v5` (+ `pgxpool`)
- `github.com/sqlc-dev/sqlc` (geliştirme aracı)
- `github.com/pressly/goose/v3`
- `github.com/yuin/goldmark`, `github.com/yuin/goldmark-highlighting/v2`, `github.com/alecthomas/chroma/v2`
- `github.com/alexedwards/scs/v2` + `scs/pgxstore`
- `github.com/alexedwards/argon2id`
- `github.com/disintegration/imaging`
- `github.com/google/uuid`

**Boot sırası**

1. Config doğrula (eksik `DATABASE_URL`/`SESSION_SECRET` üretimde fail-fast).
2. Logger kur.
3. pgx pool aç, ping et.
4. Migration'ları uygula (`RUN_MIGRATIONS`).
5. Admin bootstrap (users boşsa ve env varsa).
6. Router'ı kur, dinle.
7. Sinyalde graceful shutdown; pool'u kapat.

## 8. Auth ve güvenlik

- **Oturum:** `scs` server-side, PostgreSQL store. Dev'de cookie adı `session`, `Secure=false`; üretimde `__Host-session`, `Secure=true`, `HttpOnly`, `SameSite=Lax`, `Path=/`. 12 saat idle / 7 gün absolute.
- **Şifre:** argon2id, PHC string (`alexedwards/argon2id`). Parametreler OWASP önerisi (m=64MB, t=1, p=4).
- **İlk admin:** `users` boşsa `ADMIN_EMAIL` + `ADMIN_PASSWORD` ile boot'ta oluşturulur; yoksa uyarı loglanır. `cmd/seed` ve `make admin-password` alternatifleri.
- **Şifre değişimi:** `/admin/hesap`; mevcut şifre doğrulanır, `session_epoch` artırılır, diğer oturumlar düşer.
- **CSRF:** rastgele nonce üretilir; session'da `HMAC-SHA256(SESSION_SECRET, nonce)` saklanır; tüm `POST/PUT/PATCH/DELETE` formlarında hidden `_csrf`; htmx formları aynı alanı taşır. Hatalı/eksik token → 403. `SESSION_SECRET` burada gerçek işlev görür.
- **Rate limit:** login için IP + e-posta anahtarıyla in-memory 5 deneme / 15 dk; tek instance için yeterli.
- **Upload:** maks 5 MB; `jpeg/png/webp/gif`; `http.DetectContentType` ile sniff; rastgele dosya adı; SVG reddedilir; `/uploads/{ad}` `nosniff` + immutable cache. Magic byte ile uzantı uyuşmazlığı reddedilir.
- **CSP:** mevcut politika korunur; `img-src 'self' data:`, `form-action 'self'` eklenir. Alpine için `'unsafe-eval'` bilinen borç (wiki I15).
- **Proxy:** `TRUSTED_PROXIES` (CIDR listesi). Boşsa `X-Forwarded-For/Proto` yok sayılır; doluysa yalnızca güvenilir kaynaktan gelen başlıklar dikkate alınır (gerçek IP + HSTS).
- **Admin yanıtları:** `Cache-Control: no-store`.
- **Markdown:** ham HTML kapalı; yalnızca admin yazar.

## 9. Markdown hattı

- goldmark: GFM, footnote, linkify, otomatik heading ID.
- Chroma: class tabanlı highlight; CSS build sırasında üretilip `input.css`'e eklenir.
- Ham HTML kapalı (`WithUnsafe` kullanılmaz).
- `excerpt` boşsa düz metinden 160 karakter.
- Okuma süresi: 200 kelime/dk, minimum 1.
- Preview: `POST /admin/yazilar/onizleme`, htmx `delay:500ms`, aynı renderer; taslak içerik kaydedilmeden render edilir.
- Kod bloklarında Alpine "kopyala" düğmesi.

## 10. Tasarım sistemi

**Renk**

| Token | Değer | Kullanım |
|---|---|---|
| `paper` | `#FAF9F6` | zemin |
| `ink` | `#1A1A18` | ana metin |
| `muted` | `#6B6B66` | ikincil |
| `rule` | `#E3E0D8` | çizgi |
| `accent` | `#1F5136` | bağlantı/vurgu |
| `accent-soft` | `#E8EFE9` | etiket zemini |

**Tipografi**

- Display: Newsreader (variable serif, latin-ext); gövde: Inter.
- Self-hosted `woff2`, yalnızca kullanılan ağırlıklar, toplam < 120 KB, `preload`, `font-display: swap`.
- Taban 18px; 1.25 ölçek; okuma 68ch; hero `clamp(2.75rem, 6vw, 4.5rem)`.
- Etiket/meta: Inter uppercase, 12–13px, `letter-spacing: .08em`.

**Izgara / boşluk**

- 4px taban; bölüm aralığı 96–128px (mobil 56–72px).
- Geniş blok 1100px; ana sayfada masaüstünde 2/3 + 1/3 asimetri.

**Admin**

- Aynı tokenlar, daha yoğun: sol sidebar, üst bar, mobil drawer, tablolar, form kontrolleri, durum rozetleri.

**Hareket**

- 150–250ms ease-out; yalnızca opacity/transform; `prefers-reduced-motion` kapatır. Scroll animasyonu/parallax yok.

**Bileşenler**

`Head` (meta/OG/JSON-LD), `Header`, `Footer`, `SectionLabel`, `PostCard`, `ProjectCard`, `Tag`, `Pagination`, `Prose`, `EmptyState`, `Flash`; admin: `Sidebar`, `Topbar`, `PostForm`, `ProjectForm`, `MediaPicker`, `Table`, `StatusBadge`, `ConfirmButton`.

## 11. Admin ekranları ve etkileşim

- **Dashboard:** yayında/taslak yazı, proje, medya sayaçları; son düzenlenenler; hızlı eylemler.
- **Yazı listesi:** arama + durum filtresi (`hx-get` ile tablo fragment); satır içi yayınla/taslağa al (`hx-patch`); onaylı silme.
- **Editör:** başlık, otomatik slug (Alpine önizleme + sunucu doğrulama), excerpt, Markdown textarea + canlı önizleme sekmeleri, etiket seçimi, kapak seçimi, durum, "Taslak kaydet"/"Yayınla".
- **Medya:** sürükle-bırak yükleme (`hx-encoding="multipart/form-data"`), alt metin, kopyala/ekle, silme (referans kontrollü).
- **Proje/etiket/sayfa/ayarlar:** benzer CRUD.
- **Alpine:** mobil menü, dropdown, kopyala, karakter sayacı, onay diyaloğu, dirty-state uyarısı.
- **htmx:** hedefli istekler; public'te `hx-boost` yok; JS kapalıyken sayfalama ve formlar çalışır.
- **Düzenleme kaybı:** dirty durumda `beforeunload`; hatalı formda alanlar korunarak yeniden render; "Taslak kaydet". Otomatik kayıt/revizyon yok.

## 12. SEO

- Her sayfada `title`, `description`, canonical, OG/Twitter.
- JSON-LD: `Person` (site), `BlogPosting` (yazı), `CreativeWork` (proje).
- `/rss.xml`: son 20 yayın; `/sitemap.xml`: yazı + proje + sayfalar; `/robots.txt` sitemap'e işaret eder.
- Slug değişiminde otomatik 301; 404 öncesi redirect tablosu kontrol edilir.
- Public HTML: `Cache-Control: public, max-age=0, must-revalidate`; uploads immutable.

## 13. Konfigürasyon, Docker ve dağıtım

**Env**

| Değişken | Açıklama |
|---|---|
| `APP_ENV` | `development` / `production` |
| `PORT` | varsayılan `8080` |
| `DATABASE_URL` | zorunlu |
| `STATIC_DIR` | varsayılan `./static` |
| `UPLOAD_DIR` | varsayılan `./uploads` |
| `SESSION_SECRET` | üretimde zorunlu, ≥32 bayt |
| `COOKIE_SECURE` | varsayılan `APP_ENV=production` |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | ilk boot bootstrap |
| `SITE_URL` | canonical/OG için |
| `RUN_MIGRATIONS` | varsayılan `true` |
| `TRUSTED_PROXIES` | CIDR listesi; boşsa başlıklar yok sayılır |

**Docker**

- Mevcut multi-stage Docker korunur; migration binary içine gömülür.
- `docker-compose.yml`: `postgres:17-alpine` (volume + healthcheck) + `app` (`depends_on: service_healthy`, uploads volume, port).
- Runtime non-root; uploads dizini uid 1000 yazılabilir.
- Üretim hedefi: VPS + compose; TLS ters proxy'de (Caddy/Traefik) sonlanır, `TRUSTED_PROXIES` ayarlanır. Yönetilen Postgres istenirse yalnızca `DATABASE_URL` değişir.
- Yedekleme: günlük `pg_dump` cron'u + uploads volume yedeği (README'de).

**Dev akışı**

`docker compose up -d db` → `.env` → `make dev` (templ + tailwind + air).

## 14. Test ve kalite

- **Birim:** markdown render, slugify (Türkçe karakterler), okuma süresi, excerpt, argon2 doğrula, CSRF, upload doğrulama, redirect zinciri.
- **Store:** sqlc `Querier` arayüzü + fake ile handler testleri; `TEST_DATABASE_URL` varsa gerçek Postgres entegrasyon testi (migration up/down dahil).
- **Handler:** `httptest` + gerçek router; mevcut router testleri yeni sayfalara göre güncellenir; `/api/status` testi kaldırılır, `/healthz` eklenir.
- **CI:** `templ generate`, `go vet`, `golangci-lint`, `go test ./...`.
- **Wiki:** faz sonunda `docs/wiki` güncellenir (yeni node'lar: DB, Store, Auth, Admin, Blog).

## 15. Fazlar

1. **Altyapı:** config, pgx pool, şema + migration, sqlc, seed, compose, `/healthz`, fail-fast boot.
2. **Auth + admin iskeleti:** scs, CSRF, rate limit, login/logout, admin layout, dashboard.
3. **İçerik:** yazı CRUD, Markdown + önizleme, etiket, medya; public yazı listesi/detay/etiket + ana sayfa.
4. **Projeler + sayfalar + ayarlar:** proje CRUD + public, `pages` (hakkımda), site ayarları, redirect yönetimi.
5. **Cila:** RSS/sitemap/JSON-LD, fontlar, erişilebilirlik, Lighthouse, test kapsamı, wiki.

**Büyüklük:** Bir proje, ~6–10 gün (içerik yazımı hariç).

## 16. Başarı ölçütleri

- Admin giriş yapıp taslak oluşturur, önizler, görsel yükler, etiketler, yayınlar; public anında görür; RSS/sitemap içerir.
- `docker compose up` ile app + db ayağa kalkar, migration uygulanır, ilk admin oluşur.
- CSRF'siz mutasyon 403; SVG/yanlış tip yükleme reddedilir; Markdown ham HTML çalıştırmaz.
- Slug değişiminde eski URL 301 döner.
- Lighthouse: Performance ≥95, Accessibility 100, SEO 100.
- Mevcut + yeni testler yeşil.

## 17. Builder'a bırakılanlar

- Admin ekranlarının tam yerleşimi ve mikro-kopya.
- Etiket taksonomisi ve başlangıç içeriği.
- Proje detayında vaka çalışması bölümlerinin kullanımı.
- Hero'da portre kullanımı.
- Chroma teması.
- Boş durum metinleri.

## 18. Kararlar (tasarım sahibinin)

1. Türkçe URL şeması (`/yazilar`, `/projeler`, `/hakkimda`).
2. Markdown-only + okuma anında render; HTML kolonu yok.
3. scs + argon2id + `__Host-` cookie (üretim).
4. Yerel disk upload + 480/1600px varyant.
5. Özel `.prose-editorial`; Tailwind typography eklentisi yok.
6. Public'te `hx-boost` yok; hedefli htmx.
7. Slug değişiminde otomatik 301 tablosu; zincirler tek adıma düzleştirilir.
8. Env ile admin bootstrap + `cmd/seed`; 10/sayfa.
9. Admin aynı binary, ayrı middleware grubu.
10. Deploy: VPS + docker-compose (Postgres dahil); `DATABASE_URL` ile yönetilen Postgres de desteklenir.

## 19. Builder check sonrası kesinleşen kararlar

1. **Dev cookie:** `APP_ENV=development` → `session`, `Secure=false`; üretim → `__Host-session`, `Secure=true`.
2. **Sayfalar:** `/{slug}` ile servis; rezerve slug listesi; yalnızca `hakkimda` nav'da; tüm sayfalar sitemap'te.
3. **Şifre:** `/admin/hesap` + `make admin-password` kurtarma; `session_epoch` ile diğer oturumlar düşer.
4. **Redirect:** yalnızca yayınlanmış yazı/proje/sayfa slug'ında; taslakta yok; zincir düzleştirme; ayarlarda salt-okunur liste + silme.
5. **Medya silme:** kapak referansı varsa engelle (409); Markdown'da geçiyorsa uyar + onayla izin ver; FK `RESTRICT`.
6. **Proxy:** `TRUSTED_PROXIES`; boşsa `X-Forwarded-*` yok sayılır.
7. **Görsel varyantları:** 480px ve 1600px, format korunur (JPEG q82); WebP orijinal olarak sunulur (imaging WebP encode etmez); `srcset` + boyut + lazy.
8. **Alt metin:** `media.alt_text`; kapakta boşsa yazı/proje başlığına düşer.
9. **Düzenleme kaybı:** `beforeunload` + hatalı formda alan koruma + "Taslak kaydet"; otomatik kayıt/revizyon yok.
