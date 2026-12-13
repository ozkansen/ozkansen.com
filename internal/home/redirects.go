package home

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Redirect struct {
	ID        string
	FromPath  string
	ToPath    string
	CreatedAt time.Time
}

// CreateRedirect, eski yolu yeni yola bağlar ve zincirleri tek adıma düzleştirir.
func (s *Store) CreateRedirect(ctx context.Context, from, to string) error {
	from, err := cleanPath(from)
	if err != nil {
		return err
	}
	to, err = cleanPath(to)
	if err != nil {
		return err
	}
	if from == to {
		return nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("redirect transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `UPDATE redirects SET to_path = $1 WHERE to_path = $2`, to, from); err != nil {
		return fmt.Errorf("redirect zinciri: %w", err)
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO redirects (from_path, to_path) VALUES ($1, $2)
ON CONFLICT (from_path) DO UPDATE SET to_path = EXCLUDED.to_path`, from, to); err != nil {
		return fmt.Errorf("redirect yazma: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM redirects WHERE from_path = to_path`); err != nil {
		return fmt.Errorf("redirect self temizliği: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("redirect commit: %w", err)
	}
	return nil
}

func (s *Store) LookupRedirect(ctx context.Context, path string) (string, error) {
	var to string
	err := s.pool.QueryRow(ctx, `SELECT to_path FROM redirects WHERE from_path = $1`, path).Scan(&to)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("redirect sorgusu: %w", err)
	}
	return to, nil
}

func (s *Store) ListRedirects(ctx context.Context) ([]Redirect, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text, from_path, to_path, created_at FROM redirects ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("redirect listesi: %w", err)
	}
	defer rows.Close()

	items := make([]Redirect, 0, 8)
	for rows.Next() {
		var item Redirect
		if err := rows.Scan(&item.ID, &item.FromPath, &item.ToPath, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("redirect satırı: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("redirect satırları: %w", err)
	}
	return items, nil
}

func (s *Store) DeleteRedirect(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM redirects WHERE id = $1::uuid`, id)
	if err != nil {
		return fmt.Errorf("redirect silme: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func cleanPath(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !strings.HasPrefix(value, "/") || strings.Contains(value, "..") || strings.Contains(value, "://") {
		return "", fmt.Errorf("geçersiz yol")
	}
	return value, nil
}
