---
layer: repository
dependencies: [DevTooling, TemplViews, StaticAssets, WebServer, AssetServer]
security_risk: [unpinned-build-tool]
tech_debt: [npm-install-instead-of-npm-ci, templ-at-latest, no-healthcheck, missing-dockerignore]
last_updated: 2026-11-02
---

# DockerDeployment

**Özet:** `Dockerfile`, uygulamayı beş aşamalı (templ aracı, templ üretimi, Tailwind derlemesi, Go build, minimal runtime) bir multi-stage build ile paketler. Runtime imajı `debian:trixie-slim` üzerinde yalnızca derlenmiş `server` binary'sini ve `static/` çıktısını taşır; `APP_ENV=production` ve `STATIC_DIR=/app/static` açıkça verilir. Süreç `1000:1000` kullanıcısıyla çalışır ve `8080` portunu dinler.

**Kütüphaneler/Tool'lar:** Docker BuildKit, `golang:1.27.3-trixie`, `node:24-trixie`, `debian:trixie-slim`, `a-h/templ` CLI, Tailwind CLI.

**Bağlantılar:** [[DevTooling]] · [[TemplViews]] · [[StaticAssets]] · [[WebServer]] · [[AssetServer]] · [[Index]]

**Dosyalar:**
- `Dockerfile`
- `.dockerignore` (yok — build context tüm repoyu taşır)

## Geniş açıklama

### Aşamalar

```mermaid
flowchart TD
    subgraph S0["tools-templ"]
        T0["go install templ@latest"]
    end
    subgraph S1["stage-1 (golang)"]
        T1["COPY . ."] --> G1["templ generate"]
    end
    subgraph S2["stage-2 (node)"]
        N1["npm install"] --> TW["tailwindcss --minify<br/>input.css → styles.css"]
    end
    subgraph S3["stage-3 (golang)"]
        G3["go mod download"] --> B3["go build -w -s -trimpath<br/>→ dist/server"]
        B3 --> C3["cp -r static dist/static<br/>rm input.css"]
    end
    subgraph S4["runtime (debian-slim)"]
        R4["ca-certificates + tzdata"] --> CP["server + static"]
        CP --> ENV["APP_ENV=production<br/>STATIC_DIR=/app/static<br/>USER 1000:1000"]
        ENV --> CMD["./server :8080"]
    end

    S0 --> S1 --> S2 --> S3 --> S4
```

| Aşama | Taban | İş | Çıktı |
|---|---|---|---|
| `tools-templ` | `golang:1.27.3-trixie` | `templ` CLI derlemesi, BuildKit cache mount'ları | `/go/bin/templ` |
| `stage-1` | `golang:1.27.3-trixie` | Tüm kaynak + `templ generate` | `_templ.go` üretilmiş ağaç |
| `stage-2` | `node:24-trixie` | `npm install`, Tailwind minified build | `static/css/styles.css` |
| `stage-3` | `golang:1.27.3-trixie` | `go mod download`, statik binary, statik varlık kopyası | `dist/server`, `dist/static` |
| runtime | `debian:trixie-slim` | CA sertifikaları + `tzdata`, non-root kullanıcı | Yalın çalışma imajı |

### Runtime sözleşmesi

- **`ENV APP_ENV=production`** → [[AppLogger]] JSON handler + `Info` seviyesi seçer.
- **`ENV STATIC_DIR=/app/static`** → [[AssetServer]] kökü açıkça verilir; çalışma dizinine bağımlılık kırılır. Varsayılan `./static` ile aynı yere denk gelir, ancak davranış artık ortam değişkeniyle sabitlenmiştir.
- **`USER 1000:1000`** → root olmayan süreç; konteyner kaçışının etkisini sınırlar.
- **`EXPOSE 8080`** → [[WebServer]] sabit `:8080` adresiyle eşleşir.
- Graceful shutdown [[WebServer]]'daki `signal.NotifyContext` + `Shutdown` ile Docker `SIGTERM` akışına bağlanır; 10 saniyelik `shutdownTimeout`, varsayılan `SIGTERM → SIGKILL` süresinden küçüktür.
- `tzdata` kurulumu, loglardaki saat diliminin konteyner içinde de doğru çözülmesini sağlar.

### Bulgular / iyileştirme adayları

| ID | Seviye | Konu |
|---|---|---|
| I9 | [LOW] | `templ@latest` pinlenmemiş; build tekrarlanabilirliği go.mod dışındaki araca bağlı |
| I10 | [LOW] | `npm install` yerine `npm ci` kullanılmalı (lockfile deterministik kurulum) |
| I11 | [LOW] | `HEALTHCHECK` yok; orchestrator hazır olma durumunu bilemez |
| I12 | [LOW] | `.dockerignore` yok; `node_modules`, `dist`, `.git` build context'e giriyor |

Bu maddeler [[Improvements]] backlog'una işlenmiştir. Build adımlarında `--mount=type=cache` kullanımı katman cache'ini hızlandırır; ancak `go.sum` doğrulaması `go mod download` ile korunur.

### Önemli noktalar

- `templ generate` **hem** stage-1'de hem yerelde [[DevTooling]] `make build` içinde çalışır; üretilen `_templ.go` dosyaları kaynakla senkron kalmalıdır.
- Build çıktısı `-w -s -trimpath` ile sembol/DWARF bilgisinden arındırılır; yığın izlerinde dosya yolları kırpılır.
- Runtime imajında Go toolchain, Node ve kaynak kod yoktur; saldırı yüzeyi yalnızca binary + statik dosyalardır.
- `static/css/input.css` runtime imajına kopyalanmaz; yalnızca derlenmiş `styles.css` dağıtılır.
