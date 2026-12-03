# Kişisel Blog + Yönetim Paneli Uygulama Planı

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mevcut Go/templ iskeletini PostgreSQL'e bağlı, `/admin` panelli, editoryal tasarımlı bir kişisel bloga dönüştürmek.

**Architecture:** Katmanlı monolit. `cmd/web` composition root; `internal/{config,db,store,blog,auth,markdown,media,handlers,views}`. Sorgular sqlc ile üretilir, şema goose ile yönetilir, pgx/v5 havuzu kullanılır. Admin aynı binary içinde ayrı middleware grubundadır.

**Tech Stack:** Go 1.27, templ, chi v5, Tailwind v4, Alpine 3.17.5, htmx 4.0.1, PostgreSQL 17, pgx/v5, sqlc, goose, goldmark + Chroma, scs, argon2id, disintegration/imaging.

**Spec:** `docs/superpowers/specs/2026-12-03-personal-blog-design.md`

## Global Constraints

- Go 1.27; templ, chi, Tailwind v4, Alpine 3.17.5, htmx 4.0.1 sürümleri korunur. Üçüncü taraf frontend varlığı yok.
- PostgreSQL 17. Tüm zamanlar UTC saklanır, arayüzde `Europe/Istanbul` (UTC+3, sabit) gösterilir.
- Sayfalama 10 kayıt/sayfa. Özet 160 karakter. Okuma süresi 200 kelime/dk, minimum 1.
- Görsel yükleme maksimum 5 MiB; `jpeg/png/webp/gif`; SVG yasak. Varyantlar 480px ve 1600px, format korunur, JPEG kalite 82.
- argon2id: m=64 MiB, t=1, p=4, salt 16 bayt, key 32 bayt; PHC string.
- Login rate limit: 5 deneme / 15 dk (IP + e-posta). Oturum: 12 saat idle, 7 gün absolute.
- Cookie: dev `session` (`Secure=false`), prod `__Host-session` (`Secure=true`); `HttpOnly`, `SameSite=Lax`, `Path=/`.
- Slug: ASCII, küçük harf, maksimum 80 karakter. Türkçe karakterler dönüştürülür (`ç→c, ğ→g, ı→i, İ→i, ö→o, ş→s, ü→u`).
- Tüm admin mutasyonları CSRF korumalı; admin yanıtları `Cache-Control: no-store`.
- Markdown ham HTML kapalı. Arayüz Türkçe; URL'ler ASCII Türkçe (`/yazilar`, `/projeler`, `/hakkimda`).
- Public HTML `Cache-Control: public, max-age=0, must-revalidate`; `/uploads/*` immutable; `/static/js/*` mevcut immutable politikası.
- Testler `go test ./...` ile; DB entegrasyon testleri `TEST_DATABASE_URL` yoksa `t.Skip`.

## Review Focus

1. **Türkçe karakterler:** Başlık `İçerik Yönetimi` slug'a `icerik-yonetimi` olmalı; tarih `12 Kas 2026` gösterilmeli. Test: Task 4.
2. **Taslak sızıntısı:** `draft` yazı public listede, detayda, RSS'te ve sitemap'te görünmemeli; detay 404 dönmeli. Test: Task 16, Task 20.
3. **CSRF:** Token'sız/yanlış token'lı admin POST/PUT/PATCH/DELETE 403 dönmeli; htmx formları da aynı alanı taşımalı. Test: Task 9, Task 13.
4. **Upload kötüye kullanımı:** 5 MiB üstü, SVG ve magic-byte uyuşmayan dosya reddedilmeli; kapak olarak kullanılan medya silinememeli. Test: Task 14.
5. **Oturum ve proxy:** Şifre değişince eski oturum düşmeli; güvenilmeyen kaynaktan gelen `X-Forwarded-For/Proto` yok sayılmalı. Test: Task 8, Task 10.
6. **Boş içerik:** Hiç yazı/proje yokken ana sayfa ve listeler boş durum metniyle 200 dönmeli, panic etmemeli. Test: Task 16.

---

## File Map

```
cmd/web/main.go                      mevcut; config/pool/migrate/router kurulumu
cmd/web/router_test.go               kaldırılır (handler testlerine taşınır)
cmd/seed/main.go                     örnek içerik + admin
cmd/adminpass/main.go                şifre sıfırlama
cmd/chroma-css/main.go               Chroma CSS üretici
internal/config/config.go            env + doğrulama
internal/db/db.go                    pgxpool + goose
internal/db/migrations/00001_init.sql
internal/store/...                   sqlc üretimi + queries/*.sql
internal/blog/{types,errors,slug,date,posts,projects,pages,tags,settings,redirects}.go
internal/auth/{password,session,middleware,csrf,ratelimit,bootstrap}.go
internal/markdown/render.go
internal/media/{service,variants,dao}.go
internal/handlers/{app,routes,render,public,admin_posts,admin_media,admin_projects,admin_pages,admin_tags,admin_settings,auth,health}.go
internal/views/layout/{head,public,admin}.templ
internal/views/ui/*.templ
internal/views/pages/*.templ
internal/views/admin/*.templ
internal/middleware/proxy.go         güvenilir proxy / gerçek IP
internal/middleware/secureheaders.go mevcut; IsHTTPS kullanacak
internal/middleware/logging.go       mevcut; ClientIP kullanacak
static/css/{input.css,chroma.css}
static/fonts/*.woff2
sqlc.yaml
docker-compose.yml
db/init/01-test-db.sql
.env.example
Makefile, Dockerfile, .gitignore, README.md
```

---

### Task 1: Konfigürasyon

**Files:**
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

**Interfaces:**
- Produces: `config.Config`, `func Load(getenv func(string) string) (Config, error)`.

- [ ] **Step 1: Write the failing tests**

```go
func TestLoadDevelopmentDefaults(t *testing.T) {
	cfg, err := Load(mapGetenv(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil { t.Fatal(err) }
	if cfg.Port != "8080" || cfg.StaticDir != "./static" || cfg.UploadDir != "./uploads" { t.Fatalf("varsayılanlar yanlış: %+v", cfg) }
	if cfg.CookieSecure { t.Fatal("development'ta Secure kapalı olmalı") }
	if !cfg.RunMigrations { t.Fatal("RUN_MIGRATIONS varsayılan true olmalı") }
	if len(cfg.SessionSecret) < 32 { t.Fatal("development için en az 32 baytlık geliştirme secret'ı gerekli") }
}

func TestLoadProductionRequiresSessionSecret(t *testing.T) {
	_, err := Load(mapGetenv(map[string]string{"APP_ENV": "production", "DATABASE_URL": "postgres://x"}))
	if err == nil { t.Fatal("üretimde SESSION_SECRET yokken hata bekleniyordu") }
}

func TestLoadTrustedProxies(t *testing.T) {
	cfg, err := Load(mapGetenv(map[string]string{
		"DATABASE_URL": "postgres://x", "TRUSTED_PROXIES": "10.0.0.0/8, 192.168.1.0/24",
	}))
	if err != nil { t.Fatal(err) }
	if len(cfg.TrustedProxies) != 2 { t.Fatalf("prefix sayısı = %d, beklenen 2", len(cfg.TrustedProxies)) }
}
```

Also cover: `DATABASE_URL` yoksa hata; `RUN_MIGRATIONS=false`; geçersiz CIDR hatası; üretimde `COOKIE_SECURE` varsayılan true.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/config -v`
Expected: FAIL (`undefined: Load`).

- [ ] **Step 3: Implement config**

`Config` alanları: `AppEnv, Port, DatabaseURL, StaticDir, UploadDir, SessionSecret, CookieSecure, AdminEmail, AdminPassword, SiteURL, RunMigrations, TrustedProxies []netip.Prefix`.

Doğrulama sırası: `DATABASE_URL` zorunlu → `APP_ENV` (varsayılan `development`) → port/static/upload varsayılanları (`SITE_URL` development'ta `http://localhost:8080`, üretimde zorunlu) → `SESSION_SECRET` (üretimde ≥32 bayt zorunlu; development'ta `dev-insecure-session-secret-32-bytes` varsayılanı + `slog.Warn`) → `COOKIE_SECURE` (üretimde true) → `RUN_MIGRATIONS` (varsayılan true) → `TRUSTED_PROXIES` (`netip.ParsePrefix`, boşlukları kırparak).

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/config -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/config
git commit -m "feat(config): env tabanlı yapılandırma ve doğrulama"
```

---

### Task 2: Veritabanı havuzu, şema ve migration

**Files:**
- Create: `internal/db/db.go`, `internal/db/migrations/00001_init.sql`
- Create: `db/init/01-test-db.sql`
- Test: `internal/db/db_test.go`

**Interfaces:**
- Produces: `func Open(ctx context.Context, databaseURL string) (*pgxpool.Pool, error)`, `func Migrate(ctx context.Context, pool *pgxpool.Pool) error`, `func Ping(ctx context.Context, pool *pgxpool.Pool) error`.

- [ ] **Step 1: Write the failing tests (gated)**

`TestOpenRejectsBadURL` her zaman çalışır. `TestMigrateUpDown` ve `TestPing` `TEST_DATABASE_URL` yoksa `t.Skip`. Migration testi: `Migrate` → `users, posts, tags, post_tags, projects, pages, media, settings, redirects, sessions` tablolarını sorgula; ardından `goose.DownTo(..., 0)` ile geri al ve tabloların gittiğini doğrula.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/db -v`
Expected: FAIL (`undefined: Open`).

