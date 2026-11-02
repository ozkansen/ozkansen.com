---
layer: delivery
dependencies: [SecureHeaders, LoggingMiddleware, Recoverer, AppLogger, TemplViews, StaticAssets, AssetServer, HTTPUtil]
security_risk: []
tech_debt: [cwd-relative-static-default]
last_updated: 2026-11-02
---

# WebServer

**Özet:** `cmd/web` paketi uygulamanın giriş noktasıdır. `main.go`, ortama duyarlı logger'ı kurar, **chi v5** router'ını middleware zinciri ve route'larla inşa eder, timeout'ları tanımlı bir `http.Server` başlatır ve `SIGINT`/`SIGTERM` için graceful shutdown uygular. `logging.go` ise JSON/metin log seçimini ve okunur süre biçimini yönetir (ayrıntı: [[AppLogger]]).

**Kütüphaneler:** Go standard library (`net/http`, `log/slog`, `context`, `errors`, `os`, `os/signal`, `syscall`, `time`), `github.com/go-chi/chi/v5` (router), `github.com/a-h/templ` (component handler), `github.com/lmittmann/tint` (geliştirme log handler'ı), `ozkansen.com/internal/*`.

**Bağlantılar:** [[SecureHeaders]] · [[LoggingMiddleware]] · [[Recoverer]] · [[AppLogger]] · [[TemplViews]] · [[StaticAssets]] · [[AssetServer]] · [[HTTPUtil]] · [[DockerDeployment]] · [[Index]]

**Dosyalar:**
- `cmd/web/main.go`
- `cmd/web/logging.go`
- `cmd/web/router_test.go`
- `cmd/web/logging_test.go`

## Geniş açıklama

Uygulama, kişisel bir web sitesini sunan minimal bir Go sunucusudur. `main` yalnızca süreç yaşam döngüsünü yönetir; route ve middleware kurulumu test edilebilirlik için `newRouter(logger, staticRoot)` fonksiyonuna ayrılmıştır.

### Başlatma sırası

1. **Logger:** `newLogger(os.Getenv("APP_ENV"), os.Stdout)` ile ortam bazlı handler seçilir ve `slog.SetDefault` ile global yapılır ([[AppLogger]]).
2. **Router:** `chi.NewRouter()`; chi'de tüm `Use` çağrıları route kayıtlarından **önce** yapılmalıdır.
3. **Middleware zinciri (dıştan içe):**
   - `SecureHeaders` — en dışta; hata yanıtları dahil her yanıt güvenlik başlıklı ([[SecureHeaders]]).
   - `Logger(logger)` — istek/yanıt logu ve `responseWriter` sarmalayıcısı ([[LoggingMiddleware]]).
   - `Recoverer(logger)` — en içte; panik → 500 + log ([[Recoverer]]).
4. **Statik varlıklar:** `assets.New(os.Getenv("STATIC_DIR"))` ile handler kurulur; hata varsa `newRouter` hata döndürür ve süreç başlamaz. `/static/*` → `http.StripPrefix("/static/", handler)` ([[AssetServer]]).
5. **Sayfa route'u:** `GET /` → `templ.Handler(pages.Home("Özkan")).ServeHTTP` ([[TemplViews]]).
6. **API route'u:** `GET /api/status` → `apiStatusHandler`; `httputil.WriteHTML` ile sabit `statusFragment` döner ([[HTTPUtil]]). Diğer metotlara chi otomatik `405 + Allow: GET` üretir.
7. **404:** `r.NotFound(templ.Handler(pages.NotFound(), templ.WithStatus(404)).ServeHTTP)` ile markalı 404 sayfası.
8. **Sunucu:** `http.Server` timeout'ları `ReadHeaderTimeout: 10s`, `ReadTimeout: 30s`, `WriteTimeout: 30s`, `IdleTimeout: 60s` (gosec G114 uyumlu).
9. **Graceful shutdown:** `signal.NotifyContext(SIGINT, SIGTERM)`; ayrı goroutine `server.Shutdown` çağırır, `shutdownDone` kanalı drain bitmeden sürecin çıkmamasını sağlar.

### Middleware ve route haritası

```mermaid
flowchart LR
    C[İstemci / HTMX / Tarayıcı] --> SH["SecureHeaders"]
    SH --> L["Logger<br/>(responseWriter)"]
    L --> R["Recoverer"]
    R --> MUX["chi Route Tablosu"]

    MUX -->|"GET /"| Home["templ.Handler(pages.Home('Özkan'))"]
    MUX -->|"GET /api/status"| API["apiStatusHandler"]
    MUX -->|"POST /api/status"| M405["405 + Allow: GET"]
    MUX -->|"/static/*"| AS["AssetServer<br/>(StripPrefix)"]
    MUX -->|"bilinmeyen"| NF["pages.NotFound (404)"]

    Home --> Views["layout.Base + pages.Home"]
    API --> HTML["httputil.WriteHTML"]
```

### Graceful shutdown akışı

```mermaid
sequenceDiagram
    participant OS as OS (SIGTERM)
    participant M as main
    participant G as shutdown goroutine
    participant S as http.Server
    participant L as slog

    M->>M: signal.NotifyContext(...)
    M->>S: ListenAndServe()
    OS->>G: ctx.Done()
    G->>G: stop() (ikinci sinyal zorlar)
    G->>L: "Kapanma sinyali alındı"
    G->>S: Shutdown(10s timeout)
    S-->>G: in-flight istekler biter / timeout
    G->>L: "Sunucu düzgün kapatıldı" veya hata
    G-->>M: close(shutdownDone)
    M->>M: <-shutdownDone → çıkış
```

`ListenAndServe` normal kapanmayı `http.ErrServerClosed` ile bildirir; bu hata olarak değerlendirilmez. `stop()` `defer` yerine her iki çıkış yolunda açıkça çağrılır, çünkü `os.Exit` defer'ları çalıştırmaz.

### Test stratejisi

`newRouter`'ın `main`'den ayrılması gerçek zinciri test etmeyi sağlar:

| Test | Doğruladığı sözleşme |
|---|---|
| `TestRouterRecoversPanicAndLogsRequest` | Panik → 500 **ve** istek logu yazılır (zincir sırası) |
| `TestRouterServesHome` | `/` 200 döner, gövdede "Merhaba", CSP başlığı mevcut |
| `TestRouterNotFoundUsesPage` | Bilinmeyen yol → 404 + markalı sayfa |
| `TestRouterMethodNotAllowed` | `POST /api/status` → 405 + `Allow: GET` |
| `TestNewRouterFailsWithoutStaticDir` | Geçersiz statik kökte router kurulumu hata verir |

### Önemli noktalar

- **Metot kısıtı chi'nin işidir:** `r.Get` dışındaki metotlara otomatik `405 + Allow: GET`; handler içinde guard yoktur. Eski ServeMux catch-all tuzağı bu geçişle kapandı ([[Improvements]] I3).
- **Statik kök:** `STATIC_DIR` verilmezse `./static` kullanılır. Kök başlangıçta doğrulanır; yanlış dizinden çalıştırmak sessiz 404 değil, açık başlangıç hatasıdır. Tam CWD bağımsızlığı için `go:embed` alternatifi hâlâ açıktır ([[Improvements]] I4).
- **404 semantiği:** chi'nin düz metin 404'ü yerine `pages.NotFound` render edilir; durum kodu `templ.WithStatus(404)` ile korunur.
- **`statusFragment` sabittir:** Kullanıcı girdisi içermediği için XSS/template injection yüzeyi yoktur; `hx-swap="outerHTML"` ile uyumludur.
- **Hata yolları:** Router kurulum hatası ve `ListenAndServe` hatası `logger.Error` + `os.Exit(1)` ile sonlanır; yanıt yazma hataları [[HTTPUtil]] içinde loglanır.
- **Prod yapılandırması:** [[DockerDeployment]] `APP_ENV=production` ve `STATIC_DIR=/app/static` verir; graceful shutdown Docker `SIGTERM` akışıyla uyumludur.
