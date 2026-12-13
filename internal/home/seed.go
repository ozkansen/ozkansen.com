package home

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const homepageInsert = `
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
)`

const homepageUpsert = homepageInsert + `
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
    updated_at = now()`

const homepageInsertIfMissing = homepageInsert + `
ON CONFLICT (id) DO NOTHING`

// SeedHomepage, örnek ana sayfa içeriğini yazar; var olan kaydı günceller.
func SeedHomepage(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := execHomepage(ctx, pool, homepageUpsert)
	return err
}

// EnsureHomepage, ana sayfa kaydı yoksa örnek içerikle oluşturur.
// Yeni kurulumda uygulamanın boş veritabanıyla açılabilmesi için kullanılır.
func EnsureHomepage(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	tag, err := execHomepage(ctx, pool, homepageInsertIfMissing)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func execHomepage(ctx context.Context, pool *pgxpool.Pool, query string) (pgconn.CommandTag, error) {
	content := Sample()
	heroRaw, err := json.Marshal(content.HeroLines)
	if err != nil {
		return pgconn.CommandTag{}, fmt.Errorf("hero_lines serileştirilemedi: %w", err)
	}
	experienceRaw, err := json.Marshal(content.Experience)
	if err != nil {
		return pgconn.CommandTag{}, fmt.Errorf("experience serileştirilemedi: %w", err)
	}
	socialsRaw, err := json.Marshal(content.Socials)
	if err != nil {
		return pgconn.CommandTag{}, fmt.Errorf("socials serileştirilemedi: %w", err)
	}

	tag, err := pool.Exec(ctx, query,
		content.Name, content.SEOTitle, content.SEODescription,
		content.FolioLeft, content.FolioRight, content.ContinuationFolioLeft, content.ContinuationFolioRight,
		string(heroRaw), content.Standfirst, content.About, content.AboutLinkLabel,
		content.StatusLabel, content.StatusMain, content.StatusMeta,
		string(experienceRaw), content.ExperienceNote, content.ExperienceCount,
		content.ContactNote, content.Email, string(socialsRaw),
		content.OGImageURL, content.GoogleVerification, content.BingVerification, content.AboutPageMD,
	)
	if err != nil {
		return pgconn.CommandTag{}, fmt.Errorf("homepage yazılamadı: %w", err)
	}
	return tag, nil
}
