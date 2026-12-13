package home

import (
	"context"
	"fmt"
)

// PublishedPosts, yayınlanan yazıları sayfalı olarak döndürür.
func (s *Store) PublishedPosts(ctx context.Context, limit, offset int) ([]PostDetail, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `
SELECT count(*) FROM posts
WHERE status = 'published' AND published_at IS NOT NULL AND locale = 'tr'`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("yazı sayısı: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
SELECT slug, title, excerpt, published_at, reading_minutes
FROM posts
WHERE status = 'published' AND published_at IS NOT NULL AND locale = 'tr'
ORDER BY published_at DESC
LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("yazı listesi: %w", err)
	}
	defer rows.Close()

	posts := make([]PostDetail, 0, limit)
	for rows.Next() {
		var post PostDetail
		if err := rows.Scan(&post.Slug, &post.Title, &post.Excerpt, &post.PublishedAt, &post.ReadingMinutes); err != nil {
			return nil, 0, fmt.Errorf("yazı satırı: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("yazı satırları: %w", err)
	}
	return posts, total, nil
}

// PublishedProjects, yayınlanan projeleri sayfalı olarak döndürür.
func (s *Store) PublishedProjects(ctx context.Context, limit, offset int) ([]Project, int, error) {
	var total int
	if err := s.pool.QueryRow(ctx, `
SELECT count(*) FROM projects
WHERE published AND locale = 'tr'`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("proje sayısı: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
SELECT id::text, slug, title, summary, sector, role, COALESCE(year, 0), stack, sort_order, featured, published
FROM projects
WHERE published AND locale = 'tr'
ORDER BY featured DESC, sort_order ASC, year DESC NULLS LAST, title ASC
LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("proje listesi: %w", err)
	}
	defer rows.Close()

	projects := make([]Project, 0, limit)
	for rows.Next() {
		var project Project
		if err := rows.Scan(
			&project.ID, &project.Slug, &project.Title, &project.Summary,
			&project.Sector, &project.Role, &project.Year, &project.Stack,
			&project.SortOrder, &project.Featured, &project.Published,
		); err != nil {
			return nil, 0, fmt.Errorf("proje satırı: %w", err)
		}
		projects = append(projects, project)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("proje satırları: %w", err)
	}
	return projects, total, nil
}
