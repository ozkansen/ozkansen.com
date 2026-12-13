package home

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// IsUniqueViolation, PostgreSQL unique kısıt ihlalini ayırt eder.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (s *Store) ProjectByID(ctx context.Context, id string) (Project, error) {
	return s.projectOne(ctx, `
SELECT id::text, slug, title, summary, content_md, sector, role, COALESCE(year, 0), stack, sort_order, featured, published
FROM projects WHERE id = $1::uuid`, id)
}

func (s *Store) ProjectBySlug(ctx context.Context, slug string) (Project, error) {
	return s.projectOne(ctx, `
SELECT id::text, slug, title, summary, content_md, sector, role, COALESCE(year, 0), stack, sort_order, featured, published
FROM projects WHERE slug = $1 AND published AND locale = 'tr'`, slug)
}

func (s *Store) projectOne(ctx context.Context, query, arg string) (Project, error) {
	var project Project
	err := s.pool.QueryRow(ctx, query, arg).Scan(
		&project.ID,
		&project.Slug,
		&project.Title,
		&project.Summary,
		&project.ContentMD,
		&project.Sector,
		&project.Role,
		&project.Year,
		&project.Stack,
		&project.SortOrder,
		&project.Featured,
		&project.Published,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Project{}, ErrNotFound
	}
	if err != nil {
		return Project{}, fmt.Errorf("proje sorgusu: %w", err)
	}
	return project, nil
}

func (s *Store) CreateProject(ctx context.Context, project Project) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
INSERT INTO projects (slug, title, summary, content_md, sector, role, year, stack, sort_order, featured, published)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING id::text`,
		project.Slug, project.Title, project.Summary, project.ContentMD, project.Sector, project.Role,
		project.Year, project.Stack, project.SortOrder, project.Featured, project.Published,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("proje oluşturma: %w", err)
	}
	return id, nil
}

func (s *Store) UpdateProject(ctx context.Context, project Project) error {
	tag, err := s.pool.Exec(ctx, `
UPDATE projects SET
    slug = $2, title = $3, summary = $4, content_md = $5,
    sector = $6, role = $7, year = $8, stack = $9,
    sort_order = $10, featured = $11, published = $12, updated_at = now()
WHERE id = $1::uuid`,
		project.ID, project.Slug, project.Title, project.Summary, project.ContentMD,
		project.Sector, project.Role, project.Year, project.Stack,
		project.SortOrder, project.Featured, project.Published,
	)
	if err != nil {
		return fmt.Errorf("proje güncellemesi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteProject(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1::uuid`, id)
	if err != nil {
		return fmt.Errorf("proje silme: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) PostByID(ctx context.Context, id string) (PostDetail, error) {
	return s.postOne(ctx, `
SELECT id::text, slug, title, excerpt, content_md, status, published_at, reading_minutes
FROM posts WHERE id = $1::uuid`, id)
}

func (s *Store) PostBySlug(ctx context.Context, slug string) (PostDetail, error) {
	return s.postOne(ctx, `
SELECT id::text, slug, title, excerpt, content_md, status, published_at, reading_minutes
FROM posts WHERE slug = $1 AND status = 'published' AND published_at IS NOT NULL AND locale = 'tr'`, slug)
}

func (s *Store) postOne(ctx context.Context, query, arg string) (PostDetail, error) {
	var post PostDetail
	err := s.pool.QueryRow(ctx, query, arg).Scan(
		&post.ID, &post.Slug, &post.Title, &post.Excerpt, &post.ContentMD,
		&post.Status, &post.PublishedAt, &post.ReadingMinutes,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return PostDetail{}, ErrNotFound
	}
	if err != nil {
		return PostDetail{}, fmt.Errorf("yazı sorgusu: %w", err)
	}
	return post, nil
}

func (s *Store) CreatePost(ctx context.Context, post PostDetail) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx, `
INSERT INTO posts (slug, title, excerpt, content_md, status, published_at, reading_minutes)
VALUES ($1, $2, $3, $4, $5, CASE WHEN $5 = 'published' THEN COALESCE($6, now()) ELSE NULL END, $7)
RETURNING id::text`,
		post.Slug, post.Title, post.Excerpt, post.ContentMD, post.Status, post.PublishedAt, post.ReadingMinutes,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("yazı oluşturma: %w", err)
	}
	return id, nil
}

func (s *Store) UpdatePost(ctx context.Context, post PostDetail) error {
	tag, err := s.pool.Exec(ctx, `
UPDATE posts SET
    slug = $2, title = $3, excerpt = $4, content_md = $5,
    status = $6,
    published_at = CASE WHEN $6 = 'published' THEN COALESCE($7, published_at, now()) ELSE NULL END,
    reading_minutes = $8, updated_at = now()
WHERE id = $1::uuid`,
		post.ID, post.Slug, post.Title, post.Excerpt, post.ContentMD,
		post.Status, post.PublishedAt, post.ReadingMinutes,
	)
	if err != nil {
		return fmt.Errorf("yazı güncellemesi: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeletePost(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM posts WHERE id = $1::uuid`, id)
	if err != nil {
		return fmt.Errorf("yazı silme: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// EnsurePublishedAt, yayınlanan bir yazı için boş tarihi şimdiyle doldurur.
func EnsurePublishedAt(status string, publishedAt *time.Time) *time.Time {
	if status == "published" && publishedAt == nil {
		now := time.Now()
		return &now
	}
	return publishedAt
}