- [ ] **Step 3: Write the migration**

`00001_init.sql` goose Up/Down. Up içeriği:

```sql
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email citext NOT NULL UNIQUE,
  password_hash text NOT NULL,
  name text NOT NULL DEFAULT '',
  session_epoch integer NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  last_login_at timestamptz
);

CREATE TABLE sessions (
  token text PRIMARY KEY,
  data bytea NOT NULL,
  expiry timestamptz NOT NULL
);
CREATE INDEX sessions_expiry_idx ON sessions (expiry);

CREATE TABLE media (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  stored_name text NOT NULL UNIQUE,
  original_name text NOT NULL,
  mime text NOT NULL,
  size_bytes bigint NOT NULL,
  width integer,
  height integer,
  alt_text text NOT NULL DEFAULT '',
  uploaded_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE posts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug text NOT NULL UNIQUE,
  title text NOT NULL,
  excerpt text NOT NULL DEFAULT '',
  content_md text NOT NULL,
  cover_media_id uuid REFERENCES media(id) ON DELETE RESTRICT,
  status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published')),
  published_at timestamptz,
  reading_minutes integer NOT NULL DEFAULT 1,
  author_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tags (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug text NOT NULL UNIQUE,
  name text NOT NULL
);

CREATE TABLE post_tags (
  post_id uuid NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  tag_id uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  PRIMARY KEY (post_id, tag_id)
);
CREATE INDEX post_tags_tag_idx ON post_tags (tag_id);

CREATE TABLE projects (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug text NOT NULL UNIQUE,
  title text NOT NULL,
  summary text NOT NULL DEFAULT '',
  content_md text NOT NULL,
  sector text NOT NULL DEFAULT '',
  role text NOT NULL DEFAULT '',
  year integer,
  stack text[] NOT NULL DEFAULT '{}',
  cover_media_id uuid REFERENCES media(id) ON DELETE RESTRICT,
  sort_order integer NOT NULL DEFAULT 0,
  published boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE pages (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  slug text NOT NULL UNIQUE,
  title text NOT NULL,
  content_md text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE settings (
  key text PRIMARY KEY,
  value text NOT NULL
);

CREATE TABLE redirects (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  from_path text NOT NULL UNIQUE,
  to_path text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX posts_status_published_idx ON posts (status, published_at DESC);
CREATE INDEX projects_published_sort_idx ON projects (published, sort_order);
CREATE INDEX media_created_idx ON media (created_at DESC);

INSERT INTO settings (key, value) VALUES
  ('site_title', 'Özkan Şen'),
  ('site_description', 'Backend sistemler ve güvenli altyapılar üzerine yazılar.'),
  ('author_name', 'Özkan Şen'),
  ('email', ''),
  ('github_url', ''),
  ('linkedin_url', '')
ON CONFLICT (key) DO NOTHING;
```

Down: tabloları bağımlılık sırasıyla `DROP TABLE IF EXISTS`.

Önce bağımlılıkları ekle: `go get github.com/jackc/pgx/v5 github.com/pressly/goose/v3 github.com/google/uuid`.

`db.go`: `pgxpool.New` + `Ping`; `Migrate` goose `SetBaseFS`/`SetDialect("postgres")` + `stdlib.OpenDBFromPool`; `Ping` pool ping. `db/init/01-test-db.sql`: `CREATE DATABASE blog_test;`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `TEST_DATABASE_URL='postgres://blog:blog@localhost:5432/blog_test?sslmode=disable' go test ./internal/db -v`
Expected: PASS; env yoksa migration testleri SKIP.

- [ ] **Step 5: Commit**

```bash
git add internal/db db/init
git commit -m "feat(db): pgx havuzu ve ilk migration şeması"
```

---

### Task 3: sqlc sorguları ve store üretimi

**Files:**
- Create: `sqlc.yaml`
- Create: `internal/store/queries/{users,posts,tags,projects,pages,media,settings,redirects}.sql`
- Generated: `internal/store/*.go`
- Test: `internal/store/store_test.go`
- Modify: `Makefile` (`install`, `generate`)

**Interfaces:**
- Produces: `store.Queries`, `store.Querier` (sqlc `emit_interface: true`).
- Query adları aşağıdaki gibi olmalı; servisler bunları kullanır.

```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "internal/db/migrations"
    queries: "internal/store/queries"
    gen:
      go:
        package: "store"
        out: "internal/store"
        sql_package: "pgx/v5"
        emit_interface: true
        emit_pointers_for_null_types: true
        overrides:
          - db_type: "uuid"
            go_type: "github.com/google/uuid.UUID"
          - db_type: "uuid"
            nullable: true
            go_type: "github.com/google/uuid.UUID"
            pointer: true
          - db_type: "citext"
            go_type: "string"
```

- [ ] **Step 1: Write the failing integration test**

