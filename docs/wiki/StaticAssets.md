---
layer: delivery
dependencies: [TemplViews, DevTooling]
security_risk: []
tech_debt: []
last_updated: 2026-11-02
---

# StaticAssets

**Özet:** `static/` dizini tarayıcıya gönderilen varlıkları barındırır: Tailwind v4 ile derlenen stil dosyası ve sürüm numaralı, yerel HTMX/Alpine.js kopyaları. CSS, `input.css` içindeki `@source` direktifleriyle `.templ` ve `.go` dosyalarını tarayarak yalnızca kullanılan sınıfları üretir. Varlıkların HTTP üzerinden sunumu ve cache politikası [[AssetServer]] paketindedir.

**Kütüphaneler:** Tailwind CSS v4 (`@tailwindcss/cli`), HTMX 4.0.1, Alpine.js 3.17.5, `hx-alpine-compat` 4.0.1.

**Bağlantılar:** [[TemplViews]] · [[AssetServer]] · [[WebServer]] · [[DevTooling]] · [[DockerDeployment]] · [[Index]]

**Dosyalar:**
- `static/css/input.css` — Tailwind girişi ve `@source` tarama direktifleri
- `static/css/styles.css` — üretilen (minified) çıktı
- `static/js/htmx_4.0.1.min.js` — HTMX 4.0.1 minified kopyası
- `static/js/hx-alpine-compat_4.0.1.min.js` — HTMX ↔ Alpine uyumluluk katmanı
- `static/js/alpinejs_3.17.5.min.js` — Alpine.js 3.17.5 minified kopyası

## Geniş açıklama

### CSS akışı (Tailwind v4)

```mermaid
flowchart LR
    Input["static/css/input.css<br/>@import 'tailwindcss'"] --> CLI["npx tailwindcss"]
    Src1["**/*.templ"] --> CLI
    Src2["**/*.go"] --> CLI
    CLI --> Out["static/css/styles.css<br/>(dev: normal, prod: --minify)"]
    Out --> Base["layout.Base <link rel='stylesheet'>"]
    Base --> Browser[Tarayıcı]
```

- `@source "../../**/*.templ"` ve `@source "../../**/*.go"` direktifleri, proje kökündeki template ve Go dosyalarını tarar; kullanılmayan utility sınıfları çıktıya girmez.
- `[x-cloak] { display: none !important; }` kuralı `input.css` içinde tanımlıdır; deferred Alpine yüklenirken `x-show`/`x-if` içeriklerinin ilk boyamada görünmesini engeller.
- `styles.css` **üretilmiş** dosyadır; elle düzenlenmez. `make build` `--minify` ile üretir ([[DevTooling]]).
- Çıktı başlığı `tailwindcss v4.3.3` damgası taşır.

### JS varlıkları

| Dosya | Görev | Yükleme |
|---|---|---|
| `htmx_4.0.1.min.js` | `hx-get`/`hx-target`/`hx-swap` davranışları | `defer` |
| `hx-alpine-compat_4.0.1.min.js` | HTMX ve Alpine'in aynı DOM üzerinde çakışmadan çalışması | `defer` |
| `alpinejs_3.17.5.min.js` | `x-data`, `@click`, `x-show` direktifleri | `defer` |

- Tümü CDN'den indirilmiş **yerel** kopyalardır; runtime'da harici ağ çağrısı yoktur (offline geliştirme + supply-chain yüzeyi minimal).
- Üç script de `defer` ile yüklenir; `defer` belge sırasını koruduğu için bağımlılık sırası `htmx → compat → Alpine` olarak kalır. Compat açılışta `htmx.registerExtension` çağırdığından htmx'ten sonra, Alpine ise resmî kural gereği compat'tan sonra gelmelidir.
- **Sürüm yükseltmesi:** Yeni sürüm yeni dosya adıyla eklenir, eski dosya silinir ve `base.templ` içindeki `src` güncellenir. Cache-busting dosya adından gelir; bu yüzden `js/` altındaki dosyalar [[AssetServer]] tarafından 1 yıl `immutable` cache'lenir.

### Servis ve cache

[[WebServer]] `/static/*` yolunu [[AssetServer]]'a bağlar. Eski `http.FileServer(http.Dir("./static"))` yaklaşımının aksine:

- Dizin listeleme kapalıdır (`/static/js/` → 404, içerik sızmaz).
- Sürümlü JS `immutable`, sürümsüz CSS `must-revalidate` cache'lenir.
- Hata yanıtları cache'lenmez.
- Kök `STATIC_DIR` ile verilebilir; varsayılan `./static`'tir.

### Önemli noktalar

- Sınıf eklemek için `.templ` dosyasına Tailwind utility yazmak yeterlidir; `@source` taraması otomatiktir.
- Tailwind CLI sürümü `package.json` + `package-lock.json` ile sabittir ([[DevTooling]]).
- `static/` `.air.toml` içinde `exclude_dir` listesindedir; statik değişiklikler hot-reload tetiklemez.
- Production build'de `static/` içeriği `dist/static` altına kopyalanır ve `input.css` çıkarılır; [[DockerDeployment]] runtime imajına yalnızca derlenmiş çıktı girer.
- Yeni bir JS dosyası eklenirse adında sürüm numarası bulunmalıdır; aksi halde [[AssetServer]]'ın yol öneki cache kuralı nedeniyle yanlışlıkla `immutable` cache'lenir.
