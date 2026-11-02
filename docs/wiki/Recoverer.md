---
layer: delivery
dependencies: []
security_risk: []
tech_debt: [panic-after-response-commit-cannot-change-status]
last_updated: 2026-11-02
---

# Recoverer

**Özet:** `internal/middleware/recoverer.go`, handler paniklerini yakalayıp yapılandırılmış `slog` çıktısına yığın iziyle birlikte yazar ve istemciye `500 Internal Server Error` döner. `http.ErrAbortHandler` bilinçli olarak yeniden fırlatılır; çünkü bu değer net/http'ye "bağlantıyı loglamadan kapat" talimatıdır. Middleware, [[LoggingMiddleware]]'in **içinde** yer alır; böylece panik anında bile istek logu `status=500` ile yazılır.

**Kütüphaneler:** Go standard library (`net/http`, `log/slog`, `runtime/debug`, `errors`).

**Bağlantılar:** [[WebServer]] · [[LoggingMiddleware]] · [[AppLogger]] · [[Index]]

**Dosyalar:**
- `internal/middleware/recoverer.go`
- `internal/middleware/recoverer_test.go`
- `cmd/web/main.go` (zincir sırası)

## Geniş açıklama

### Neden chi'nin Recoverer'ı değil?

`net/http` paniği zaten yakalar, ancak yalnızca kendi `stderr`'ine ham yığın izi yazar. Bu davranış üretimdeki JSON log toplama hattını atlar, bağlantıyı yarım bırakır ve istek logunun düşmesine yol açar. chi'nin `middleware.Recoverer`'ı da `stderr`'e yazar ve çıktı hedefi dışarıdan değiştirilemez (`recovererErrorWriter` export edilmemiştir). Bu yüzden proje kendi sürümünü kullanır ve panik kaydı [[AppLogger]] ile aynı yapılandırılmış çıktıya gider.

### Zincir sırası

```mermaid
flowchart LR
    C[İstemci] --> SH[SecureHeaders]
    SH --> L["Logger<br/>(dış)"]
    L --> R["Recoverer<br/>(iç)"]
    R --> H[Handler]

    H -.->|"panic"| R
    R -.->|"log: Handler paniği + stack"| LOG[(slog)]
    R -.->|"500"| L
    L -.->|"log: HTTP Request status=500"| LOG
    L -.->|"500 yanıtı"| C
```

Doğru sıra `Logger(Recoverer(handler))`'dır. Ters sırada `Recoverer(Logger(handler))` panik `Logger`'ın `next.ServeHTTP` çağrısını atlar ve istek logu **tamamen kaybolur**. `recoverer_test.go` içindeki `TestPanicStillLogsRequest` ve `TestWrongOrderLosesRequestLog` bu sözleşmeyi regresyon olarak korur; `router_test.go` ise gerçek chi zincirinde aynı davranışı doğrular.

### Panik yaşam döngüsü

```mermaid
sequenceDiagram
    participant H as Handler
    participant R as Recoverer
    participant L as Logger
    participant SL as slog

    H->>H: panic(v)
    R->>R: recover()
    alt v == http.ErrAbortHandler (veya wrapped)
        R-->>H: panic(v) yeniden fırlatılır
    else diğer panik
        R->>SL: ErrorContext("Handler paniği", panic, stack)
        R->>R: w.WriteHeader(500)
        R-->>L: normal dönüş
        L->>SL: "HTTP Request" status=500
    end
```

### Tasarım kararları

- **`errors.Is` ile ErrAbortHandler:** Sarmalanmış (`fmt.Errorf("%w", http.ErrAbortHandler)`) değerler de yeniden fırlatılır; aksi halde sessizce yutulur ve net/http'nin bağlantıyı kapatma semantiği bozulur.
- **Yanıt commit edildikten sonraki panik:** `WriteHeader(500)` artık durum kodunu değiştiremez; istemci yarım yanıt alır. Bu, HTTP protokolünün doğal sınırıdır ve front-matter'daki `tech_debt` alanında izlenir. Kod bu durumda yalnızca loglama garantisi verir.
- **`ErrorContext`:** İstek context'i log kaydına taşınır; iptal edilen isteklerde log altyapısı context'i görebilir.
- **Yığın izi:** `debug.Stack()` string olarak loglanır; panic değeri `slog.Any` ile tipinden bağımsız kaydedilir (string, error, struct vb.).

### Test kapsamı

Panik → 500 dönüşümü, panik + stack loglanması, panik yokken handler'a dokunulmaması, `ErrAbortHandler` ve sarmalanmış varyantının yeniden fırlatılması, doğru/ters zincir sırasının istek loguna etkisi ve non-string panik değerlerinin loglanması test edilir.
