---
layer: repository
dependencies: [Security_Audit, WebServer, SecureHeaders, LoggingMiddleware, Recoverer, AssetServer, DockerDeployment]
last_updated: 2026-11-02
---

# Improvements

**Özet:** Bu node, [[Security_Audit]] bulgularından doğan önceliklendirilmiş çözüm backlog'udur. 2026-11-02 itibarıyla eski P1 serisinin tamamı (graceful shutdown, security headers, metot guard'ı, log sanitization, repo hijyeni, handler sadeleştirmesi) kapanmıştır. Açık maddeler yalnızca `[LOW]` sertleştirme ve operasyonel hijyen kalemleridir; hiçbiri yayına engel değildir.

**Kütüphaneler/Standartlar:** Go standard library (`net/http`, `context`, `os/signal`), OWASP secure headers rehberi, Docker multi-stage build best practices.

**Bağlantılar:** [[Security_Audit]] · [[WebServer]] · [[SecureHeaders]] · [[LoggingMiddleware]] · [[Recoverer]] · [[AssetServer]] · [[DockerDeployment]] · [[Index]]

**Dosyalar:**
- Etkilenecek dosyalar: `Dockerfile`, `.dockerignore`, `internal/assets/assets.go`, `internal/middleware/secureheaders.go`, `static/js/`

## Geniş açıklama

### Backlog görünümü

```mermaid
flowchart TD
    subgraph DONE["✅ Kapananlar"]
        I1["I1 Graceful shutdown"]
        I2["I2 Security headers"]
        I3["I3 /api/status 405"]
        I5["I5 Log sanitization"]
        I6["I6 Repo hijyeni"]
        I7["I7 Handler sadeleştirme"]
    end
    subgraph P2["P2 — Sertleştirme"]
        I13["I13 HSTS proxy desteği"]
        I15["I15 Alpine CSP build"]
        I14["I14 Log retention / PII"]
    end
    subgraph P3["P3 — Operasyonel hijyen"]
        I4["I4 go:embed statik"]
        I8["I8 JS cache anahtarı"]
        I9["I9 templ sürüm pinleme"]
        I10["I10 npm ci"]
        I11["I11 HEALTHCHECK"]
        I12["I12 .dockerignore"]
        I16["I16 Commit sonrası panik dokümantasyonu"]
    end
```

### Kapanan maddeler

| ID | Konu | Kanıt |
|---|---|---|
| I1 | Graceful shutdown | `signal.NotifyContext` + `Shutdown(10s)` + `shutdownDone` ([[WebServer]]) |
| I2 | Güvenlik başlıkları | `middleware.SecureHeaders` zincirin en dışında ([[SecureHeaders]]) |
| I3 | `/api/status` metot guard'ı | chi `r.Get` → otomatik `405 + Allow: GET`; `TestRouterMethodNotAllowed` |
| I5 | Log sanitization | `stripControlChars` + `remoteIP`; `TestUntrustedFieldsAreSanitized` |
| I6 | Repo hijyeni | `.DS_Store` ignore, minified CSS kararı |
| I7 | `apiStatusHandler` sadeleştirmesi | Düz fonksiyon + `const statusFragment` |

### P2 — Sertleştirme

#### I13 — HSTS'in ters proxy arkasında desteklenmesi `[LOW]` → [[SecureHeaders]]
TLS reverse proxy'de sonlanıyorsa `r.TLS` nil olur ve HSTS gönderilmez. Güvenilir proxy listesi (ör. `TRUSTED_PROXIES` env) tanımlanıp yalnızca bu kaynaklardan gelen `X-Forwarded-Proto: https` dikkate alınmalıdır. Doğrudan başlığa güvenmek sahteciliğe açıktır; bu yüzden mevcut kod bilinçli olarak bekliyor.

#### I14 — Log retention ve PII politikası `[LOW]` → [[LoggingMiddleware]]
`remote_ip` hâlâ tam IP olarak loglanıyor. Seçenekler: (a) son octet maskeleme (`203.0.113.0`), (b) retention süresini (ör. 30 gün) log altyapısında tanımlama, (c) kamuya açık dağıtımda IP loglamayı tamamen kapatma. Karar dağıtım ortamına bağlıdır.

