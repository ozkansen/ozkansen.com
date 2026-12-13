package home

import (
	"context"
	"fmt"
	"time"
)

// SitemapItem, sitemap.xml içindeki tek URL'yi temsil eder.
type SitemapItem struct {
	Path    string
	LastMod time.Time
}

func (s *Store) RSSPosts(ctx context.Context, limit int) ([]PostDetail, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.pool.Query(ctx, `
SELECT slug, title, excerpt, published_at
FROM posts
WHERE status = 'published' AND published_at IS NOT NULL
ORDER BY published_at DESC
LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("rss yazıları: %w", err)
	}
	defer rows.Close()

	posts := make([]PostDetail, 0, limit)
	for rows.Next() {
		var post PostDetail
		if err := rows.Scan(&post.Slug, &post.Title, &post.Excerpt, &post.PublishedAt); err != nil {
			return nil, fmt.Errorf("rss yazı satırı: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rss yazı satırları: %w", err)
	}
	return posts, nil
}

func (s *Store) SitemapItems(ctx context.Context) ([]SitemapItem, error) {
	rows, err := s.pool.Query(ctx, `
SELECT '/projeler/' || slug, updated_at FROM projects WHERE published
UNION ALL
SELECT '/yazilar/' || slug, COALESCE(published_at, updated_at) FROM posts
WHERE status = 'published' AND published_at IS NOT NULL
ORDER BY 2 DESC`)
	if err != nil {
		return nil, fmt.Errorf("sitemap: %w", err)
	}
	defer rows.Close()

	items := make([]SitemapItem, 0, 16)
	for rows.Next() {
		var item SitemapItem
		if err := rows.Scan(&item.Path, &item.LastMod); err != nil {
			return nil, fmt.Errorf("sitemap satırı: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sitemap satırları: %w", err)
	}
	return items, nil
}