`TestPostLifecycleQueries` (`TEST_DATABASE_URL` yoksa skip): migration uygula → `CreateUser` → `CreatePost` (draft) → `ListPublishedPosts` boş → `SetPostStatus(published)` → `ListPublishedPosts` 1 kayıt ve `published_at` dolu → `GetPublishedPostBySlug` döner → taslak slug'ı `GetPublishedPostBySlug` ile bulunamaz. Ayrıca `UpsertRedirect` + `GetRedirect` döner.

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/store -v`
Expected: FAIL (`no Go files` / `undefined: store.Queries`).

- [ ] **Step 3: Write queries and generate**

Zorunlu query adları:
- users: `GetUserByEmail`, `GetUserByID`, `CountUsers`, `CreateUser`, `UpdateUserPassword` (hash + epoch + updated_at), `TouchUserLogin`.
- posts: `CountPublishedPosts`, `ListPublishedPosts`, `CountPublishedPostsByTag`, `ListPublishedPostsByTag`, `LatestPublishedPosts`, `GetPublishedPostBySlug`, `GetPostByID`, `GetPostBySlug`, `ListAdminPosts`, `CreatePost`, `UpdatePost`, `SetPostStatus`, `DeletePost`, `PostSlugTaken`, `PreviousPublishedPost`, `NextPublishedPost`.
- tags: `ListTags`, `GetTagBySlug`, `GetTagByID`, `CreateTag`, `UpdateTag`, `DeleteTag`, `ListTagsForPost`, `ListTagsForPosts` (post id dizisi), `SetPostTags` (önce `DeletePostTags`).
- projects: `ListPublishedProjects`, `GetPublishedProjectBySlug`, `GetProjectByID`, `CreateProject`, `UpdateProject`, `DeleteProject`, `ProjectSlugTaken`, `CountProjects`.
- pages: `ListPages`, `GetPageBySlug`, `GetPageByID`, `CreatePage`, `UpdatePage`, `DeletePage`, `PageSlugTaken`.
- media: `CreateMedia`, `GetMedia`, `ListMedia`, `UpdateMediaAlt`, `DeleteMedia`, `CountMedia`, `CountMediaCoverReferences`, `CountMediaInlineReferences` (`content_md`/`summary` içinde `ILIKE '%' || $1 || '%'`).
- settings: `ListSettings`, `UpsertSetting`.
- redirects: `GetRedirect`, `UpsertRedirect` (`ON CONFLICT (from_path) DO UPDATE SET to_path`), `UpdateRedirectsTarget` (`SET to_path = $1 WHERE to_path = $2`), `ListRedirects`, `DeleteRedirect`.
- sayımlar: `CountDraftPosts`, `RecentAdminPosts` (`ORDER BY updated_at DESC LIMIT $1`), `ListTagsWithCounts`.

`make install` içine `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`; yeni hedef: `generate: templ generate && sqlc generate && go run ./cmd/chroma-css > static/css/chroma.css` (chroma komutu Task 5'te eklenecek; o zamana kadar hedefi sadece templ+sqlc yap).

`make generate && go build ./...` ile üret. `internal/store/*.go` üretilen kod olduğu için `.golangci.yml` exclusion listesine `internal/store` ekle.

- [ ] **Step 4: Run tests to verify they pass**

Run: `TEST_DATABASE_URL='postgres://blog:blog@localhost:5432/blog_test?sslmode=disable' go test ./internal/store -v`
Expected: PASS / SKIP.

- [ ] **Step 5: Commit**

```bash
git add sqlc.yaml internal/store Makefile
git commit -m "feat(store): sqlc şema sorguları ve üretilen store"
```

---

### Task 4: Slug, tarih ve içerik yardımcıları

**Files:**
- Create: `internal/blog/slug.go`, `internal/blog/date.go`
- Test: `internal/blog/slug_test.go`, `internal/blog/date_test.go`

**Interfaces:**
- Produces: `func Slugify(s string) string`, `func FormatDateTR(t time.Time) string`, `func FormatDateISO(t time.Time) string`.

- [ ] **Step 1: Write the failing tests**

```go
func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Go'da Graceful Shutdown": "go-da-graceful-shutdown",
		"İçerik Yönetimi":         "icerik-yonetimi",
		"ÇĞİÖŞÜ":                  "cgiosu",
		"  Çok   boşluk  ":        "cok-bosluk",
		"API & HTTP/2":            "api-http-2",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want { t.Errorf("Slugify(%q) = %q, beklenen %q", in, got, want) }
	}
}

func TestSlugifyMaxLength(t *testing.T) {
	got := Slugify(strings.Repeat("kelime ", 40))
	if len([]rune(got)) > 80 { t.Fatalf("slug %d rune, maksimum 80", len([]rune(got))) }
	if strings.HasSuffix(got, "-") { t.Fatal("slug tire ile bitmemeli") }
}

func TestFormatDateTR(t *testing.T) {
	d := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	if got := FormatDateTR(d); got != "12 Kas 2026" { t.Fatalf("got %q", got) }
	if got := FormatDateISO(d); got != "2026-11-12" { t.Fatalf("got %q", got) }
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/blog -v`
Expected: FAIL (`undefined: Slugify`).

- [ ] **Step 3: Implement**

`Slugify`: rune bazlı Türkçe harita (hem büyük hem küçük), ASCII'ye indir, harf/rakam dışını `-`, tekrarları tek tire, baş/son tire kırp, 80 rune'da kes ve son tireyi temizle. `trt = time.FixedZone("TRT", 3*3600)`; Türkçe ay kısaltmaları `Oca, Şub, Mar, Nis, May, Haz, Tem, Ağu, Eyl, Eki, Kas, Ara`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/blog -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/blog
git commit -m "feat(blog): slug ve tarih yardımcıları"
```

---

### Task 5: Markdown renderer + Chroma CSS

**Files:**
- Create: `internal/markdown/render.go`, `internal/markdown/render_test.go`
- Create: `cmd/chroma-css/main.go`
- Create: `static/css/chroma.css` (üretilen, commit edilir)
- Modify: `static/css/input.css`, `Makefile`

**Interfaces:**
- Produces: `func New() *Renderer`, `(*Renderer).Render(src string) (template.HTML, error)`, `(*Renderer).PlainText(src string) string`, `(*Renderer).Excerpt(src string, max int) string`, `(*Renderer).ReadingMinutes(src string) int`.

- [ ] **Step 1: Write the failing tests**

```go
func TestRenderRawHTMLDisabled(t *testing.T) {
	out, err := New().Render("<script>alert(1)</script>\n\n**kalın**")
	if err != nil { t.Fatal(err) }
	if strings.Contains(string(out), "<script>") { t.Fatal("ham HTML çıktıya sızdı") }
	if !strings.Contains(string(out), "<strong>kalın</strong>") { t.Fatal("Markdown render edilmedi") }
}

func TestRenderGFMAndCode(t *testing.T) {
	out, _ := New().Render("|a|b|\n|-|-|\n|1|2|\n\n```go\nfunc main() {}\n```")
	if !strings.Contains(string(out), "<table>") { t.Fatal("GFM tablo yok") }
	if !strings.Contains(string(out), `class="chroma"`) { t.Fatal("Chroma highlight yok") }
}

func TestReadingMinutesAndExcerpt(t *testing.T) {
	r := New()
	if got := r.ReadingMinutes(strings.Repeat("kelime ", 200)); got != 1 { t.Fatalf("got %d", got) }
	if got := r.ReadingMinutes(strings.Repeat("kelime ", 201)); got != 2 { t.Fatalf("got %d", got) }
	if got := r.Excerpt("# Başlık\n\n**özet** metin", 160); strings.Contains(got, "#") || strings.Contains(got, "**") { t.Fatalf("markdown temizlenmedi: %q", got) }
}
```

Ayrıca: heading ID (`<h2 id="bolum">`), linkify, `PlainText` kod bloklarını atar.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/markdown -v`
Expected: FAIL (`undefined: New`).

- [ ] **Step 3: Implement**

Önce: `go get github.com/yuin/goldmark github.com/yuin/goldmark-highlighting/v2 github.com/alecthomas/chroma/v2`.

goldmark: `extension.GFM`, `extension.Footnote`, `extension.Linkify`, `parser.WithAutoHeadingID`; renderer `html.WithUnsafe()` **kullanılmaz**. Highlighting: `highlighting.NewHighlighting(highlighting.WithStyle("github"), highlighting.WithFormatOptions(html.WithClasses(true)))`. `PlainText` AST walk ile `Text` node'larını toplar. `Excerpt`: PlainText → whitespace sadeleştir → 160 rune + `…`.

`cmd/chroma-css` `styles.Get("github")` + `styles.WriteCSS(os.Stdout, style)`. `make chroma` hedefi bu komutu `static/css/chroma.css`'e yazar. `input.css` içine `@import "./chroma.css";` ekle. `make build`/`make dev` chroma hedefini çalıştırsın.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/markdown -v && make chroma && npx tailwindcss -i ./static/css/input.css -o /tmp/blog.css --minify`
Expected: PASS; CSS üretimi hatasız.

- [ ] **Step 5: Commit**

```bash
git add internal/markdown cmd/chroma-css static/css Makefile
git commit -m "feat(markdown): goldmark renderer ve chroma stilleri"
```

---

### Task 6: Blog servisi — yazılar ve yönlendirme

**Files:**
- Create: `internal/blog/types.go`, `internal/blog/errors.go`, `internal/blog/posts.go`
- Test: `internal/blog/posts_test.go`, `internal/blog/posts_integration_test.go`

**Interfaces:**
- Produces:
```go
const PageSize = 10

type Service struct{ q store.Querier; renderer *markdown.Renderer }
func New(q store.Querier, renderer *markdown.Renderer) *Service
func (s *Service) Settings(ctx context.Context) (Settings, error)

type PostInput struct {
	Title, Slug, Excerpt, ContentMD, Status string
	CoverMediaID *uuid.UUID
	TagIDs []uuid.UUID
}
type PostFilter struct{ Query, Status string }

func (s *Service) CreatePost(ctx context.Context, authorID uuid.UUID, in PostInput) (uuid.UUID, error)
func (s *Service) UpdatePost(ctx context.Context, id uuid.UUID, in PostInput) error
func (s *Service) GetPost(ctx context.Context, id uuid.UUID) (Post, error)
func (s *Service) GetPostBySlug(ctx context.Context, slug string) (Post, error)
func (s *Service) GetPublishedPostBySlug(ctx context.Context, slug string) (Post, error)
func (s *Service) ListPublished(ctx context.Context, page int) (PostPage, error)
func (s *Service) ListPublishedByTag(ctx context.Context, tagSlug string, page int) (PostPage, error)
func (s *Service) Latest(ctx context.Context, limit int) ([]PostSummary, error)
func (s *Service) ListAdmin(ctx context.Context, f PostFilter) ([]PostSummary, error)
func (s *Service) AdjacentPosts(ctx context.Context, post Post) (prev, next *PostSummary, error)
func (s *Service) SetPublished(ctx context.Context, id uuid.UUID, published bool) error
func (s *Service) DeletePost(ctx context.Context, id uuid.UUID) error
func (s *Service) RedirectTarget(ctx context.Context, path string) (string, error)
```

`types.go` tüm domain tiplerini tanımlar (metotlar sonraki task'larda eklenir): `Post` (ID, Slug, Title, Excerpt, ContentMD, Status, CoverMediaID, PublishedAt, ReadingMinutes, CreatedAt, UpdatedAt, Tags), `PostSummary`, `PostPage{Posts, Page, TotalPages, Total}`, `Tag`, `Settings{SiteTitle, SiteDescription, AuthorName, Email, GitHubURL, LinkedInURL string}`, `Counts{PostsPublished, PostsDraft, Projects, Media int}`, `Project`, `ProjectSummary`, `Page`, `SitemapEntry{Loc string; LastMod time.Time}`. Hatalar: `ErrNotFound`, `ErrSlugTaken`, `ValidationError{Fields map[string]string}`.

`Settings(ctx)`: `ListSettings` → map; eksik anahtarlar için boş string. `CreatePost`/`UpdatePost`: `excerpt` boşsa `renderer.Excerpt(contentMD, 160)`, `reading_minutes = renderer.ReadingMinutes(contentMD)`.

- [ ] **Step 1: Write the failing tests**

Unit: `TestValidatePostInput` (boş başlık, boş içerik, geçersiz durum → `ValidationError`; geçerli → nil), `TestShouldRedirect` (draft slug değişimi → false; published slug değişimi → true; published aynı slug → false).

Integration (`TEST_DATABASE_URL`, skip yoksa): `TestCreatePublishPost` (draft public listede yok → publish → listede var, `published_at` dolu, okuma süresi ≥1) ve `TestSlugChangeCreatesFlattenedRedirect`:
1. Yayınlanmış yazı `a` → slug `b` yap → `redirects` içinde `/yazilar/a` → `/yazilar/b`.
2. Slug `c` yap → `/yazilar/a` ve `/yazilar/b` ikisi de `/yazilar/c`'ye gitmeli (zincir yok).
3. `RedirectTarget(ctx, "/yazilar/a") == "/yazilar/c"`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/blog -v`
Expected: FAIL (`undefined: Service`).

- [ ] **Step 3: Implement**

`CreatePost`: validate → slug boşsa `Slugify(title)` → `PostSlugTaken` → `CreatePost` + `SetPostTags` → `ReadingMinutes(ContentMD)`. `Status == "published"` ise `published_at = now()`.

`UpdatePost`: eski kaydı al → validate → slug çakışması (`PostSlugTaken` id hariç) → güncelle → etiketleri değiştir → eski `status == published` ve slug değiştiyse `recordRedirect("/yazilar/"+old, "/yazilar/"+new)`: önce `UpdateRedirectsTarget(newPath, oldPath)` (zincir düzleştirme), sonra `UpsertRedirect(oldPath, newPath)`.

`SetPublished`: published true ve `published_at` boşsa now; false ise `published_at = NULL`.

`ListPublished`: sayfa < 1 → 1; `LIMIT PageSize OFFSET (page-1)*PageSize`; toplam → `TotalPages = ceil(total/PageSize)`; aralık dışı sayfa → boş liste (handler 404 kararı verir). Liste sorgularında etiketleri tek sorguda (`ListTagsForPosts`) getir; N+1 yok. `AdjacentPosts`: `PreviousPublishedPost` + `NextPublishedPost`.

`RedirectTarget`: `GetRedirect(path)`; `ErrNotFound` ise `("", ErrNotFound)`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/blog -v` (DB varsa entegrasyon dahil)
Expected: PASS / SKIP.

- [ ] **Step 5: Commit**

```bash
git add internal/blog
git commit -m "feat(blog): yazı servisi, yayın akışı ve 301 yönlendirme"
```

---

### Task 7: Şifre hash'leme

**Files:**
- Create: `internal/auth/password.go`, `internal/auth/password_test.go`

**Interfaces:**
- Produces: `func HashPassword(plain string) (string, error)`, `func VerifyPassword(plain, phc string) (bool, error)`.

- [ ] **Step 1: Write the failing tests**

`TestPasswordRoundTrip`: hash → verify true; yanlış şifre → false; hash `$argon2id$` ile başlar. `TestVerifyRejectsMalformedHash`: `"bozuk"` → error. `TestHashRejectsEmpty` → error.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/auth -run TestPassword -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Önce: `go get github.com/alexedwards/argon2id`. `argon2id.CreateHash(plain, argon2id.DefaultParams)` yerine global sabit parametreler: `&argon2id.Params{Memory: 64*1024, Iterations: 1, Parallelism: 4, SaltLength: 16, KeyLength: 32}`. Boş şifre reddedilir. `ComparePasswordAndHash`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/auth -run TestPassword -v && go test ./internal/auth -run TestVerify -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/auth
git commit -m "feat(auth): argon2id şifre hash'leme"
```

---

### Task 8: Oturum yönetimi ve admin koruması

**Files:**
- Create: `internal/auth/session.go`, `internal/auth/middleware.go`
- Test: `internal/auth/session_test.go`, `internal/auth/middleware_test.go`

**Interfaces:**
- Produces:
```go
type UserStore interface {
	GetUserByEmail(ctx context.Context, email string) (store.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (store.User, error)
	UpdateUserPassword(ctx context.Context, id uuid.UUID, hash string, epoch int32) error
	TouchUserLogin(ctx context.Context, id uuid.UUID) error
}

type Manager struct{ /* scs + UserStore + cfg */ }
func NewManager(sessions scs.Store, users UserStore, cfg config.Config) *Manager
func (m *Manager) Session() *scs.SessionManager
func (m *Manager) LoadAndSave(next http.Handler) http.Handler
func (m *Manager) Login(ctx context.Context, w http.ResponseWriter, r *http.Request, email, password string) error
func (m *Manager) Logout(w http.ResponseWriter, r *http.Request) error
func (m *Manager) User(ctx context.Context, r *http.Request) (store.User, bool)
func (m *Manager) RequireAdmin(next http.Handler) http.Handler
func (m *Manager) SetFlash(r *http.Request, msg string)
func (m *Manager) PopFlash(r *http.Request) string
func (m *Manager) ChangePassword(ctx context.Context, id uuid.UUID, current, next string) error
```
- `ErrInvalidCredentials`.

- [ ] **Step 1: Write the failing tests**

`memstore.New()` + fake `UserStore`:
- `TestLoginSetsSession`: doğru şifre → `User` true; yanlış → `ErrInvalidCredentials`.
- `TestRequireAdminRedirectsAnonymous`: GET `/admin` → 303 `/admin/giris?next=%2Fadmin`.
- `TestRequireAdminRejectsEpochMismatch`: session epoch 0, DB epoch 1 → 303 + oturum temizlenir.
- `TestLogoutClearsSession`.
- `TestChangePasswordBumpsEpoch`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/auth -run 'TestLogin|TestRequire|TestLogout|TestChange' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Önce: `go get github.com/alexedwards/scs/v2` (pgxstore dahil). scs `SessionManager` ayarları: `Lifetime: 7*24h`, `IdleTimeout: 12h`, `Cookie.Name` (`__Host-session` / `session`), `Cookie.Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`. Session anahtarları: `"user_id"` (string uuid), `"epoch"` (int), `"flash"` (string). `Login`: e-posta normalize (`strings.TrimSpace`+`strings.ToLower`), kullanıcıyı çek, `VerifyPassword`, `RenewToken`, değerleri yaz, `TouchUserLogin`. `RequireAdmin`: `User` → epoch karşılaştır; başarısızsa `Logout` + GET ise `next` ile 303, değilse `HX-Redirect: /admin/giris` + 401. `ChangePassword`: mevcut şifreyi doğrula, yeni hash, `epoch+1`, `UpdateUserPassword`; oturumu yenile.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/auth -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/auth
git commit -m "feat(auth): scs oturumları ve RequireAdmin koruması"
```

