---
layer: delivery
dependencies: []
security_risk: []
tech_debt: []
last_updated: 2026-11-02
---

# AppLogger

**Özet:** `cmd/web/logging.go`, ortama göre `slog` handler'ı kuran `newLogger` fonksiyonunu barındırır. `APP_ENV=production` iken JSON + `Info` seviyesi, diğer tüm değerlerde renkli metin + `Debug` seviyesi kullanılır. `readableDuration` süre alanlarını okunur biçime çevirir; `isTerminal` ise renk kodlarının yalnızca gerçek terminale yazılmasını sağlar.

**Kütüphaneler:** Go standard library (`log/slog`, `os`, `io`, `strings`), `github.com/lmittmann/tint` (renkli text handler).

**Bağlantılar:** [[WebServer]] · [[LoggingMiddleware]] · [[DockerDeployment]] · [[Index]]

**Dosyalar:**
- `cmd/web/logging.go`
- `cmd/web/logging_test.go`

## Geniş açıklama

Logger kurulumu `main`'den ayrılmıştır; böylece çıktı biçimi ve seviye davranışı gerçek süreç başlatmadan test edilebilir. `newLogger` bir `*slog.Logger` döndürür ve `main` bunu `slog.SetDefault` ile global logger yapar; [[HTTPUtil]] gibi `slog.Default()` kullanan paketler de aynı yapılandırmadan beslenir.

### Ortam matrisi

| `APP_ENV` | Handler | Seviye | Zaman biçimi | Renk |
|---|---|---|---|---|
| `production` (büyük/küçük harf duyarsız) | `slog.NewJSONHandler` | `Info` | slog varsayılanı (RFC3339 + nanosaniye) | — |
| diğer / boş | `tint.NewTextHandler` | `Debug` | `2006-01-02T15:04:05.000Z07:00` | yalnızca TTY ise |

```mermaid
flowchart TD
    Env["APP_ENV"] --> Eq{"EqualFold(env, 'production')"}
    Eq -->|evet| JSON["JSONHandler<br/>Level=Info<br/>ReplaceAttr=readableDuration"]
    Eq -->|hayır| Text["tint.TextHandler<br/>Level=Debug<br/>TimeFormat=timeFormat<br/>NoColor=!isTerminal(w)"]
    JSON --> Default["slog.SetDefault"]
    Text --> Default
    Default --> Users["WebServer · LoggingMiddleware · HTTPUtil"]
```

### Tasarım kararları

- **`EqualFold`:** `APP_ENV=Production` yazımı sessizce geliştirme moduna düşmez.
- **Prod'da `Info`:** `Debug` hem gürültü hem maliyettir; prod çıktısı makine tarafından toplanacak şekilde JSON'dur.
- **Okunur süre:** `slog.Duration` JSON'da varsayılan olarak çıplak int64 nanosaniye yazar (`"duration":81009`). `readableDuration`, yalnızca `slog.KindDuration` olan attribute'ları `81µs` gibi string'e çevirir; `status`, `bytes` gibi sayısal alanlar sayı olarak kalır. Geliştirme çıktısındaki `40.199µs` ile de tutarlılık sağlar.
- **TTY algılama:** `isTerminal`, `io.Writer`'ı `*os.File` olarak tip assert eder ve `ModeCharDevice` bitine bakar. Dosya, pipe veya `docker logs` hedeflerinde ANSI kaçış kodları yazılmaz.
- **Zaman damgası:** Geliştirme biçimi yıl ve saat dilimi içerir; loglar farklı yıl/saat dilimleri arasında karşılaştırılabilir kalır.

### Test kapsamı

`cmd/web/logging_test.go` şunları doğrular: prod çıktısının geçerli JSON olduğu, geliştirme çıktısının JSON olmadığı, ortam bazlı `Debug` bastırma, zaman damgasında yıl + saat dilimi bulunması, terminal olmayan hedefte renk kodu olmaması, prod süre alanının `81µs` biçiminde olması ve süre dışı attribute'ların değişmediği.

### Önemli noktalar

- Yeni bir log alanı eklenirse `readableDuration` yalnızca `Duration` tipini etkiler; diğer tipler olduğu gibi kalır.
- `slog.SetDefault` çağrısı `main`'de yapılır; bu paket global state'e dokunmaz, yalnızca logger üretir.
- Prod'da JSON handler'ın zaman biçimi bilinçli olarak özelleştirilmemiştir; log toplama altyapısı RFC3339 + nanosaniye bekler.
