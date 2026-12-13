package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"ozkansen.com/internal/config"
	"ozkansen.com/internal/db"
	"ozkansen.com/internal/home"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Konfigürasyon okunamadı", slog.String("error", err.Error()))
		os.Exit(1)
	}
	if cfg.DatabaseURL == "" {
		logger.Error("DATABASE_URL gerekli; örnek: postgres://ozkansen:ozkansen@localhost:5432/ozkansen?sslmode=disable")
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.Migrate(ctx, cfg.DatabaseURL); err != nil {
		logger.Error("Migration uygulanamadı", slog.String("error", err.Error()))
		os.Exit(1)
	}

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("Veritabanına bağlanılamadı", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	content := home.Sample()
	if err := home.SeedHomepage(ctx, pool); err != nil {
		logger.Error("homepage seed edilemedi", slog.String("error", err.Error()))
		os.Exit(1)
	}

	for _, work := range content.Works {
		_, err := pool.Exec(ctx, `
INSERT INTO projects (slug, title, summary, content_md, sector, role, year, stack, sort_order, featured, published)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, true, true)
ON CONFLICT (locale, slug) DO UPDATE SET
    title = EXCLUDED.title,
    summary = EXCLUDED.summary,
    content_md = EXCLUDED.content_md,
    sector = EXCLUDED.sector,
    role = EXCLUDED.role,
    year = EXCLUDED.year,
    stack = EXCLUDED.stack,
    sort_order = EXCLUDED.sort_order,
    featured = EXCLUDED.featured,
    published = true,
    updated_at = now()`,
			work.Slug, work.Title, work.Summary, work.ContentMD, work.Sector, work.Role,
			work.Year, work.Stack, work.SortOrder,
		)
		if err != nil {
			logger.Error("proje seed edilemedi", slog.String("slug", work.Slug), slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	for _, post := range content.Posts {
		_, err := pool.Exec(ctx, `
INSERT INTO posts (slug, title, excerpt, content_md, status, published_at, reading_minutes)
VALUES ($1, $2, $3, $4, 'published', $5, $6)
ON CONFLICT (locale, slug) DO UPDATE SET
    title = EXCLUDED.title,
    excerpt = EXCLUDED.excerpt,
    content_md = EXCLUDED.content_md,
    status = 'published',
    published_at = EXCLUDED.published_at,
    reading_minutes = EXCLUDED.reading_minutes,
    updated_at = now()`,
			post.Slug, post.Title, post.Excerpt, post.ContentMD, post.PublishedAt, post.ReadingMinutes,
		)
		if err != nil {
			logger.Error("yazı seed edilemedi", slog.String("slug", post.Slug), slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	logger.Info("Seed tamamlandı",
		slog.Int("projects", len(content.Works)),
		slog.Int("posts", len(content.Posts)),
	)
}