---

### Task 9: CSRF ve login rate limit

**Files:**
- Create: `internal/auth/csrf.go`, `internal/auth/ratelimit.go`
- Test: `internal/auth/csrf_test.go`, `internal/auth/ratelimit_test.go`

**Interfaces:**
- Produces:
```go
func NewCSRF(sm *scs.SessionManager, secret []byte) *CSRF
func (c *CSRF) Token(r *http.Request) string
func (c *CSRF) Middleware(next http.Handler) http.Handler

func NewLimiter(max int, window time.Duration) *Limiter
func (l *Limiter) Allow(key string) bool
```

- [ ] **Step 1: Write the failing tests**

- `TestCSRFTokenStableWithinSession`: iki çağrı aynı token.
- `TestCSRFMiddlewareRejectsMissingToken`: POST, token yok → 403.
- `TestCSRFMiddlewareRejectsWrongToken`: `_csrf=yanlis` → 403.
- `TestCSRFMiddlewareAllowsGET`: GET → 200.
- `TestLimiterBlocksSixthAttempt`: aynı anahtar 5 kez true, 6. false; farklı anahtar true.
- `TestLimiterResetsAfterWindow`: enjekte edilen `now` ile pencere sonrası true.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/auth -run 'TestCSRF|TestLimiter' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

CSRF: `crypto/rand` 16 bayt nonce (hex) üretilir; form değeri nonce'tur, session'da `HMAC-SHA256(SESSION_SECRET, nonce)` saklanır (session anahtarı `"csrf"`). `Middleware` yalnızca `GET/HEAD/OPTIONS` dışındaki metotlarda çalışır; gönderilen token `r.FormValue("_csrf")` veya `X-CSRF-Token` başlığından okunur; HMAC'i alınıp session'daki değerle `subtle.ConstantTimeCompare` ile karşılaştırılır. Eksik/yanlış → 403 düz metin `"geçersiz csrf token"`. Böylece `SESSION_SECRET` gerçek bir işlev görür.

