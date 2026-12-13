package main

import (
	"context"
	"encoding/json"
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
	heroRaw, err := json.Marshal(content.HeroLines)
	if err != nil {
		logger.Error("hero_lines serileştirilemedi", slog.String("error", err.Error()))
		os.Exit(1)
	}
	experienceRaw, err := json.Marshal(content.Experience)
	if err != nil {
		logger.Error("experience serileştirilemedi", slog.String("error", err.Error()))
		os.Exit(1)
	}
	socialsRaw, err := json.Marshal(content.Socials)
	if err != nil {
		logger.Error("socials serileştirilemedi", slog.String("error", err.Error()))
		os.Exit(1)
	}

	_, err = pool.Exec(ctx, `
INSERT INTO homepage (
    id, locale, name, seo_title, seo_description,
    folio_left, folio_right, continuation_folio_left, continuation_folio_right,
    hero_lines, standfirst, about, about_link_label,
    status_label, status_main, status_meta,
    experience, experience_note, experience_count,
    contact_note, email, socials,
    og_image_url, google_site_verification, bing_site_verification, about_page_md
) VALUES (
    1, 'tr', $1, $2, $3,
    $4, $5, $6, $7,
    $8::jsonb, $9, $10, $11,
    $12, $13, $14,
    $15::jsonb, $16, $17,
    $18, $19, $20::jsonb,
    $21, $22, $23, $24
)
ON CONFLICT (id) DO UPDATE SET
    name = EXCLUDED.name,
    seo_title = EXCLUDED.seo_title,
    seo_description = EXCLUDED.seo_description,
    folio_left = EXCLUDED.folio_left,
    folio_right = EXCLUDED.folio_right,
    continuation_folio_left = EXCLUDED.continuation_folio_left,
    continuation_folio_right = EXCLUDED.continuation_folio_right,
    hero_lines = EXCLUDED.hero_lines,
    standfirst = EXCLUDED.standfirst,
    about = EXCLUDED.about,
    about_link_label = EXCLUDED.about_link_label,
    status_label = EXCLUDED.status_label,
    status_main = EXCLUDED.status_main,
    status_meta = EXCLUDED.status_meta,
    experience = EXCLUDED.experience,
    experience_note = EXCLUDED.experience_note,
    experience_count = EXCLUDED.experience_count,
    contact_note = EXCLUDED.contact_note,
    email = EXCLUDED.email,
    socials = EXCLUDED.socials,
    og_image_url = EXCLUDED.og_image_url,
    google_site_verification = EXCLUDED.google_site_verification,
    bing_site_verification = EXCLUDED.bing_site_verification,
    about_page_md = EXCLUDED.about_page_md,
    updated_at = now()`,
		content.Name, content.SEOTitle, content.SEODescription,
		content.FolioLeft, content.FolioRight, content.ContinuationFolioLeft, content.ContinuationFolioRight,
		string(heroRaw), content.Standfirst, content.About, content.AboutLinkLabel,
		content.StatusLabel, content.StatusMain, content.StatusMeta,
		string(experienceRaw), content.ExperienceNote, content.ExperienceCount,
		content.ContactNote, content.Email, string(socialsRaw),
		content.OGImageURL, content.GoogleVerification, content.BingVerification, content.AboutPageMD,
	)
	if err != nil {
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
