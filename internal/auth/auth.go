package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrUserNotFound, e-posta ile kullanıcı bulunamadığında döner.
var ErrUserNotFound = errors.New("kullanıcı bulunamadı")

// User, yönetici kullanıcısının oturum açmak için gereken alanlarıdır.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	Name         string
	SessionEpoch int
}

// Store, kullanıcı kayıtlarını PostgreSQL üzerinden yönetir.
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Store) Count(ctx context.Context) (int, error) {
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&count); err != nil {
		return 0, fmt.Errorf("users count: %w", err)
	}
	return count, nil
}

func (s *Store) FindByEmail(ctx context.Context, email string) (User, error) {
	return s.findOne(ctx, `
SELECT id::text, email, password_hash, name, session_epoch
FROM users WHERE email = $1`, NormalizeEmail(email))
}

func (s *Store) FindByID(ctx context.Context, id string) (User, error) {
	return s.findOne(ctx, `
SELECT id::text, email, password_hash, name, session_epoch
FROM users WHERE id = $1::uuid`, id)
}

func (s *Store) findOne(ctx context.Context, query string, arg string) (User, error) {
	var user User
	err := s.pool.QueryRow(ctx, query, arg).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.SessionEpoch,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("user sorgusu: %w", err)
	}
	return user, nil
}

func (s *Store) Create(ctx context.Context, email, password, name string) (User, error) {
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, err
	}

	var user User
	err = s.pool.QueryRow(ctx, `
INSERT INTO users (email, password_hash, name)
VALUES ($1, $2, $3)
RETURNING id::text, email, password_hash, name, session_epoch`,
		NormalizeEmail(email), hash, name,
	).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.SessionEpoch)
	if err != nil {
		return User{}, fmt.Errorf("user oluşturma: %w", err)
	}
	return user, nil
}

func (s *Store) UpdatePassword(ctx context.Context, id, passwordHash string) (int, error) {
	var epoch int
	err := s.pool.QueryRow(ctx, `
UPDATE users
SET password_hash = $2, session_epoch = session_epoch + 1, updated_at = now()
WHERE id = $1::uuid
RETURNING session_epoch`, id, passwordHash).Scan(&epoch)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrUserNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("şifre güncellemesi: %w", err)
	}
	return epoch, nil
}

func (s *Store) TouchLogin(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET last_login_at = now(), updated_at = now() WHERE id = $1::uuid`, id)
	if err != nil {
		return fmt.Errorf("last_login güncellemesi: %w", err)
	}
	return nil
}

func HashPassword(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func VerifyPassword(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, fmt.Errorf("şifre doğrulama: %w", err)
	}
	return match, nil
}

// Bootstrap, users tablosu boşsa ADMIN_EMAIL/ADMIN_PASSWORD ile ilk yöneticiyi
// oluşturur. Kullanıcı varsa hiçbir şey yapmaz.
func Bootstrap(ctx context.Context, store *Store, email, password string) (bool, error) {
	count, err := store.Count(ctx)
	if err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}
	email = NormalizeEmail(email)
	if email == "" || password == "" {
		return false, nil
	}
	if len(password) < 12 {
		return false, fmt.Errorf("ADMIN_PASSWORD en az 12 karakter olmalı")
	}
	if _, err := store.Create(ctx, email, password, "Yönetici"); err != nil {
		return false, err
	}
	return true, nil
}