Limiter: `map[string][]time.Time` + `sync.Mutex`; pencere dışı denemeleri temizler; `now func() time.Time` test enjeksiyonu.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/auth -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/auth
git commit -m "feat(auth): csrf koruması ve login rate limit"
```

---

### Task 10: Router, health, güvenilir proxy ve public kabuk

**Files:**
- Create: `internal/handlers/app.go`, `internal/handlers/routes.go`, `internal/handlers/render.go`, `internal/handlers/health.go`, `internal/handlers/app_test.go`
- Create: `internal/middleware/proxy.go`, `internal/middleware/proxy_test.go`
- Create: `internal/views/layout/head.templ`, `internal/views/layout/meta.go`, `internal/views/layout/public.templ`, `internal/views/ui/{section,tag,prose,pagination,empty,flash}.templ`, `internal/views/pages/{home,notfound}.templ`
- Modify: `internal/middleware/secureheaders.go`, `internal/middleware/logging.go`, `cmd/web/main.go`, `cmd/web/router_test.go` (sil), `static/css/input.css`, `package.json`
- Test: `internal/handlers/app_test.go`, `internal/middleware/*_test.go`

**Interfaces:**
- Produces:
```go
type App struct {
	Config   config.Config
	Logger   *slog.Logger
	Pinger   Pinger
	Public   PublicContent
	Auth     *auth.Manager
	CSRF     *auth.CSRF
	Renderer *markdown.Renderer
}
type Pinger interface{ Ping(ctx context.Context) error }
type PublicContent interface {
	Settings(ctx context.Context) (blog.Settings, error)
	Latest(ctx context.Context, limit int) ([]blog.PostSummary, error)
	RedirectTarget(ctx context.Context, path string) (string, error)
	// Sonraki task'larda genişler: ListPublished, ListPublishedByTag,
	// GetPublishedPostBySlug, ListPublishedProjects, GetPublishedProjectBySlug,
	// GetPageBySlug, RSSPosts, SitemapEntries, FeaturedProjects.
}
func (a *App) Router() (*chi.Mux, error)
func middleware.ClientIP(r *http.Request) string
func middleware.IsHTTPS(r *http.Request) bool
func middleware.TrustedProxy(prefixes []netip.Prefix) func(http.Handler) http.Handler
```

Not: `PublicContent` kullanıldıkça genişletilir; Go derleyicisi eksik metodu söyler. Task 10'da `*blog.Service` yalnızca `Settings` + `Latest` sunar; diğer metotlar Task 16/18/19/20'de eklenir.

- [ ] **Step 1: Write the failing tests**

- `TestHealthzOK`: fake pinger nil → 200, gövde `ok`.
- `TestHealthzUnavailable`: pinger error → 503.
- `TestRouterSecurityHeaders`: `/` → CSP dolu.
- `TestRouterNotFoundUsesPage`: bilinmeyen yol → 404 + "Sayfa bulunamadı".
- `TestNotFoundRedirectsWhenTargetExists`: `RedirectTarget` `/eski` → `/yeni` döner; istek 301 + `Location: /yeni`.
- `TestTrustedProxyIgnoresUntrusted`: `RemoteAddr` güvenilmeyen, `X-Forwarded-For: 1.2.3.4` → `ClientIP` gerçek remote.
- `TestTrustedProxyUsesForwardedFor`: trusted prefix → `ClientIP` 1.2.3.4.
- `TestSecureHeadersHSTSBehindTrustedProxy`: trusted `X-Forwarded-Proto: https` → `Strict-Transport-Security` var; güvenilmeyen → yok.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/handlers ./internal/middleware -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

`App.Router`: `TrustedProxy(cfg.TrustedProxies) → SecureHeaders → Logger → Recoverer` (TrustedProxy en dışta; SecureHeaders HSTS için context'i görebilmeli); `/static/*` mevcut `assets.New`; `/healthz`; `/admin` grubu `Auth.LoadAndSave` + `CSRF.Middleware`; public rotalar; `NotFound` (önce `RedirectTarget` → 301). Admin yanıtlarında `no-store`. Eski `/api/status` route'u, `apiStatusHandler` ve `statusFragment` kaldırılır; `cmd/web/router_test.go` silinir (testler `internal/handlers`'a taşındı).

`SecureHeaders` CSP'ye `img-src 'self' data:` ve `form-action 'self'` eklenir; HSTS `IsHTTPS(r)`'e bağlanır. `Logger` `ClientIP(r)` kullanır.

`middleware.TrustedProxy`: `r.RemoteAddr` host'u prefix'lerden birindeyse `X-Forwarded-For`'un ilk IP'sini ve `X-Forwarded-Proto`'yu context'e yazar. `ClientIP`/`IsHTTPS` context'i okur; TLS varsa https.

`cmd/web/main.go`: config → logger → `db.Open` → `db.Migrate` → `store.New(pool)` → `mgr := auth.NewManager(pgxstore.New(pool), q, cfg)` → `csrf := auth.NewCSRF(mgr.Session(), []byte(cfg.SessionSecret))` → `blog.New(q, markdown.New())` → `App` → router. Hata varsa `os.Exit(1)`.

`layout.Public` script sırası korunur: htmx → hx-alpine-compat → Alpine (hepsi `defer`).

Tasarım temeli: `@theme` tokenları (paper/ink/muted/rule/accent/accent-soft), `@font-face` (Newsreader + Inter, `static/fonts/`), tipografi sınıfları, `.prose-editorial` temel kuralları, `x-cloak` korunur. Fontlar: `npm install -D @fontsource-variable/newsreader @fontsource-variable/inter`, `files/*latin-ext-wght-normal.woff2` dosyalarını `static/fonts/`e kopyala.

`internal/views/layout/meta.go`: `type Meta struct { Title, Description, CanonicalURL, OGType, OGImage, SiteName, JSONLD string }`. `layout.Head(meta layout.Meta)`, `layout.Public(meta layout.Meta, settings blog.Settings)` + children; `ui.SectionLabel(text string)`, `ui.Tag(name, slug string)`, `ui.Prose(html string)` (`templ.Raw`), `ui.Pagination(page, totalPages int, basePath string)`, `ui.EmptyState(title, message string)`, `ui.Flash(message string)`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/handlers ./internal/middleware -v && go build ./...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/handlers internal/middleware internal/views cmd/web static package.json package-lock.json
git commit -m "feat(web): router, health, proxy desteği ve public kabuk"
```

---

### Task 11: Admin bootstrap ve giriş/çıkış

**Files:**
- Create: `internal/auth/bootstrap.go`, `internal/handlers/auth.go`, `internal/views/admin/login.templ`, `cmd/seed/main.go`, `cmd/adminpass/main.go`
- Test: `internal/auth/bootstrap_test.go`, `internal/handlers/auth_test.go`
- Modify: `Makefile`

**Interfaces:**
- Produces: `func BootstrapAdmin(ctx context.Context, q store.Querier, email, password string) error`; `cmd/seed` (`-admin-email`, `-admin-password`, `-sample`); `cmd/adminpass` (env `ADMIN_EMAIL`, `ADMIN_PASSWORD`).

- [ ] **Step 1: Write the failing tests**

- `TestBootstrapCreatesOnlyWhenEmpty`: boş DB → kullanıcı oluşur, `CountUsers == 1`; ikinci çağrı yeni kullanıcı eklemez.
- `TestBootstrapSkipsWithoutCredentials`: e-posta/şifre boşsa hata döner ve kullanıcı oluşmaz (üretimde uyarı).
- Handler: `TestLoginGETRendersForm`, `TestLoginPOSTWrongPasswordReRenders401`, `TestLoginPOSTSuccessRedirectsAdmin`, `TestLogoutRedirectsLogin`, `TestLoginRateLimitedAfterFive`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/auth -run TestBootstrap -v && go test ./internal/handlers -run TestLogin -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Bootstrap: `CountUsers == 0` ve kimlik bilgileri doluysa `HashPassword` + `CreateUser`; üretimde eksikse `slog.Warn` (hata değil). Login handler: CSRF (GET'te token üretilir), rate limit anahtarı `ClientIP+"|"+lower(email)`; hata mesajı kullanıcı numaralandırmasını engellemek için tek metin. Başarıda `next` varsa yalnızca yerel path ise oraya, yoksa `/admin`. Logout: POST + CSRF → `Logout` → 303 `/admin/giris`.

`cmd/web/main.go` migration sonrası `auth.BootstrapAdmin(ctx, q, cfg.AdminEmail, cfg.AdminPassword)` çağırır. `cmd/seed`: yalnızca admin oluşturur; `-sample` bayrağı iskelet olarak eklenir, örnek yazı/proje/sayfa ekleme Task 16/18/19'da tamamlanır (idempotent: slug varsa atla). `cmd/adminpass`: e-posta ile kullanıcıyı bul, şifreyi güncelle, epoch artır. `make seed`, `make admin-password` hedefleri. `blog.New(q, renderer)` imzasını kullan.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/auth ./internal/handlers -run 'TestBootstrap|TestLogin|TestLogout' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/auth internal/handlers internal/views/admin cmd Makefile
git commit -m "feat(admin): ilk admin bootstrap ve giriş/çıkış"
```

---

### Task 12: Admin kabuğu, dashboard ve hesap

**Files:**
- Create: `internal/views/layout/admin.templ`, `internal/views/admin/{dashboard,account}.templ`, `internal/handlers/admin.go`
- Test: `internal/handlers/admin_test.go`

**Interfaces:**
- Produces:
```go
type AdminDashboard interface {
	Counts(ctx context.Context) (blog.Counts, error)
	RecentPosts(ctx context.Context, limit int) ([]blog.PostSummary, error)
}
```
`blog.Counts{PostsPublished, PostsDraft, Projects, Media int}`.

- [ ] **Step 1: Write the failing tests**

- `TestAdminDashboardRequiresAuth`: oturumsuz GET `/admin` → 303 `/admin/giris`.
- `TestAdminDashboardRendersCounts`: fake `Counts{3,1,2,5}` → gövdede `3`, `1`, `2`, `5` ve son yazı başlığı.
- `TestAccountPasswordChange`: yanlış mevcut şifre → 422 + hata; doğru → 303 + epoch artar; eski oturum bir sonraki istekte düşer.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/handlers -run 'TestAdminDashboard|TestAccount' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

`blog.Service`'e `Counts` (`CountPublishedPosts`, `CountDraftPosts`, `CountProjects`, `CountMedia`) ve `RecentPosts` (`RecentAdminPosts`) ekle. `App`'e `Admin AdminDashboard` alanı ekle; `cmd/web`'de aynı `*blog.Service`'i ata. Sonraki task'lar `App`'e kendi servis arayüzlerini ekler. `layout.Admin(title, settings, active string, flash string)` + children (`<meta name="robots" content="noindex">` dahil): sol sidebar (Dashboard, Yazılar, Projeler, Etiketler, Medya, Sayfalar, Ayarlar), üst bar (site adı, "Siteyi gör", çıkış formu), mobil drawer (Alpine). Aynı renk tokenları, yoğun tablo/form stilleri. `/admin` dashboard: sayaç kartları + son 5 yazı + hızlı eylemler. `/admin/hesap`: mevcut/yeni/tekrar alanları; başarıda flash + 303.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/handlers -run 'TestAdminDashboard|TestAccount' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/views internal/handlers
git commit -m "feat(admin): panel kabuğu, dashboard ve hesap sayfası"
```

---

### Task 13: Admin yazı yönetimi + canlı önizleme

**Files:**
- Create: `internal/views/admin/{posts_list,post_editor}.templ`, `internal/handlers/admin_posts.go`
- Test: `internal/handlers/admin_posts_test.go`

**Interfaces:**
- Produces: `type PostAdmin interface` (Create/Update/Get/ListAdmin/SetPublished/Delete), `type TagLister interface{ ListTags(ctx) ([]blog.Tag, error) }`, `type MediaLister interface{ List(ctx) ([]media.Item, error) }`; handlers `GET /admin/yazilar`, `GET/POST /admin/yazilar/yeni`, `GET/POST /admin/yazilar/{id}/duzenle`, `PATCH /admin/yazilar/{id}/durum`, `DELETE /admin/yazilar/{id}`, `POST /admin/yazilar/onizleme`.

- [ ] **Step 1: Write the failing tests**

- `TestAdminPostsListRendersStatus`: iki yazı (draft/published) → durum rozetleri görünür.
- `TestAdminPostCreateValidation`: boş başlık → 422, alan değerleri korunur, hata metni görünür.
- `TestAdminPostCreatePublishes`: geçerli form + `status=published` → 303, servis `CreatePost` çağrılır.
- `TestAdminPostPublishToggle`: PATCH → gövdede güncel rozet.
- `TestAdminPostDeleteRequiresCSRF`: token yok → 403; servis çağrılmaz.
- `TestPreviewRendersMarkdownWithoutSaving`: `content_md=**x**` → `<strong>x</strong>`, servis yazma çağrısı yok.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/handlers -run TestAdminPost -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

`App`'e `Posts PostAdmin`, `Tags TagLister`, `Media MediaLister` alanlarını ekle (`cmd/web`'de aynı servisleri ata). Liste: arama (`q`) + durum filtresi (`durum`), `hx-get` ile `#post-table` fragment; satır içi durum formu `hx-patch`; silme `hx-delete` + `hx-confirm`. Editör: başlık, slug (Alpine ile başlıktan önizleme; sunucu `Slugify` ile doğrular), excerpt, `content_md` textarea + önizleme sekmesi (`hx-post` `/admin/yazilar/onizleme`, `hx-target="#preview"`, `hx-trigger="input changed delay:500ms"`), etiket checkbox'ları, kapak `<select>` + Alpine thumbnail, durum radio, "Taslak kaydet"/"Yayınla". Form `hx-post`/normal POST; hata halinde tüm alanlar geri basılır. Dirty durumda `beforeunload`.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/handlers -run TestAdminPost -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/handlers internal/views/admin
git commit -m "feat(admin): yazı listesi, editör ve canlı önizleme"
```

---

### Task 14: Medya servisi (doğrulama, varyant, silme kuralları)

**Files:**
- Create: `internal/media/service.go`, `internal/media/variants.go`, `internal/media/dao.go`
- Test: `internal/media/service_test.go`

**Interfaces:**
- Produces:
```go
type Item struct {
	ID uuid.UUID; StoredName, OriginalName, MIMEType string
	SizeBytes int64; Width, Height int; AltText string; CreatedAt time.Time
}
type DAO interface {
	CreateMedia(ctx context.Context, p store.CreateMediaParams) (store.Media, error)
	GetMedia(ctx context.Context, id uuid.UUID) (store.Media, error)
	ListMedia(ctx context.Context) ([]store.Media, error)
	UpdateMediaAlt(ctx context.Context, id uuid.UUID, alt string) error
	DeleteMedia(ctx context.Context, id uuid.UUID) error
	CountMediaCoverReferences(ctx context.Context, id uuid.UUID) (int64, error)
	CountMediaInlineReferences(ctx context.Context, storedName string) (int64, error)
}
type Service struct{ /* dao + root + baseURL */ }
func New(root string, dao DAO) *Service
func (s *Service) Save(ctx context.Context, r io.Reader, originalName, alt string, uploadedBy uuid.UUID) (Item, error)
func (s *Service) List(ctx context.Context) ([]Item, error)
func (s *Service) Get(ctx context.Context, id uuid.UUID) (Item, error)
func (s *Service) UpdateAlt(ctx context.Context, id uuid.UUID, alt string) error
func (s *Service) Delete(ctx context.Context, id uuid.UUID, force bool) error
func (s *Service) URL(item Item) string
func (s *Service) Srcset(item Item) string
func (s *Service) Handler() http.Handler
var ErrTooLarge, ErrUnsupportedType, ErrInUse, ErrHasInlineRefs
```

- [ ] **Step 1: Write the failing tests**

`t.TempDir()` + fake DAO:
- `TestSaveRejectsOversize`: 5 MiB + 1 → `ErrTooLarge`.
- `TestSaveRejectsSVG`: `image/svg+xml` içerik → `ErrUnsupportedType`.
- `TestSaveRejectsMismatchedMagic`: `.jpg` adı + PNG olmayan baytlar → hata.
- `TestSaveGeneratesVariants`: 2000px genişlikte PNG → `_480` ve `_1600` dosyaları var; `Width == 2000`; `Srcset` iki URL içerir.
- `TestDeleteBlockedWhenCover`: DAO `CountMediaCoverReferences > 0` → `ErrInUse`.
- `TestDeleteWarnsInline`: `force=false` ve içerikte `/uploads/{stored}` geçiyor → `ErrHasInlineRefs`; `force=true` → silinir.
- `TestServeSetsCacheAndNosniff`: `/uploads/{ad}` → 200 + `Cache-Control: public, max-age=31536000, immutable` + `X-Content-Type-Options: nosniff`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/media -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Önce: `go get github.com/disintegration/imaging golang.org/x/image`. `Save`: `io.LimitReader(r, 5MiB+1)`, boyut kontrolü, `http.DetectContentType`, uzantı-mime uyumu, `image.DecodeConfig` (jpeg/png/webp/gif), `{uuid}{ext}` adı, orijinali yaz, `imaging.Open` + `imaging.Fit` ile 480/1600 varyant (orijinalden küçükse büyütme), JPEG q82 (PNG/GIF'te format korunur). WebP için varyant üretilmez; `URL`/`Srcset` orijinale döner (imaging WebP encode etmez). `CreateMedia`. `Delete`: `force=false` → kapak referansı varsa `ErrInUse`; `content_md`/`summary`/`pages.content_md` içinde `/uploads/{stored}` geçiyorsa `ErrHasInlineRefs`; sonra dosyaları + kaydı sil. `Handler`: yalnızca `^[a-f0-9-]+(_480|_1600)?\.(jpg|jpeg|png|webp|gif)$` kabul et; `http.ServeFile` yerine `http.ServeContent` (nosniff + cache). Path traversal reddedilir.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/media -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/media
git commit -m "feat(media): doğrulanmış yükleme, varyantlar ve silme kuralları"
```

