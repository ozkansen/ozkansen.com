.PHONY: dev templ tailwind air build lint lint-fix fmt backup

install:
	npm install -D tailwindcss @tailwindcss/cli
	go install github.com/a-h/templ/cmd/templ@latest
	go install github.com/air-verse/air@latest

# Tüm izleyicileri aynı anda başlatır
dev:
	make -j3 templ tailwind air

# Templ dosyalarını izler ve otomatik derler
templ:
	templ generate --watch

# Tailwind CSS dosyasını izler ve derler
tailwind:
	npx tailwindcss -i ./static/css/input.css -o ./static/css/styles.css --watch

# Air ile Go sunucusunu canlı tutar
air:
	air

# Production için optimize edilmiş build alır
build:
	rm -rf ./dist
	templ generate
	npx tailwindcss -i ./static/css/input.css -o ./static/css/styles.css --minify
	CGO_ENABLED=0 go build -ldflags="-s -w" -trimpath -o ./dist/server ./cmd/web
	mkdir -p ./dist/static
	cp -r static/. ./dist/static/ && rm -f ./dist/static/css/input.css

# Go ve Templ dosyalarını formatlar (girintiler, boşluklar vb.)
fmt:
	gofmt -w .
	templ fmt .

# Kodda hata veya kural ihlali taraması yapar
lint:
	golangci-lint run ./...

# Önce formatlar, ardından golangci-lint ile otomatik düzeltilebilen hataları düzeltir
lint-fix: fmt
	golangci-lint run --fix ./...

# Çalışan compose servislerinden DB + uploads yedeği alır.
backup:
	mkdir -p backups
	ts=$$(date +%Y%m%d-%H%M%S); \
	docker compose exec -T db sh -c 'pg_dump -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"' | gzip > backups/db-$$ts.sql.gz; \
	docker compose exec -T app tar czf - -C /app/uploads . > backups/uploads-$$ts.tar.gz; \
	echo "backups/db-$$ts.sql.gz"; echo "backups/uploads-$$ts.tar.gz"