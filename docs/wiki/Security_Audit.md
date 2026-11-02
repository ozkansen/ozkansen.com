---
layer: repository
dependencies: [WebServer, SecureHeaders, LoggingMiddleware, Recoverer, HTTPUtil, AssetServer, StaticAssets, TemplViews, DockerDeployment]
last_updated: 2026-11-02
---

# Security_Audit

**Özet:** Bu node, codebase'in OWASP Top 10, Go backend en iyi pratikleri ve performans/stabilite açısından denetim kaydıdır. 2026-11-02 taramasında önceki sürümün açık bulgularından S3, S4 ve P1'in kodla kapandığı; Q1/Q2'nin de giderildiği doğrulandı. Açık kalan riskler yalnızca `[LOW]` seviyesindedir: loglarda IP saklama, ters proxy arkasında HSTS boşluğu, Docker build tekrarlanabilirliği ve cache anahtarı sezgisi. `[CRITICAL]`/`[HIGH]` açık bulgu yoktur ve `go test ./...` tüm paketlerde geçmektedir.

**Kütüphaneler/Standartlar:** OWASP Top 10 (2021), Go backend best practices, `golangci-lint` güvenlik linter'ları (`gosec`, `noctx`, `bodyclose`), `go test ./...`, manuel kod incelemesi.

**Bağlantılar:** [[Improvements]] · [[WebServer]] · [[SecureHeaders]] · [[LoggingMiddleware]] · [[Recoverer]] · [[HTTPUtil]] · [[AssetServer]] · [[StaticAssets]] · [[TemplViews]] · [[DockerDeployment]] · [[Linting]] · [[Index]]

**Dosyalar (denetlenen yüzey):**
- `cmd/web/main.go`, `cmd/web/logging.go`
- `internal/middleware/{logging,recoverer,secureheaders}.go`
- `internal/httputil/response.go`
- `internal/assets/assets.go`
- `internal/views/layout/base.templ`, `internal/views/pages/{home,notfound}.templ`
- `static/css/*`, `static/js/*`
- `Makefile`, `.air.toml`, `.golangci.yml`, `Dockerfile`, `go.mod`, `.gitignore`

## Geniş açıklama

### Tehdit yüzeyi

Uygulama küçük ve saldırı yüzeyi dardır: kullanıcı girdisi işleyen form/query parametresi yoktur, veritabanı ve kimlik doğrulama yoktur. Giriş noktaları:

```mermaid
flowchart LR
    C["İstemci (tarayıcı)"] -->|"method, path, UA"| SH[SecureHeaders]
    SH --> L[LoggingMiddleware]
    L --> R[Recoverer]
    R --> MUX["chi Router"]

    MUX -->|"GET /"| H1["pages.Home<br/>sabit 'Özkan'"]
    MUX -->|"GET /api/status"| H2["apiStatusHandler<br/>sabit fragment"]
    MUX -->|"POST /api/status"| H3["405 + Allow: GET"]
    MUX -->|"/static/*"| H4["AssetServer<br/>dizin listeleme kapalı"]
    MUX -->|"bilinmeyen"| H5["pages.NotFound (404)"]
```

### Güvenlik bulguları