---

### Task 15: Medya admin arayüzü + uploads rotası

**Files:**
- Create: `internal/views/admin/media.templ`, `internal/handlers/admin_media.go`
- Test: `internal/handlers/admin_media_test.go`
- Modify: `internal/handlers/routes.go`, `cmd/web/main.go`

**Interfaces:**
- Produces: `GET /admin/medya`, `POST /admin/medya`, `POST /admin/medya/{id}/alt`, `POST /admin/medya/{id}/sil`, `GET /uploads/*`; `type MediaService interface` (Save/List/Get/Delete/URL/Srcset + `UpdateAlt(ctx, id, alt)`).

- [ ] **Step 1: Write the failing tests**

- `TestMediaUploadRejectsSVG` → 422 + hata metni.
- `TestMediaUploadReturnsCardFragment` (htmx) → 200, `#media-grid` parçası yeni öğe içerir.
- `TestMediaDeleteBlockedWhenCover` → 409 + açıklama.
- `TestUploadsRouteServesFile` → 200 + cache başlığı.
- `TestMediaPageRequiresAuth` → 303.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/handlers -run 'TestMedia|TestUploads' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Sayfa: upload formu (`hx-post`, `hx-encoding="multipart/form-data"`, `hx-target="#media-grid"`, `hx-swap="afterbegin"`), alt metin alanı, grid kartları (thumbnail `_480`, boyut, mime, alt düzenleme, "URL kopyala" Alpine, sil). `UPLOAD_DIR` yoksa oluştur; yazılamıyorsa boot'ta hata. `cmd/web`'de `media.New(cfg.UploadDir, store.New(pool))` ve `/uploads/*` route'u. `App.Media` alanını `MediaLister`'dan `MediaService`'e genişlet (`cmd/web`'de aynı `*media.Service`).

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/handlers -run 'TestMedia|TestUploads' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/handlers internal/views/admin cmd/web
git commit -m "feat(admin): medya kütüphanesi ve yükleme"
```

---

### Task 16: Public sayfalar — ana sayfa, yazılar, etiket, 404

**Files:**
- Create: `internal/views/pages/{posts_index,post_detail,tag_detail}.templ`, `internal/views/ui/{post_card,project_card}.templ`, `internal/handlers/public.go`
- Test: `internal/handlers/public_test.go`
- Modify: `internal/handlers/routes.go`, `internal/views/pages/home.templ`, `notfound.templ`

**Interfaces:**
- Produces: `GET /`, `GET /yazilar`, `GET /yazilar/{slug}`, `GET /etiket/{slug}`. Handlers `PublicContent`'in ilgili metotlarını kullanır.

- [ ] **Step 1: Write the failing tests**

- `TestHomeRendersLatestPosts`: 2 yazı → başlıklar ve "Yazılar" etiketi. (Proje bölümü Task 18'de eklenir.)
- `TestHomeEmptyState`: içerik yok → 200 + "Henüz yazı yok" (panic yok).
- `TestPostsIndexPaginates`: 11 yazı → 10 kart + "Sonraki" bağlantısı `?sayfa=2`; 2. sayfa 1 kart.
- `TestPostDetailRendersMarkdownAndTags`: `**x**` → `<strong>`, etiket adı, okuma süresi.
- `TestDraftPostDetailReturns404`: draft slug → 404.
- `TestTagPageFiltersPosts`: yalnızca etiketli yazı görünür.
- `TestPostDetailSetsSEO`: `<title>`, `meta name="description"`, `link rel="canonical"`, `og:title`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/handlers -run 'TestHome|TestPosts|TestPost|TestTag' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Ana sayfa: hero (isim + tek cümle), "ŞU AN" paragrafı, son 5 yazı, öne çıkan 3 proje, footer. Yazı listesi: tarih + başlık + tek satır özet + etiketler; sayfalama. Detay: başlık, tarih, okuma süresi, etiketler, `Prose`, önceki/sonraki, kapak (`srcset`). Etiket sayfası. 404: `RedirectTarget` varsa 301, yoksa markalı sayfa. Sayfa > `TotalPages` → 404.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/handlers -run 'TestHome|TestPosts|TestPost|TestTag' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/handlers internal/views
git commit -m "feat(public): ana sayfa, yazı listesi/detayı ve etiket sayfası"
```

