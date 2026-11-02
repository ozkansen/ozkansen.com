---
layer: delivery
dependencies: []
security_risk: [csp-unsafe-eval-for-alpine, hsts-missing-behind-tls-proxy]
tech_debt: []
last_updated: 2026-11-02
---

# SecureHeaders

**Özet:** `internal/middleware/secureheaders.go`, tüm HTTP yanıtlarına CSP, `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy` ve `Permissions-Policy` başlıklarını ekler; HSTS yalnızca TLS'li bağlantıda gönderilir. Clickjacking, MIME sniffing, referrer sızıntısı ve kullanılmayan tarayıcı API'lerini kapatır. Zincirin en dışında yer aldığı için 404/405/500 dahil her yanıt korumalıdır ([[Improvements]] I2).

**Kütüphaneler:** Go standard library (`net/http`).

**Bağlantılar:** [[WebServer]] · [[TemplViews]] · [[StaticAssets]] · [[Security_Audit]] · [[Index]]

**Dosyalar:**
- `internal/middleware/secureheaders.go`
- `internal/middleware/secureheaders_test.go`
- `cmd/web/main.go` (zincir bağlama noktası)

## Geniş açıklama

### Middleware zincirindeki yeri

```mermaid
flowchart LR
    C[İstemci] --> SH["SecureHeaders<br/>(en dış)"]
    SH --> L["Logger"]
    L --> R["Recoverer"]
    R --> H[Handler]
```

`SecureHeaders`, `func(http.Handler) http.Handler` imzasına sahiptir; `r.Use(middleware.SecureHeaders)` şeklinde parantezsiz takılır. En dışta olması, handler hata döndürdüğünde bile başlıkların set edilmesini garanti eder.

### Başlık seti

| Header | Değer | Engellediği risk |
|---|---|---|
| `Content-Security-Policy` | `default-src 'self'; script-src 'self' 'unsafe-eval'; style-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'self'; frame-ancestors 'none'` | Inline/harici script XSS, object embed, base tag kaçırma, clickjacking |
| `X-Frame-Options` | `DENY` | Clickjacking (eski tarayıcılar) |
| `X-Content-Type-Options` | `nosniff` | MIME sniffing ile içerik çalıştırma |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | Cross-origin URL sızıntısı |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=(), payment=(), usb=(), ...` | Kullanılmayan tarayıcı API'leri |
| `Strict-Transport-Security` | `max-age=31536000` | Yalnızca `r.TLS != nil` iken gönderilir |

`Permissions-Policy` listesi; accelerometer, autoplay, camera, display-capture, encrypted-media, fullscreen, geolocation, gyroscope, magnetometer, microphone, payment, picture-in-picture, screen-wake-lock, usb ve xr-spatial-tracking özelliklerini kapatır.

### HSTS koşulu

```mermaid
flowchart TD
    Req["İstek"] --> TLS{"r.TLS != nil?"}
    TLS -->|evet| Set["Strict-Transport-Security: max-age=31536000"]
    TLS -->|hayır| Skip["Başlık gönderilmez"]
    Set --> Next[next.ServeHTTP]
    Skip --> Next
```

HSTS düz HTTP'de gönderilirse tarayıcı alan adını HTTP'ye karşı kalıcı olarak kilitler ve kullanıcı siteye erişemez; bu yüzden koşul zorunludur. `includeSubDomains` bilinçli olarak yoktur: HTTPS'e geçmemiş başka alt alan adlarını da kilitleyebilir.

**Bilinen boşluk:** TLS bir reverse proxy'de sonlandırılıyorsa `r.TLS` nil olur ve HSTS gönderilmez. Güvenilir proxy listesi olmadan `X-Forwarded-Proto`'ya güvenmek başlık sahteciliğine açık olduğu için bu bilinçli olarak ertelenmiştir; front-matter'daki `security_risk` alanında izlenir.

### `'unsafe-eval'` kararı

Alpine.js, `x-data="{ open: false }"` gibi ifadeleri çalışma zamanında `new Function()` ile derler — CSP terminolojisinde bu eval'dir. `'unsafe-eval'` olmadan Alpine kartı sessizce bozulur. En yaygın vektörler (inline script, harici script kaynağı) hâlâ engellidir; ancak eval tabanlı sömürülere karşı koruma zayıflar. Kapatmak için iki yol vardır:

1. `@alpinejs/csp` build'i kullanıp ifadeleri `Alpine.data()` kaydına taşımak.
2. Tek demo kartı için Alpine'i kaldırıp vanilla JS'e geçmek.

### Test kapsamı

`secureheaders_test.go`; beş başlığın varlığını, düz HTTP'de HSTS'in **gönderilmediğini**, TLS'te gönderildiğini, 404/500 hata yanıtlarında da başlıkların korunduğunu ve `Permissions-Policy`'nin ilgili API'leri gerçekten kapattığını doğrular.

### Önemli noktalar

- HTMX `hx-get` aynı origin'e gider; `connect-src` gerekmez, `default-src 'self'` kapsamındadır.
- Stil ve fontlar harici CDN'den gelmediği için `style-src 'self'` yeterlidir.
- Yeni harici kaynak (web fontu, analytics, CDN script) eklenirse CSP güncellenmelidir; aksi halde tarayıcı kaynağı bloklar.
- `frame-ancestors 'none'` modern, `X-Frame-Options: DENY` eski tarayıcılar içindir; ikisi birlikte tutulur.
