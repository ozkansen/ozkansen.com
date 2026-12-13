package home

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ProjectRow, admin listesindeki proje satırıdır.
type ProjectRow struct {
	ID        string
	Slug      string
	Title     string
	Year      int
	Featured  bool
	SortOrder int
	Published bool
}

// PostRow, admin listesindeki yazı satırıdır.
type PostRow struct {
	ID          string
	Slug        string
	Title       string
	Status      string
	PublishedAt *time.Time
}

func (s *Store) ListProjects(ctx context.Context) ([]ProjectRow, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id::text, slug, title, COALESCE(year, 0), featured, sort_order, published
FROM projects
WHERE locale = 'tr'
ORDER BY sort_order ASC, year DESC NULLS LAST, title ASC`)
	if err != nil {
		return nil, fmt.Errorf("projeler listesi: %w", err)
	}
	defer rows.Close()

	projects := make([]ProjectRow, 0, 8)
	for rows.Next() {
		var project ProjectRow
		if err := rows.Scan(
			&project.ID,
			&project.Slug,
			&project.Title,
			&project.Year,
			&project.Featured,
			&project.SortOrder,
			&project.Published,
		); err != nil {
			return nil, fmt.Errorf("proje satırı: %w", err)
		}
		projects = append(projects, project)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("proje satırları: %w", err)
	}
	return projects, nil
}

func (s *Store) ListPosts(ctx context.Context) ([]PostRow, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id::text, slug, title, status, published_at
FROM posts
WHERE locale = 'tr'
ORDER BY published_at DESC NULLS LAST, created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("yazılar listesi: %w", err)
	}
	defer rows.Close()

	posts := make([]PostRow, 0, 8)
	for rows.Next() {
		var post PostRow
		if err := rows.Scan(&post.ID, &post.Slug, &post.Title, &post.Status, &post.PublishedAt); err != nil {
			return nil, fmt.Errorf("yazı satırı: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("yazı satırları: %w", err)
	}
	return posts, nil
}

func (s *Store) UpdateHomepage(ctx context.Context, h Home) error {
	heroRaw, err := json.Marshal(h.HeroLines)
	if err != nil {
		return fmt.Errorf("hero_lines: %w", err)
	}
	experienceRaw, err := json.Marshal(h.Experience)
	if err != nil {
		return fmt.Errorf("experience: %w", err)
	}
	socialsRaw, err := json.Marshal(h.Socials)
	if err != nil {
		return fmt.Errorf("socials: %w", err)
	}

	tag, err := s.pool.Exec(ctx, `
UPDATE homepage SET
    name = $1,
    seo_title = $2,
    seo_description = $3,
    folio_left = $4,
    folio_right = $5,
    continuation_folio_left = $6,
    continuation_folio_right = $7,
    hero_lines = $8::jsonb,
    standfirst = $9,
    about = $10,
    about_link_label = $11,
    status_label = $12,
    status_main = $13,
    status_meta = $14,
    experience = $15::jsonb,
    experience_note = $16,
    experience_count = $17,
    contact_note = $18,
    email = $19,
    socials = $20::jsonb,
    og_image_url = $21,
    google_site_verification = $22,
    bing_site_verification = $23,
    about_page_md = $24,
    updated_at = now()
WHERE locale = 'tr'`,
		h.Name,
		h.SEOTitle,
		h.SEODescription,
		h.FolioLeft,
		h.FolioRight,
		h.ContinuationFolioLeft,
		h.ContinuationFolioRight,
		string(heroRaw),
		h.Standfirst,
		h.About,
		h.AboutLinkLabel,
		h.StatusLabel,
		h.StatusMain,
		h.StatusMeta,
		string(experienceRaw),
		h.ExperienceNote,
		h.ExperienceCount,
		h.ContactNote,
		h.Email,
		string(socialsRaw),
		h.OGImageURL,
		h.GoogleVerification,
		h.BingVerification,
		h.AboutPageMD,
	)
	if err != nil {
		return fmt.Errorf("homepage güncellemesi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) UpdateProjectFlags(ctx context.Context, id string, featured bool, sortOrder int, published bool) error {
	tag, err := s.pool.Exec(ctx, `
UPDATE projects
SET featured = $2, sort_order = $3, published = $4, updated_at = now()
WHERE id = $1::uuid`,
		id, featured, sortOrder, published,
	)
	if err != nil {
		return fmt.Errorf("proje güncellemesi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("proje bulunamadı")
	}
	return nil
}

func (s *Store) UpdatePostStatus(ctx context.Context, id, status string) error {
	if status != "draft" && status != "published" {
		return fmt.Errorf("geçersiz yazı durumu: %q", status)
	}
	tag, err := s.pool.Exec(ctx, `
UPDATE posts
SET status = $2,
    published_at = CASE WHEN $2 = 'published' AND published_at IS NULL THEN now() ELSE published_at END,
    updated_at = now()
WHERE id = $1::uuid`,
		id, status,
	)
	if err != nil {
		return fmt.Errorf("yazı durumu güncellemesi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("yazı bulunamadı")
	}
	return nil
}