---

### Task 17: Etiket yönetimi

**Files:**
- Create: `internal/views/admin/tags.templ`, `internal/handlers/admin_tags.go`
- Test: `internal/handlers/admin_tags_test.go`

**Interfaces:**
- Produces: `GET/POST /admin/etiketler`, `POST /admin/etiketler/{id}/duzenle`, `POST /admin/etiketler/{id}/sil`; `type TagAdmin interface`.

- [ ] **Step 1: Write the failing tests**

- `TestTagsListRenders`: 2 etiket + kullanım sayısı.
- `TestTagCreateSlugifiesName`: "Go Dili" → slug `go-dili`.
- `TestTagCreateRejectsDuplicateSlug` → 422.
- `TestTagDeleteCascadesPostTags`: silinen etiket yazılardan kalkar (fake servis doğrular).

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/handlers -run TestTag -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Tek sayfa: ekleme formu (ad → slug önizleme), liste (ad, slug, yazı sayısı, düzenle/sil). Silme onaylı. Etiket slug'ı oluşturulduktan sonra değişmez; ad güncellenebilir. `blog.Service`'e `ListTagsWithCounts`/`CreateTag`/`UpdateTag`/`DeleteTag` ekle; `App.Tags` alanını `TagLister`'dan `TagAdmin`'e genişlet.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/handlers -run TestTag -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/handlers internal/views/admin
git commit -m "feat(admin): etiket yönetimi"
```

---

### Task 18: Projeler — servis, public ve admin

**Files:**
- Create: `internal/blog/projects.go`, `internal/views/pages/{projects_index,project_detail}.templ`, `internal/views/admin/{projects_list,project_editor}.templ`, `internal/handlers/admin_projects.go`
- Test: `internal/blog/projects_test.go`, `internal/handlers/projects_test.go`
- Modify: `internal/handlers/routes.go`

**Interfaces:**
- Produces: `ProjectInput`, `Project`, `ProjectSummary`; servis `CreateProject`, `UpdateProject`, `GetProject`, `GetProjectBySlug`, `ListPublishedProjects`, `DeleteProject`; public `GET /projeler`, `/projeler/{slug}`; admin CRUD `/admin/projeler...`.

- [ ] **Step 1: Write the failing tests**

- `TestProjectSlugChangeCreatesRedirect` (integration): `/projeler/eski` → `/projeler/yeni`.
- `TestProjectsIndexOnlyPublished`: 1 published + 1 taslak → yalnızca published.
- `TestProjectDetailRendersStackAndRole`.
- `TestAdminProjectCreateValidation`: boş başlık → 422.
- `TestAdminProjectDeleteRequiresCSRF` → 403.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/blog ./internal/handlers -run TestProject -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Servis: yazı servisiyle aynı desen; `stack` alanı virgülle ayrılmış input'tan `[]string`; yayınlanmış slug değişiminde `/projeler/` tabanlı redirect. `App`'e `Projects ProjectAdmin` alanı ekle. Public: kart grid'i (kapak, başlık, tek satır özet, yıl/rol/sektör, stack etiketleri). Detay: `Prose`, meta tablo. Ana sayfaya öne çıkan 3 proje bölümünü ekle ve `TestHomeRendersFeaturedProjects` yaz. Admin: liste + editör (başlık, slug, özet, Markdown + önizleme, sektör, rol, yıl, stack, kapak, sıra, yayında).

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/blog ./internal/handlers -run TestProject -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/blog internal/handlers internal/views
git commit -m "feat(projects): proje servisi, public sayfalar ve admin CRUD"
```

---

### Task 19: Sayfalar (hakkımda) ve rezerve slug'lar

**Files:**
- Create: `internal/blog/pages.go`, `internal/views/pages/page_detail.templ`, `internal/views/admin/{pages_list,page_editor}.templ`, `internal/handlers/admin_pages.go`
- Test: `internal/blog/pages_test.go`, `internal/handlers/pages_test.go`
- Modify: `internal/handlers/routes.go`, `cmd/seed/main.go`

**Interfaces:**
- Produces: `Page`, `PageInput`; `GetPageBySlug`, `ListPages`, `CreatePage`, `UpdatePage`, `DeletePage`, `IsReservedSlug(slug string) bool`; public `GET /{slug}`, admin `/admin/sayfalar...`.

- [ ] **Step 1: Write the failing tests**