| ID | Seviye | Durum | Bulgu | Modül | OWASP |
|---|---|---|---|---|---|
| S1 | [MEDIUM] | ✅ 2026-08-22 | Eksik güvenlik başlıkları; CSP + nosniff + DENY + Referrer-Policy eklendi | [[SecureHeaders]] | A05 |
| S2 | [MEDIUM] | ✅ 2026-08-22 | `/api/status` metot kontrolü yoktu; chi `r.Get` otomatik 405 üretir | [[WebServer]] | A01 |
| S3 | [LOW] | ✅ 2026-11-02 | Statik dizin listelemesi açıktı; `internal/assets` özel handler'ı dizinleri 404'e çevirir ve hata yanıtlarını cache'lemez | [[AssetServer]] | A05 |
| S4 | [LOW] | ✅ 2026-11-02 | Log injection: istemci alanları ham loglanıyordu; `stripControlChars` eklendi | [[LoggingMiddleware]] | A09 |
| S5 | [LOW] | ⚠️ Açık | Loglarda tam `remote_ip` (PII) saklanıyor; retention/anonimleştirme politikası yok. Port ayrıştırma iyileştirmesi yapıldı | [[LoggingMiddleware]] | A09 |
| S6 | [LOW] | ⚠️ Açık | CSP `'unsafe-eval'` Alpine.js için zorunlu; eval tabanlı sömürü yüzeyi dar da olsa açık | [[SecureHeaders]] | A05/A03 |
| S7 | [LOW] | ⚠️ Açık | TLS ters proxy'de sonlanırsa `r.TLS == nil` olduğundan HSTS gönderilmez | [[SecureHeaders]] | A05 |
| S8 | [LOW] | ⚠️ Açık | Docker build `templ@latest` ve `npm install` kullanıyor; build tedarik zinciri tam pinli değil | [[DockerDeployment]] | A06/A08 |

**S4 kapanış notu:** `stripControlChars` istemciden gelen `method`, `path`, `user_agent` alanlarındaki `0x20` altı ve `0x7f` karakterleri siler. `slog` handler'ları zaten kaçışladığı için bu savunma derinliğidir; `TestUntrustedFieldsAreSanitized` görünür Unicode'un korunduğunu doğrular.

**S5 değerlendirmesi:** `remoteIP` portu atarak log gürültüsünü ve gereksiz veriyi azaltır, ancak IP'nin kendisi hâlâ kişisel veridir. Kamuya açık dağıtımda retention süresi belgelenmeli veya son octet maskelenmelidir ([[Improvements]] I14).

### Performans & stabilite bulguları

| ID | Seviye | Durum | Bulgu | Modül |
|---|---|---|---|---|
| P1 | [HIGH] | ✅ 2026-11-02 | Graceful shutdown yoktu; `signal.NotifyContext` + `Shutdown(10s)` + drain kanalı eklendi | [[WebServer]] |
| P2 | [LOW] | ⚠️ Kısmi | Statik kök varsayılanı hâlâ CWD'ye göre `./static`; `STATIC_DIR` ile açıkça verilebiliyor, `go:embed` kullanılmıyor | [[AssetServer]] |
| P3 | [LOW] | ⚠️ Açık | `js/` öneki cache anahtarı: sürümsüz bir JS dosyası 1 yıl `immutable` cache'lenir | [[AssetServer]] |
| P4 | [LOW] | ⚠️ Açık | Docker runtime imajında `HEALTHCHECK` yok | [[DockerDeployment]] |

**P1 kapanış notu:** `shutdownTimeout` 10 saniyedir ve Docker/K8s'in varsayılan `SIGTERM → SIGKILL` süresinden küçüktür. `shutdownDone` kanalı, drain bitmeden "düzgün kapatıldı" logunun kaybolmasını engeller. `TestRouterRecoversPanicAndLogsRequest` zincir sırasını korur.

**P3 değerlendirmesi:** `cacheControl`, yalnızca `js/` önekine bakar. Sürüm taşımayan bir dosya bu dizine eklenirse içerik değişse bile tarayıcı bir yıl eski sürümü kullanır. Sürüm numarası zorunluluğu [[StaticAssets]]'te belgelenmiştir; otomatik doğrulama yoktur.

### Kod kalitesi bulguları

