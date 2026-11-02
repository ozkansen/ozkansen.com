---
layer: repository
dependencies: [TemplViews, StaticAssets, WebServer, AssetServer, Linting]
last_updated: 2026-11-02
---

# DevTooling

**Özet:** Geliştirme ve derleme iş akışı `Makefile` ve `.air.toml` üzerinden yönetilir. `make dev` templ, Tailwind ve Air izleyicilerini paralel başlatır; `make build` templ üretimi + minified Tailwind + optimize Go binary'si (`dist/server`) ve statik varlıkları (`dist/static`) üretir. Air, `.templ` değişikliklerinde önce templ'i derleyip sonra Go binary'sini yeniden inşa ederek hot-reload sağlar.

**Kütüphaneler/Tool'lar:** GNU Make, `a-h/templ` CLI, Tailwind CSS CLI (`@tailwindcss/cli` v4), `air-verse/air`, `golangci-lint` v2, `gofumpt`, `gci`, `gofmt`. Node bağımlılıkları `package.json` + `package-lock.json` ile sabittir.

**Bağlantılar:** [[TemplViews]] · [[StaticAssets]] · [[AssetServer]] · [[WebServer]] · [[DockerDeployment]] · [[Linting]] · [[Index]]

**Dosyalar:**
- `Makefile`
- `.air.toml`
- `.golangci.yml`
- `Dockerfile` ([[DockerDeployment]])

## Geniş açıklama

### Geliştirme akışı

```mermaid
flowchart TD
    Dev["make dev (paralel -j3)"] --> T[templ generate --watch]
    Dev --> TW[npx tailwindcss --watch]
    Dev --> A[air]

    T -->|"_templ.go üretir"| GoBuild["templ generate && go build → tmp/main"]
    A -->|"değişim algıla (.go/.templ)"| GoBuild
    TW -->|"styles.css üretir"| Static["static/css/styles.css"]

    GoBuild --> Serve["tmp/main :8080"]
    Serve --> Logs["slog çıktısı (tint / JSON)"]
```

- **templ watcher:** `.templ` değişince `_templ.go` üretir ([[TemplViews]]).
- **Tailwind watcher:** `input.css` kaynağını tarayıp `styles.css` üretir ([[StaticAssets]]).
- **Air watcher:** `.go`/`.templ` değişiminde `templ generate && go build -o ./tmp/main ./cmd/web` çalıştırıp sunucuyu yeniden başlatır.

### Production build akışı (`make build`)

```mermaid
flowchart TD
    B["make build"] --> RM["rm -rf ./dist"]
    RM --> T["templ generate"]
    T --> TW["npx tailwindcss --minify<br/>input.css → styles.css"]
    TW --> GO["CGO_ENABLED=0 go build<br/>-ldflags='-s -w' -trimpath<br/>-o ./dist/server ./cmd/web"]
    GO --> CP["mkdir -p dist/static<br/>cp -r static/. dist/static/"]
    CP --> RM2["rm -f dist/static/css/input.css"]
    RM2 --> OUT["dist/server + dist/static"]
```

- **`CGO_ENABLED=0`:** Tamamen statik binary; [[DockerDeployment]] runtime imajında C kütüphanesi gerekmez.
- **`-ldflags="-s -w" -trimpath`:** Sembol tablosu ve DWARF atılır, dosya yolları kırpılır → küçük ve tekrarlanabilir binary.
- **`templ generate` ön koşulu:** Üretilen `_templ.go` dosyaları her zaman güncel kaynakla eşleşir.
- **`--minify` + `input.css` çıkarımı:** Dağıtım paketinde yalnızca minified CSS bulunur.
- **Not:** Makefile artık `GOEXPERIMENT` kullanmıyor; derleme standart Go 1.27 araç zinciriyle yapılır.

### Makefile hedefleri

| Hedef | Komut | Amaç |
|---|---|---|
| `install` | npm + `go install` | Geliştirme araçlarını kurar |
| `dev` | `make -j3 templ tailwind air` | Tüm izleyicileri paralel başlatır |
| `build` | templ + minified Tailwind + `go build` | `dist/server` + `dist/static` üretir |
| `fmt` | `gofmt -w .` + `templ fmt .` | Formatlar |
| `lint` | `golangci-lint run ./...` | Kural ihlali taraması ([[Linting]]) |
| `lint-fix` | fmt + `golangci-lint run --fix` | gofumpt/gci + otomatik düzeltmeler |

### Air yapılandırması (`.air.toml`)

- `cmd = "templ generate && go build -o ./tmp/main ./cmd/web"` → her derleme templ üretimiyle başlar.
- `exclude_dir`: `assets`, `tmp`, `vendor`, `node_modules`, `static` (statik değişiklikler hot-reload tetiklemez).
- `include_ext`: `go`, `templ`, `html`; `exclude_regex`: `.*_templ.go` (üretilen dosyalar yeniden derleme başlatmaz).
- `stop_on_error = true` → derleme hatasında izleyici durur.
- `clean_on_exit` ile çıkışta `tmp` temizlenir.

### Docker ile ilişki

[[DockerDeployment]] aynı pipeline'ı beş aşamada yeniden üretir: templ aracı, templ üretimi, Tailwind minified build, Go build ve minimal runtime. Yerelde `make build` ile üretilen `dist/` çıktısı ile Docker çıktısı aynı yapıyı (`server` + `static/`) izler. Docker build'i `npm install` ve `templ@latest` kullandığı için tam tekrarlanabilirlik açısından [[Improvements]] I9/I10 maddelerine bakın.

### Önemli noktalar

- Geliştirme binary'si `./tmp/main`, production binary'si `./dist/server` içindedir; ikisi de gitignore'dadır.
- Runtime JS bağımlılığı yoktur; [[StaticAssets]] yerel kopyalar kullanır.
- Proje Go 1.27 ile derlenir (`go.mod`); `templ` 0.3.1100, `chi` v5.5.0 ve `tint` v1.2.1 pinlidir.
- Lint hiyerarşisi `fmt → lint → lint-fix` şeklindedir; ayrıntı [[Linting]].