#### I15 — Alpine CSP build'ine geçiş `[LOW]` → [[SecureHeaders]]
`script-src 'self' 'unsafe-eval'` zayıflığını kaldırmak için `@alpinejs/csp` kullanılmalı ve `x-data` ifadeleri `Alpine.data()` kayıtlarına taşınmalıdır. Alternatif: tek demo kartını vanilla JS'e çevirip Alpine'i tamamen kaldırmak.

### P3 — Operasyonel hijyen

#### I4 — Statik varlıkları gömme (`go:embed`) `[LOW]` → [[AssetServer]]
`STATIC_DIR` ile CWD bağımlılığı yönetilebilir hale geldi; ancak varsayılan hâlâ `./static`. Tek-binary dağıtım istenirse `//go:embed static` + `fs.Sub` ile kök tamamen binary'ye gömülebilir. Dizin listeleme ve cache davranışı [[AssetServer]]'da zaten çözüldüğü için embed geçişi yalnızca kök seçimini etkiler.

#### I8 — JS cache anahtarını sürümden türetme `[LOW]` → [[AssetServer]]
`cacheControl` yalnızca `js/` önekine bakıyor. İyileştirme: dosya adında `_<semver>` deseni arayan bir doğrulama eklemek; eşleşmeyen dosyalar için `must-revalidate` dönmek. Böylece sürümsüz JS yanlışlıkla 1 yıl cache'lenmez. [[StaticAssets]]'teki "sürüm numarası zorunlu" kuralı otomatikleşir.

#### I9 — `templ` aracını pinleme `[LOW]` → [[DockerDeployment]]
`tools-templ` aşaması `go install .../templ@latest` kullanıyor. `go.mod`'daki `templ` sürümüyle eşleşen sabit bir sürüm (`@v0.3.1100`) yazılmalı; aksi halde build çıktısı araç sürümüne göre değişebilir.

#### I10 — `npm ci` kullanımı `[LOW]` → [[DockerDeployment]]
`package-lock.json` mevcut olduğu halde Docker `npm install` çalıştırıyor. `npm ci` deterministik kurulum sağlar ve lockfile ile `package.json` uyuşmazlığında hata verir.

#### I11 — `HEALTHCHECK` `[LOW]` → [[DockerDeployment]]
Runtime imajına `GET /api/status` veya `/` üzerinden hafif bir healthcheck eklenebilir. `curl`/`wget` kurulumu istemiyorsanız küçük bir Go healthcheck binary'si veya orchestrator probe'u tercih edilmelidir.

#### I12 — `.dockerignore` `[LOW]` → [[DockerDeployment]]
`node_modules`, `dist`, `.git`, `tmp` gibi dizinler build context'e giriyor. Bir `.dockerignore` dosyası build süresini ve context boyutunu ciddi biçimde düşürür; ayrıca yanlışlıkla hassas dosya kopyalanmasını engeller.

#### I16 — Commit sonrası panik davranışının belgelenmesi `[LOW]` → [[Recoverer]]
Yanıt başlıkları gönderildikten sonra oluşan panikte 500 uygulanamaz; istemci yarım yanıt alır. HTTP protokolünün sınırı olan bu davranış [[Recoverer]] sayfasında `tech_debt` olarak izleniyor. Gelecekte streaming/SSE eklenirse `http.ResponseController` ve tamponlama stratejisi yeniden değerlendirilmelidir.

### Süreç notu

- Yeni bir madde uygulandığında ilgili modülün `security_risk`/`tech_debt` front-matter'ı ve [[Security_Audit]] tablosu aynı INGEST'te güncellenmelidir.
- Yeni middleware/paket eklenirse wiki'ye yeni node açılmalı ve [[Index]] grafiğine bağlanmalıdır.
- Öncelik tanımı: P2 = dağıtım sertleştirmesi, P3 = hijyen/otomasyon. Açık `[HIGH]` madde yoktur.
