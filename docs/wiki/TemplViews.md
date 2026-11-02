---
layer: delivery
dependencies: [StaticAssets, HTTPUtil]
security_risk: []
tech_debt: []
last_updated: 2026-11-02
---

# TemplViews

**Özet:** `internal/views` paketi, templ ile yazılmış sunucu taraflı view katmanıdır. `layout.Base` ortak HTML iskeletini (head, header/nav, main, footer) sağlar; `pages.Home` anasayfa içeriğini, `pages.NotFound` ise markalı 404 sayfasını üretir. Home, istemci etkileşimi için Alpine.js (`x-data`) ve HTMX (`hx-get`) örneklerini barındırır.

**Kütüphaneler:** `github.com/a-h/templ` v0.3.1100 (type-safe HTML template engine), Tailwind CSS utility sınıfları.

**Bağlantılar:** [[WebServer]] · [[StaticAssets]] · [[SecureHeaders]] · [[HTTPUtil]] · [[Index]]

**Dosyalar:**
- `internal/views/layout/base.templ` (+ üretilen `base_templ.go`)
- `internal/views/pages/home.templ` (+ üretilen `home_templ.go`)
- `internal/views/pages/notfound.templ` (+ üretilen `notfound_templ.go`)

## Geniş açıklama

View katmanı iki pakete ayrılmıştır: `layout` (ortak iskelet) ve `pages` (sayfa içerikleri). `.templ` dosyaları kaynaktır; `.templ.go` dosyaları `templ generate` ile üretilir ve **elle düzenlenmemelidir** ([[DevTooling]]).

### Component hiyerarşisi

```mermaid
flowchart TD
    R1["GET /"] --> Home[pages.Home]
    R2["bilinmeyen yol"] --> NF[pages.NotFound]

    Home -->|"@layout.Base"| Base[layout.Base]
    NF -->|"@layout.Base"| Base

    Base --> Head["head: meta, title, styles.css<br/>htmx_4.0.1 + hx-alpine-compat + alpinejs_3.17.5"]
    Base --> Header["header: Personal Space + nav (Anasayfa)"]
    Base --> Main["main: children slot"]
    Base --> Footer["footer: © 2026"]

    Home --> Hero["Hero: isim + tanıtım"]
    Home --> AlpineCard["Alpine kartı: x-data open toggle"]
    Home --> HtmxCard["HTMX kartı: hx-get /api/status"]
    HtmxCard --> API["/api/status → HTTPUtil.WriteHTML"]
```

### layout.Base

- `Base(title string)` tek parametre alır ve `<title>` etiketini besler.
- İçeriği `<main>` içindeki `children...` slot'una basar; sayfalar ortak iskeleti yeniden yazmaz.
- Header'da yalnızca `/` (Anasayfa) bağlantısı vardır; eski `/projects` bağlantısı kaldırılmıştır (route'u da yoktu).
- Statik bağımlılıklar üçü de `defer` ile yüklenir; belge sırası `htmx → hx-alpine-compat → Alpine` olarak korunur ([[StaticAssets]]).
- Dil `lang="tr"`, içerik tamamen Türkçe; footer sabittir.

### pages.Home

- `Home(name string)` hero bölümünde gösterilen adı alır; [[WebServer]] `"Özkan"` sabitiyle çağırır.
- **Alpine.js örneği:** `x-data="{ open: false }"` tarayıcı içi durum; `@click` toggle, `x-show` + `x-transition` görünürlük. Sunucuya istek gitmez. `x-show` elemanında `x-cloak` vardır ve buton metni Alpine gelmeden önce fallback olarak "Detay Göster" gösterir; böylece deferred Alpine yüklenirken içerik flash'ı oluşmaz ([[StaticAssets]]'teki `[x-cloak]` kuralı).
- **HTMX örneği:** `hx-get="/api/status"`, `hx-target="#status-box"`, `hx-swap="outerHTML"` ile yalnızca fragment çekilir; tam sayfa yenilenmez. Fragment sabit olduğu için XSS yüzeyi yoktur ([[HTTPUtil]]).
- Alpine değerlendirmesi `new Function()` kullandığı için CSP'de `'unsafe-eval'` gerekir ([[SecureHeaders]]).

### pages.NotFound

- `NotFound()` aynı `layout.Base` iskeletini kullanır; 404 görselini ve "Anasayfaya Dön" bağlantısını sunar.
- [[WebServer]] bu component'i `templ.Handler(pages.NotFound(), templ.WithStatus(http.StatusNotFound))` ile bağlar; görsel iyileştirme HTTP semantiğini değiştirmez.
- Önceki chi varsayılanı düz metin `404 page not found` idi; bu sayfa onun yerini alır.

### Önemli noktalar

- Tailwind sınıfları doğrudan template içinde yazılır; derlemede `input.css` `@source` taraması bunları yakalar ([[StaticAssets]]).
- Yeni sayfa eklenirken `@layout.Base(...)` closure deseni izlenir ve route [[WebServer]]'a eklenir.
- Templ'in otomatik escape'i sayesinde dinamik metinler XSS'e karşı korunur; yine de `templ.Raw` kullanımından kaçınılmalıdır.
- Sayfa başlığı her route'ta ayrı verilir (`"Anasayfa | " + name`, `"Sayfa Bulunamadı"`).
