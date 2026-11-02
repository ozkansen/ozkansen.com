---
last_updated: 2026-11-02
---

# Index

**Özet:** Bu dosya projenin Bilgi Grafiği ana haritasıdır (Knowledge Graph Index). Tüm wiki node'larını listeler, katman dağılımını gösterir ve bir isteğin istemciden yanıta kadar izlediği akışı özetler. Yeni bir modül/fikir araştırmadan önce buradan başlayın.

> **Son INGEST:** 2026-11-02 · commit `dc74f0e` · kapsam: `cmd/web` logger ayrımı, panic recoverer, `internal/assets` paketi, markalı 404, HTMX 4.0.1 / Alpine 3.17.5 yükseltmesi, Docker multi-stage build. Yeni node'lar: [[AppLogger]], [[Recoverer]], [[AssetServer]], [[DockerDeployment]].

## Mimari Harita

```mermaid
flowchart LR
    subgraph Delivery
        WebServer
        AppLogger
        SecureHeaders
        LoggingMiddleware
        Recoverer
        HTTPUtil
        TemplViews
        StaticAssets
        AssetServer
    end

    subgraph Tooling
        DevTooling
        DockerDeployment
        Linting
        Security_Audit
        Improvements
    end

    Client[İstemci] --> WebServer
    WebServer --> SecureHeaders
    WebServer --> LoggingMiddleware
    WebServer --> Recoverer
    WebServer --> AppLogger
    WebServer --> HTTPUtil
    WebServer --> TemplViews
    WebServer --> AssetServer
    AssetServer --> StaticAssets
    TemplViews --> StaticAssets
    TemplViews --> SecureHeaders
    TemplViews --> HTTPUtil
    DevTooling --> TemplViews
    DevTooling --> StaticAssets
    DevTooling --> WebServer
    DevTooling --> DockerDeployment
    DockerDeployment --> WebServer
    DockerDeployment --> AssetServer
    Linting --> WebServer
    Linting --> TemplViews
    Security_Audit --> WebServer
    Security_Audit --> SecureHeaders
    Security_Audit --> LoggingMiddleware
    Security_Audit --> Recoverer
    Security_Audit --> AssetServer
    Security_Audit --> Improvements
```

## Node Listesi

### Delivery Katmanı
- [[WebServer]] — giriş noktası, chi v5 router (`r.Get` → otomatik 405), middleware zinciri, `http.Server` timeout'ları, graceful shutdown
- [[AppLogger]] — ortam bazlı `slog` kurulumu: prod JSON/Info, dev tint/Debug, okunur süre, TTY renk kontrolü
- [[SecureHeaders]] — CSP + nosniff + DENY + Referrer-Policy + Permissions-Policy; HSTS yalnızca TLS'te
- [[LoggingMiddleware]] — istek/yanıt logu, `responseWriter` sarmalayıcısı, kontrol karakteri temizliği, portsuz `remote_ip`
- [[Recoverer]] — panik → yapılandırılmış log + stack → 500; `ErrAbortHandler` yeniden fırlatma, zincir sırası sözleşmesi
- [[HTTPUtil]] — `httputil.WriteHTML`: Content-Type + durum kodu ile HTML yanıtı, commit sonrası hata loglama
- [[TemplViews]] — templ view katmanı: `layout.Base`, `pages.Home`, `pages.NotFound`
- [[StaticAssets]] — Tailwind v4 `@source` + sürümlü HTMX 4.0.1 / Alpine 3.17.5 / compat 4.0.1 kopyaları
- [[AssetServer]] — `internal/assets`: dizin listeleme kapalı, cache politikası, başlangıçta kök doğrulama

### Araçlar / Süreç
- [[DevTooling]] — `Makefile` (dev/build/lint) + `.air.toml` hot-reload pipeline
- [[DockerDeployment]] — 5 aşamalı multi-stage Docker build, `APP_ENV=production`, `STATIC_DIR`, non-root runtime
- [[Linting]] — golangci-lint v2 konfigürasyonu: linter seti, ayarlar, exclusion'lar, gofumpt/gci
- [[Security_Audit]] — OWASP + performans denetimi (2026-11-02): açık bulgular yalnızca LOW
- [[Improvements]] — önceliklendirilmiş backlog: kapanan I1–I7, açık I8–I16

## Bağımlılık Grafiği

```mermaid
graph TD
    WebServer --> SecureHeaders
    WebServer --> LoggingMiddleware
    WebServer --> Recoverer
    WebServer --> AppLogger
    WebServer --> HTTPUtil
    WebServer --> TemplViews
    WebServer --> AssetServer
    LoggingMiddleware --> AppLogger
    Recoverer --> AppLogger
    AssetServer --> StaticAssets
    TemplViews --> StaticAssets
    TemplViews --> HTTPUtil
    DevTooling --> DockerDeployment
    DevTooling --> Linting
    Security_Audit --> Improvements
```

## Uçtan Uca İstek Akışı

```mermaid
sequenceDiagram
    participant C as Tarayıcı (HTMX/Alpine)
    participant SH as SecureHeaders
    participant L as Logger
    participant R as Recoverer
    participant M as chi Router
    participant V as TemplViews
    participant U as HTTPUtil
    participant A as AssetServer

    C->>SH: GET /
    SH->>L: güvenlik başlıkları set edildi
    L->>R: responseWriter ile sarmalandı
    R->>M: route eşleşmesi
    M->>V: pages.Home + layout.Base
    V-->>L: HTML
    L-->>C: status/bytes/duration loglu yanıt

    C->>SH: GET /static/css/styles.css
    SH->>L: istek logu başlar
    L->>M: route
    M->>A: StripPrefix sonrası handler
    A-->>C: 200 + Cache-Control (must-revalidate)

    C->>SH: GET /api/status (HTMX)
    SH->>L: istek logu
    L->>M: route
    M->>U: WriteHTML(200, fragment)
    U-->>C: text/html; charset=utf-8

    C->>SH: POST /api/status
    M-->>C: 405 + Allow: GET
```

## İnceleme Rehberi

1. Uygulamanın nereden başladığını görmek için → [[WebServer]]
2. Log biçimi/seviyesi ve ortam davranışı için → [[AppLogger]]
3. Yanıt güvenlik başlıkları için → [[SecureHeaders]]
4. Her isteğin nasıl loglandığını anlamak için → [[LoggingMiddleware]]
5. Paniklerin nasıl 500'e çevrildiğini görmek için → [[Recoverer]]
6. HTML yanıtlarının nasıl yazıldığı için → [[HTTPUtil]]
7. Sayfa render ve component hiyerarşisi için → [[TemplViews]]
8. Stillerin/JS varlıklarının nasıl derlendiği için → [[StaticAssets]]
9. Statik varlıkların nasıl sunulduğu ve cache'lendiği için → [[AssetServer]]
10. Geliştirme/üretim pipeline'ı için → [[DevTooling]]
11. Konteyner imajının nasıl üretildiği için → [[DockerDeployment]]
12. Lint kural ve istisnaları için → [[Linting]]
13. Güvenlik/performans riskleri ve temiz alanlar için → [[Security_Audit]]
14. Risk giderme planı ve refactor sırası için → [[Improvements]]