| ID | Seviye | Durum | Bulgu | Kapsam |
|---|---|---|---|---|
| Q1 | [LOW] | ✅ 2026-11-02 | `apiStatusHandler` gereksiz fabrika dolaylaması; düz fonksiyon + sabit fragment | [[WebServer]] |
| Q2 | [LOW] | ✅ 2026-08-22 | `.DS_Store` ignore + minified CSS commit kararı | repo geneli |
| Q3 | [LOW] | ⚠️ Açık | `.dockerignore` yok; `node_modules`, `dist`, `.git` build context'e giriyor | [[DockerDeployment]] |
| Q4 | [LOW] | ⚠️ Açık | Panik yanıt commit edildikten sonra olursa 500 uygulanamaz; yalnızca log garantisi var (protokol sınırı) | [[Recoverer]] |

Karmaşıklık analizi: Fonksiyonların siklomatik karmaşıklığı düşüktür; en yüksekleri `Logger` ve `newHandler` (~5). Katman sınırları korunmuştur: `delivery` (cmd + middleware + views + assets + httputil) `repository` araçlarına bağımlı değildir; bağımlılık yönü [[Index]] grafiğiyle uyumludur. DRY ihlali tespit edilmedi.

### Temiz bulunanlar (Clean Bill)

- **Secret/token:** Repoda secret, credential veya harici servis anahtarı yok.
- **Enjeksiyon:** SQL/NoSQL/komut çalıştırma yok; HTML fragment sabit string, templ otomatik escape yapar.
- **XSS:** `pages.Home("Özkan")` derleme zamanında sabit; kullanıcı girdisi render edilmiyor. `templ.Raw` kullanımı yok.
- **Path traversal:** `os.DirFS` kök dışına çıkan yolları reddeder; `fsPath` ayrıca `path.Clean` uygular.
- **Dizin listeleme:** [[AssetServer]] dizinleri 404'e çevirir; testler içerik sızmadığını doğrular.
- **Concurrency:** Paylaşımlı state/kilit yok; tek goroutine shutdown sinyalini bekler ve kanal ile senkronize edilir. Yarış (race) yüzeyi minimaldir.
- **N+1 / veritabanı:** Veritabanı erişimi yok.
- **Timeout'lar:** `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` eksiksiz (gosec G114 uyumlu).
- **Bağımlılık sağlığı:** 3 direkt Go bağımlılığı (`templ`, `chi`, `tint`) `go.sum` ile pinli; JS kütüphaneleri sürümlü yerel kopya.
- **Statik analiz:** `gosec`, `noctx`, `bodyclose` [[Linting]]'de aktif; `go test ./...` 2026-11-02'de tüm paketlerde geçti.
- **Hata gözlemlenebilirliği:** Panikler yapılandırılmış log + stack ile kaydedilir; yanıt yazma hataları [[HTTPUtil]]'de loglanır.

### Bulguların modüllere dağılımı

```mermaid
flowchart TD
    AUDIT["Security_Audit<br/>2026-11-02"] -->|"LOW açık"| L1["LoggingMiddleware: PII IP (S5)"]
    AUDIT -->|"LOW açık"| L2["SecureHeaders: unsafe-eval (S6)"]
    AUDIT -->|"LOW açık"| L3["SecureHeaders: HSTS proxy (S7)"]
    AUDIT -->|"LOW açık"| L4["AssetServer: cache sezgisi (P3)"]
    AUDIT -->|"LOW açık"| L5["DockerDeployment: pin/healthcheck/context (S8, P4, Q3)"]
    AUDIT -->|"LOW açık"| L6["Recoverer: commit sonrası panik (Q4)"]

    L1 --> IMP["Improvements I14"]
    L2 --> IMP2["Improvements I15"]
    L3 --> IMP3["Improvements I13"]
    L4 --> IMP4["Improvements I8"]
    L5 --> IMP5["Improvements I9-I12"]
    L6 --> IMP6["Improvements I16"]
```

Riskli modül sayfalarının `security_risk`/`tech_debt` front-matter alanları bu tabloyla senkron tutulur. Bir sonraki INGEST/AUDIT'te kapanan maddeler hem buradan hem modül sayfalarından düşülür.
