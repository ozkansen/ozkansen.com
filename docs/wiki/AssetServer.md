---
layer: delivery
dependencies: [WebServer, StaticAssets, DevTooling]
security_risk: []
tech_debt: [js-cache-heuristic-by-path-prefix]
last_updated: 2026-11-02
---

# AssetServer

**Özet:** `internal/assets` paketi, `static/` altındaki varlıkları sunan özel HTTP handler'ı üretir. `http.FileServer`'ın üç istenmeyen varsayılanını düzeltir: dizin listelemesini kapatır, sürümlü JS dosyalarını `immutable` cache'ler ve varlık kökünü başlangıçta doğrulayarak yanlış dizinden çalıştırmayı sessiz 404'ler yerine açık hataya çevirir. Kök varsayılan olarak `./static`'tir; `STATIC_DIR` ile değiştirilebilir.

**Kütüphaneler:** Go standard library (`net/http`, `io/fs`, `os`, `path`, `strings`, `fmt`).

**Bağlantılar:** [[WebServer]] · [[StaticAssets]] · [[DevTooling]] · [[Index]]

**Dosyalar:**
- `internal/assets/assets.go`
- `internal/assets/assets_test.go`

## Geniş açıklama

### Sorumluluk sınırı

| Paket | Sorumluluk |
|---|---|
| [[StaticAssets]] | Dosyaların kendisi: CSS kaynağı/çıktısı, sürümlü JS kopyaları |
| **AssetServer** | Bu dosyaların HTTP üzerinden güvenli ve doğru cache başlıklarıyla sunulması |
| [[WebServer]] | `/static/*` yolunu `StripPrefix` ile bu handler'a bağlamak |

### Başlatma ve doğrulama

`assets.New(root)` boş `root` için `DefaultRoot` (`./static`) kullanır. `os.DirFS(root)` ile dosya sistemi açılır ve `fs.Stat(fsys, ".")` ile kökün var olan bir dizin olduğu doğrulanır. Hata durumunda `newRouter` hata döndürür, `main` bunu loglayıp `os.Exit(1)` ile sonlanır. Bu "fail fast" tercihi bilinçlidir: varlıklar sunulamayacaksa sunucunun sağlıklı görünüp her sayfada 404 üretmesi daha kötüdür.

```mermaid
flowchart TD
    Main["main: STATIC_DIR env"] --> New["assets.New(root)"]
    New --> Default{"root boş?"}
    Default -->|evet| D["./static"]
    Default -->|hayır| R[root]
    D --> FS["os.DirFS"]
    R --> FS
    FS --> Stat{"fs.Stat('.')<br/>dizin mi?"}
    Stat -->|hayır| Err["hata → newRouter → os.Exit(1)"]
    Stat -->|evet| Handler["newHandler(fsys)"]
    Handler --> Route["r.Handle('/static/*',<br/>StripPrefix('/static/', h))"]
```

### İstek akışı

```mermaid
sequenceDiagram
    participant C as İstemci
    participant W as WebServer (chi)
    participant A as AssetServer
    participant F as http.FileServerFS

    C->>W: GET /static/js/htmx_4.0.1.min.js
    W->>A: StripPrefix sonrası /js/htmx_4.0.1.min.js
    A->>A: fsPath → js/htmx_4.0.1.min.js
    A->>A: fs.Stat(fsys, name)
    alt dosya yok
        A->>F: ServeHTTP (404, Cache-Control yok)
    else dizin
        A-->>C: http.NotFound (404, cache'lenmez)
    else dosya
        A->>A: Cache-Control = cacheControl(name)
        A->>F: ServeHTTP (dosya içeriği)
        F-->>C: 200 + içerik + Cache-Control
    end
```

### Dizin listeleme ve hata cache'i

- `fs.Stat` sonucu dizin ise `http.NotFound` döner ve `return` edilir. Burada **hiçbir `Cache-Control` başlığı set edilmez**: `http.Error`, `net/http`'in aksine `Cache-Control`'ı silmez; başlık önceden konulsaydı bir hata yanıtı bir yıl cache'lenebilirdi.
- Dosya yoksa `http.FileServerFS`'in kendi 404 yolu kullanılır; net/http hata yolunda `Cache-Control`'ı zaten temizler.
- Testler (`TestErrorResponseIsNotCacheable`) eksik dosya, dizin ve kök isteklerinin `immutable` cache'lenmediğini doğrular.

### Cache politikası

```mermaid
flowchart LR
    Name["fs.FS yolu"] --> Pre{"strings.HasPrefix(name, 'js/')"}
    Pre -->|evet| Imm["public, max-age=31536000, immutable"]
    Pre -->|hayır| Reval["public, max-age=0, must-revalidate"]
```

| Yol | Başlık | Gerekçe |
|---|---|---|
| `js/*` | `immutable`, 1 yıl | Dosya adları sürüm taşır (`htmx_4.0.1.min.js`); içerik ad değişmeden değişmez |
| `css/*`, diğer | `must-revalidate` | `styles.css` sürüm taşımaz; güncelleme aynı adla gelir, ETag/Last-Modified ile 304 alınır |

`fsPath`, gelen URL yolunu `fs.FS` biçimine çevirir: `path.Clean("/"+urlPath)` ile `..` segmentleri normalize edilir, baştaki `/` kaldırılır, boş sonuç `.` olur. `os.DirFS` ayrıca kök dışına çıkan yolları reddeder; path traversal koruması iki katmanlıdır.

### Önemli noktalar

- **Cache anahtarı yol öneki:** `js/` altına sürüm taşımayan bir dosya eklenirse yanlışlıkla 1 yıl `immutable` cache'lenir. Bu, front-matter'daki `tech_debt` olarak izlenir (bkz. [[Improvements]] I8). Yeni JS eklerken sürüm numarası dosya adına yazılmalıdır.
- Handler `fs.FS` parametresi aldığı için testler `fstest.MapFS` ile diske dokunmadan çalışır.
- `New` yalnızca başlangıçta bir kez çağrılır; istek başına dosya sistemi kurulumu yoktur.
- Sürüm yükseltmesi [[StaticAssets]] ve [[TemplViews]]'deki `src` referansıyla birlikte yapılmalıdır.