- `TestIsReservedSlug`: `admin, yazilar, projeler, etiket, hakkimda, static, uploads, rss.xml, sitemap.xml, robots.txt, healthz, api` → true; `hakkinda` → false.
- `TestPageCreateRejectsReservedSlug` → 422.
- `TestAboutPageRendersMarkdown`.
- `TestUnknownPageReturns404`.
- `TestPageSlugChangeCreatesRedirect`: `/eski` → `/yeni`.
- `TestPageSlugTaken` → 422.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/blog ./internal/handlers -run 'TestPage|TestAbout|TestUnknown' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Rezerve kontrolü servis + handler'da. `App`'e `Pages PageAdmin` alanı ekle. `/{slug}` route'u en sona kaydedilir (chi statik rotaları önceler). `/hakkimda` nav'da; diğer sayfalar sitemap'te. Admin: liste + editör (başlık, slug, Markdown + önizleme); `hakkimda` silinemez (409). `cmd/seed` `hakkimda` sayfasını ekler.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/blog ./internal/handlers -run 'TestPage|TestAbout|TestUnknown' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/blog internal/handlers internal/views cmd/seed
git commit -m "feat(pages): düzenlenebilir sayfalar ve rezerve slug koruması"
```

---

### Task 20: Ayarlar, yönlendirme yönetimi ve SEO çıktıları

**Files:**
- Create: `internal/blog/settings.go`, `internal/blog/redirects.go`, `internal/views/admin/settings.templ`, `internal/handlers/admin_settings.go`, `internal/handlers/seo.go`
- Test: `internal/blog/settings_test.go`, `internal/handlers/{admin_settings,seo}_test.go`
- Modify: `internal/handlers/routes.go`

**Interfaces:**
- Produces: `Settings(ctx)` (Task 6'da var), `SaveSettings(ctx, Settings)`, `ListRedirects(ctx)`, `DeleteRedirect(ctx, id)`, `RSSPosts(ctx, limit)`, `SitemapEntries(ctx)`; `GET/POST /admin/ayarlar`, `POST /admin/ayarlar/yonlendirmeler/{id}/sil`, `GET /rss.xml`, `/sitemap.xml`, `/robots.txt`.

- [ ] **Step 1: Write the failing tests**

- `TestSettingsSaveUpserts`: iki alan kaydet → `Settings` döner; boş değer silmez.
- `TestSettingsPageRequiresAuth` → 303.
- `TestRedirectListAndDelete`.
- `TestRSSIncludesPublishedOnly`: 1 published + 1 draft → yalnızca published; `Content-Type: application/rss+xml`.
- `TestSitemapIncludesPostsProjectsPages`: draft yazı ve unpublished proje yok; `lastmod` ISO.
- `TestRobotsPointsToSitemap`: `Sitemap: {SITE_URL}/sitemap.xml` ve `Disallow: /admin`.
- `TestJSONLDBlogPosting`: yazı detayında `"@type":"BlogPosting"` ve `datePublished`.

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/blog ./internal/handlers -run 'TestSettings|TestRedirect|TestRSS|TestSitemap|TestRobots|TestJSONLD' -v`
Expected: FAIL.

- [ ] **Step 3: Implement**

Settings: `ListSettings` → map; `UpsertSetting` her anahtar için. `App`'e `Settings SettingsAdmin` alanı ekle. Admin formu (site başlığı, açıklama, yazar, e-posta, GitHub, LinkedIn) + yönlendirme tablosu (from → to, sil). SEO: `encoding/xml` ile RSS 2.0 (son 20, absolute URL `SITE_URL`), sitemap (yazı/proje/sayfa, `FormatDateISO`), robots handler, `Head` içinde OG/Twitter + JSON-LD (`Person` site, `BlogPosting` yazı, `CreativeWork` proje) `templ.Raw` ile.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/blog ./internal/handlers -run 'TestSettings|TestRedirect|TestRSS|TestSitemap|TestRobots|TestJSONLD' -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/blog internal/handlers internal/views/admin
git commit -m "feat(seo): ayarlar, yönlendirmeler, RSS, sitemap ve JSON-LD"
```

---

### Task 21: Docker, env, README ve dev akışı

**Files:**
- Create: `docker-compose.yml`, `.env.example`, `README.md`
- Modify: `Dockerfile`, `Makefile`, `.gitignore`
- Test: compose smoke (manuel)

**Interfaces:**
- Produces: `docker compose up -d --build` ile app + db; `make dev`, `make seed`, `make admin-password`, `make test`.

- [ ] **Step 1: Write the failing check**

Run: `docker compose config` (dosya yok → FAIL) ve `test -f .env.example`.

- [ ] **Step 2: Add compose + env**

`postgres:17-alpine`, `POSTGRES_DB=blog`, `POSTGRES_USER=blog`, `POSTGRES_PASSWORD=blog`, volume `pgdata`, healthcheck `pg_isready`; `db/init/01-test-db.sql` mount; app build, `depends_on: condition: service_healthy`, `DATABASE_URL`, `SESSION_SECRET`, `SITE_URL`, `UPLOAD_DIR=/data/uploads`, volume `uploads`, port `8080:8080`. `.env.example` tüm değişkenler + açıklama.

- [ ] **Step 3: Dockerfile + Makefile**

Runtime imajında `/data/uploads` oluştur ve `USER 1000:1000` için sahiplendir; `UPLOAD_DIR` env. Docker `npm ci` kullan (I10); `templ` aracını `go.mod` sürümüyle eşleşecek şekilde sabitle (I9, ör. `@v0.3.1118`). Makefile: `db-up`, `seed`, `admin-password`, `test`, `generate`, `dev` (önce `generate`). `.gitignore`: `.env`, `uploads/`.

- [ ] **Step 4: Verify**

Run: `cp .env.example .env`, değerleri doldur, sonra `docker compose config && docker compose up -d --build && curl -fsS http://localhost:8080/healthz && curl -fsS http://localhost:8080/ | head`
Expected: `ok`, HTML 200. `docker compose down`.

- [ ] **Step 5: Commit**

```bash
git add docker-compose.yml .env.example README.md Dockerfile Makefile .gitignore
git commit -m "feat(deploy): docker compose, env örneği ve dev akışı"
```

---

### Task 22: Tasarım, erişilebilirlik ve performans cilası

**Files:**
- Modify: `static/css/input.css`, `static/fonts/*`, `internal/views/**`
- Test: manuel Lighthouse + erişilebilirlik kontrol listesi

- [ ] **Step 1: Uygula**

- `prefers-reduced-motion` bloğu; görünür `:focus-visible`.
- Skip link; `lang="tr"`; tek `h1`; sıralı başlıklar; `aria-current` nav.
- Mobil menü klavye ile çalışır; `aria-expanded`/`aria-controls`.
- Kapaklarda `width/height` + `loading="lazy"` + `srcset`; LCP metin.
- Font `preload` yalnızca gövde + display; `font-display: swap`.
- Kontrast kontrolü (ink/paper, muted/paper, accent/paper).
- 404, boş durumlar, form hata stilleri; admin odak halkaları.
- `x-cloak` flash kontrolü; Alpine/htmx yük sırası korunur.

- [ ] **Step 2: Verify**

Run: `make build && docker compose up -d --build`
Expected: host'tan `curl -fsS http://localhost:8080/healthz` → `ok`. Lighthouse (Chrome DevTools) ana sayfa + yazı: Perf ≥95, A11y 100, SEO 100 (admin hariç).

- [ ] **Step 3: Commit**

```bash
git add static internal/views
git commit -m "style(ui): erişilebilirlik ve performans cilası"
```

---

### Task 23: Dokümantasyon, wiki ve son doğrulama

**Files:**
- Modify: `docs/wiki/*.md`, `docs/superpowers/specs/2026-12-02-personal-site-design.md` (üstüne "superseded" notu), `README.md`
- Test: tüm suite

- [ ] **Step 1: Wiki'yi güncelle**

Yeni node'lar: `BlogDataModel`, `Store`, `Auth`, `Admin`, `MediaPipeline`, `SEOOutputs`. `Index.md` grafiğine ekle; `Improvements.md`'de kapat: I10 (`npm ci`) ve I13 (`TRUSTED_PROXIES`). I11 healthcheck ve I15 Alpine CSP build'i açık bırak (bu plan kapsamı dışı). `2026-12-02` spec'inin başına: `> Bu doküman 2026-12-03 tarihli blog tasarımıyla geçersiz kılınmıştır.`

- [ ] **Step 2: README**

Kurulum (compose, env, admin bootstrap, seed), geliştirme (`make dev`), test (`make test`, `TEST_DATABASE_URL`), yedekleme (`pg_dump`, uploads volume), deploy (Caddy/Traefik + `TRUSTED_PROXIES`).

- [ ] **Step 3: Son doğrulama**

Run: `make generate && go vet ./... && golangci-lint run ./... && go test ./...`
Expected: hepsi yeşil. Ayrıca `docker compose up -d --build` → admin giriş → yazı oluştur → yayınla → public'te gör → RSS/sitemap'te gör → slug değiştir → eski URL 301.

- [ ] **Step 4: Commit**

```bash
git add docs README.md
git commit -m "docs: wiki, README ve geçersiz kılınan eski tasarım notu"
```

---

## Self-Review Notları

- **Spec kapsamı:** Veri modeli (Task 2), auth/CSRF/rate limit (Task 7–9), Markdown (Task 5), medya (Task 14–15), public sayfalar (Task 16), projeler/sayfalar (Task 18–19), ayarlar/SEO (Task 20), Docker/env (Task 21), tasarım/erişilebilirlik (Task 10, 12, 22), wiki (Task 23).
- **Tip tutarlılığı:** `blog.Service` tüm servis metotlarını taşır; handler'lar consumer-defined interface'lerle bağımlıdır. `store.Querier` sqlc tarafından üretilir.
- **Kapsam dışı bırakılanlar:** otomatik kayıt/revizyon, çok kullanıcı, yorum, bülten, i18n, karanlık tema, S3, public arama.
- **Risk:** Migration + sqlc şeması goose yorumlarını yok saymalı; `sqlc generate` başarısız olursa migration SQL'i sqlc uyumlu hale getir (gerekirse `-- +goose StatementBegin/End`).
