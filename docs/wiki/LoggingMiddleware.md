---
layer: delivery
dependencies: []
security_risk: [pii-ip-in-logs]
tech_debt: []
last_updated: 2026-11-02
---

# LoggingMiddleware

**Özet:** `internal/middleware/logging.go` tüm HTTP isteklerini yakalayıp `slog` ile yapılandırılmış biçimde loglar. `responseWriter` sarmalayıcısı durum kodunu ve yazılan bayt sayısını izler; `Flush`/`Hijack`/`Push`/`Unwrap` yeteneklerini temel yazıcıya ileri taşır. İstemciden gelen `method`, `path` ve `user_agent` değerleri loglanmadan önce kontrol karakterlerinden arındırılır; `remote_ip` port'tan ayrılarak kaydedilir.

**Kütüphaneler:** Go standard library (`net/http`, `log/slog`, `net`, `bufio`, `io`, `errors`, `strings`, `time`).

**Bağlantılar:** [[WebServer]] · [[Recoverer]] · [[AppLogger]] · [[Index]]

**Dosyalar:**
- `internal/middleware/logging.go`
- `internal/middleware/logging_test.go`

## Geniş açıklama

Paket, `func(http.Handler) http.Handler` imzasında tek bir `Logger(logger)` fonksiyonu sunar; [[WebServer]] bunu chi zincirine `r.Use` ile takar. Logger, [[Recoverer]]'ın **dışında** yer alır; böylece panik 500'e çevrildikten sonra istek logu da yazılır (sıra sözleşmesi için [[Recoverer]]).

### responseWriter sarmalayıcısı

`http.ResponseWriter` gömülüdür; kritik yazma yolları kesilir:

| Metot | Davranış |
|---|---|
| `WriteHeader(code)` | İlk çağrıyı uygular ve `status`'a yazar; sonraki çağrıları yoksayar (net/http semantiğiyle uyum) |
| `Write(b)` | İlk yazmada `wroteHeader=true`; baytları biriktirir. `status` zaten varsayılan `200`'dir |
| `WriteString(s)` | `io.StringWriter` yolunu ileri taşır; [[HTTPUtil]]'deki `io.WriteString` ekstra `[]byte` dönüşümü yapmaz |
| `Flush()` | Temel yazıcı `http.Flusher` ise iletir; değilse sessizce yok sayılır |
| `Hijack()` | WebSocket/uzun poll için bağlantıyı devreder; desteklenmiyorsa hata döner |
| `Push(target, opts)` | HTTP/2 server push; desteklenmiyorsa `http.ErrNotSupported` |
| `Unwrap()` | `http.ResponseController`'ın sarmalayıcıyı aşmasını sağlar |

`status` alanı `200` ile başlatılır. Böylece `WriteHeader` çağırmayan handler'larda bile logda `status=0` görünmez; regresyon `TestLoggerLogsActualStatus` ile korunur (handler hiçbir şey yazmıyor, `Write`, `WriteString`, `WriteHeader`, 204, çift `WriteHeader` senaryoları).

### Yaşam döngüsü

```mermaid
sequenceDiagram
    participant C as İstemci
    participant L as Logger
    participant RW as responseWriter
    participant N as Sonraki Handler
    participant SL as slog

    C->>L: HTTP isteği
    L->>L: start := time.Now()
    L->>RW: newResponseWriter(w) // status=200
    L->>N: next.ServeHTTP(rw, r)
    N->>RW: WriteHeader / Write / WriteString
    RW-->>C: HTTP yanıtı
    L->>L: duration := time.Since(start)
    L->>SL: Log(ctx, level, "HTTP Request", ...)
```

### Log alanları

| Alan | Kaynak | İşlem |
|---|---|---|
| `method` | `r.Method` | `stripControlChars` |
| `path` | `r.URL.Path` | `stripControlChars` |
| `status` | `rw.status` | — (varsayılan 200) |
| `bytes` | `rw.bytesWritten` | — |
| `duration` | `time.Since(start)` | [[AppLogger]] prod'da okunur string'e çevirir |
| `remote_ip` | `r.RemoteAddr` | `remoteIP` → port ayrılır |
| `user_agent` | `r.UserAgent()` | `stripControlChars` |

Seviye durum koduna göre seçilir: `>=500` → `Error`, `>=400` → `Warn`, diğerleri → `Info`. Kayıt `logger.Log(r.Context(), ...)` ile yazılır; istek context'i log hattına taşınır.

### Güvenlik davranışları

- **Log injection (S4 → kapandı):** `stripControlChars`, `r < 0x20` ve `0x7f` karakterlerini siler. `slog` handler'ları bu karakterleri zaten kaçışladığı için bu savunma derinliğidir; log çıktısı başka bir sink'e aktarılsa veya handler değişse bile ham kontrol karakteri taşınmaz. `TestUntrustedFieldsAreSanitized` görünür Unicode içeriğin korunduğunu da doğrular.
- **PII (S5 → açık):** `remoteIP`, `net.SplitHostPort` ile portu atar; efemer port log gürültüsünü ve gereksiz PII'yi azaltır. Ancak IP'nin kendisi hâlâ loglanır; retention/anonimleştirme politikası tanımlı değildir. Ayrıştırılamayan adreslerde veri kaybını önlemek için ham değer döndürülür.
- **`ErrAbortHandler`:** Bu middleware'e özgü değildir; [[Recoverer]] bu değeri yeniden fırlatarak net/http'nin bağlantıyı sessizce kapatma semantiğini korur.

### Test kapsamı

`logging_test.go`; kontrol karakteri temizliğini (satır sonu, NUL, DEL, sahte log satırı, Unicode), gerçek durum kodunun loglanmasını, `remoteIP` ayrıştırma tablosunu, port atmanın kararlılığını, `bytesWritten` sayımını ve uçtan uca `remote_ip` alanının portsuz olduğunu doğrular.

### Önemli noktalar

- Bağımlılık tek yönlüdür: [[WebServer]] bu paketi kullanır; paket diğer internal modüllere bağımlı değildir.
- `responseWriter`'ın varsayılan `200` davranışı sayesinde logger tarafında "0 aslında 200" normalizasyonu gerekmez.
- Yeni bir istemci kaynaklı alan loglanırsa `stripControlChars`'tan geçirilmelidir.
