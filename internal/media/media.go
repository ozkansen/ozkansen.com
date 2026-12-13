package media

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	_ "golang.org/x/image/webp"
	_ "image/gif"
)

const (
	MaxBytes   = 5 << 20
	maxWidth   = 8000
	maxHeight  = 8000
	maxNameLen = 200
)

var (
	ErrInUse  = errors.New("medya içerikte kullanılıyor")
	ErrTooBig = errors.New("dosya 5 MB sınırını aşıyor")
)

type Media struct {
	ID           string
	StoredName   string
	OriginalName string
	Mime         string
	SizeBytes    int64
	Width        int
	Height       int
	AltText      string
	CreatedAt    time.Time
}

type Store struct {
	pool *pgxpool.Pool
	dir  string
}

func NewStore(pool *pgxpool.Pool, dir string) (*Store, error) {
	if strings.TrimSpace(dir) == "" {
		dir = "./uploads"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("upload dizini: %w", err)
	}
	return &Store{pool: pool, dir: dir}, nil
}

func (s *Store) List(ctx context.Context) ([]Media, error) {
	rows, err := s.pool.Query(ctx, `
SELECT id::text, stored_name, original_name, mime, size_bytes, width, height, alt_text, created_at
FROM media ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("medya listesi: %w", err)
	}
	defer rows.Close()

	items := make([]Media, 0, 16)
	for rows.Next() {
		var item Media
		if err := rows.Scan(
			&item.ID, &item.StoredName, &item.OriginalName, &item.Mime,
			&item.SizeBytes, &item.Width, &item.Height, &item.AltText, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("medya satırı: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("medya satırları: %w", err)
	}
	return items, nil
}

// Save, doğrulanmış görseli diske yazar ve media kaydını oluşturur.
func (s *Store) Save(ctx context.Context, data []byte, originalName, altText, uploadedBy string) (Media, error) {
	if len(data) == 0 {
		return Media{}, fmt.Errorf("boş dosya")
	}
	if len(data) > MaxBytes {
		return Media{}, ErrTooBig
	}
	altText = strings.TrimSpace(altText)
	if altText == "" {
		return Media{}, fmt.Errorf("alt metin gerekli")
	}

	detected := http.DetectContentType(data)
	mimeType, ext, normalized, err := normalizeImage(data, detected)
	if err != nil {
		return Media{}, err
	}
	storedData := data
	if len(normalized) > 0 {
		storedData = normalized
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Media{}, fmt.Errorf("görsel çözümlenemedi")
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > maxWidth || config.Height > maxHeight {
		return Media{}, fmt.Errorf("görsel boyutları desteklenmiyor")
	}

	name, err := randomName(ext)
	if err != nil {
		return Media{}, err
	}
	if err := os.WriteFile(filepath.Join(s.dir, name), storedData, 0o644); err != nil {
		return Media{}, fmt.Errorf("dosya yazılamadı: %w", err)
	}

	var item Media
	err = s.pool.QueryRow(ctx, `
INSERT INTO media (stored_name, original_name, mime, size_bytes, width, height, alt_text, uploaded_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid)
RETURNING id::text, stored_name, original_name, mime, size_bytes, width, height, alt_text, created_at`,
		name, truncate(originalName, maxNameLen), mimeType, len(storedData),
		config.Width, config.Height, altText, uploadedBy,
	).Scan(
		&item.ID, &item.StoredName, &item.OriginalName, &item.Mime,
		&item.SizeBytes, &item.Width, &item.Height, &item.AltText, &item.CreatedAt,
	)
	if err != nil {
		_ = os.Remove(filepath.Join(s.dir, name))
		return Media{}, fmt.Errorf("medya kaydı: %w", err)
	}
	return item, nil
}

func (s *Store) Delete(ctx context.Context, id string) error {
	var storedName string
	err := s.pool.QueryRow(ctx, `SELECT stored_name FROM media WHERE id = $1::uuid`, id).Scan(&storedName)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgx.ErrNoRows
	}
	if err != nil {
		return fmt.Errorf("medya sorgusu: %w", err)
	}

	var references int
	err = s.pool.QueryRow(ctx, `
SELECT
    (SELECT count(*) FROM posts WHERE content_md LIKE '%' || $1 || '%') +
    (SELECT count(*) FROM projects WHERE content_md LIKE '%' || $1 || '%')`,
		storedName,
	).Scan(&references)
	if err != nil {
		return fmt.Errorf("medya referansları: %w", err)
	}
	if references > 0 {
		return ErrInUse
	}

	if _, err := s.pool.Exec(ctx, `DELETE FROM media WHERE id = $1::uuid`, id); err != nil {
		return fmt.Errorf("medya silme: %w", err)
	}
	_ = os.Remove(filepath.Join(s.dir, storedName))
	return nil
}

// ServeHTTP, /uploads/{ad} isteklerini güvenli biçimde sunar.
func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.URL.Path)
	if name == "." || name == "/" || name != strings.TrimPrefix(r.URL.Path, "/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, filepath.Join(s.dir, name))
}

func normalizeImage(data []byte, detected string) (mimeType, ext string, normalized []byte, err error) {
	switch detected {
	case "image/jpeg":
		img, _, decodeErr := image.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			return "", "", nil, fmt.Errorf("jpeg çözümlenemedi")
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); err != nil {
			return "", "", nil, fmt.Errorf("jpeg işlenemedi")
		}
		return "image/jpeg", ".jpg", buf.Bytes(), nil
	case "image/png":
		img, _, decodeErr := image.Decode(bytes.NewReader(data))
		if decodeErr != nil {
			return "", "", nil, fmt.Errorf("png çözümlenemedi")
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return "", "", nil, fmt.Errorf("png işlenemedi")
		}
		return "image/png", ".png", buf.Bytes(), nil
	case "image/gif":
		return "image/gif", ".gif", data, nil
	case "image/webp":
		return "image/webp", ".webp", data, nil
	default:
		return "", "", nil, fmt.Errorf("yalnızca JPEG, PNG, GIF veya WebP yüklenebilir")
	}
}

func randomName(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("dosya adı: %w", err)
	}
	return hex.EncodeToString(buf) + ext, nil
}

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	return value[:max]
}

// ReadUpload, multipart dosyayı sınırlı biçimde okur.
func ReadUpload(file io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(file, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("dosya okunamadı")
	}
	if len(data) > MaxBytes {
		return nil, ErrTooBig
	}
	return data, nil
}

// Markdown, medya için editöre yapıştırılacak Markdown referansını üretir.
func Markdown(item Media) string {
	alt := strings.ReplaceAll(item.AltText, "\\", "\\\\")
	alt = strings.ReplaceAll(alt, "]", "\\]")
	return "![" + alt + "](/uploads/" + item.StoredName + ")"
}

// HumanSize, arayüzde okunur dosya boyutu üretir.
func HumanSize(bytes int64) string {
	if bytes < 1024 {
		return strconv.FormatInt(bytes, 10) + " B"
	}
	return strconv.FormatInt(bytes/1024, 10) + " KB"
}
