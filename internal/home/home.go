package home

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound, homepage singleton satırı yoksa döner.
var ErrNotFound = errors.New("homepage bulunamadı")

// HeroLine, kapaktaki büyük başlığın tek satırıdır.
type HeroLine struct {
	Text     string `json:"text"`
	Emphasis string `json:"emphasis,omitempty"`
}

// Work, ana sayfada gösterilen proje özetidir.
type Work struct {
	Slug      string
	Title     string
	Summary   string
	ContentMD string
	Sector    string
	Role      string
	Year      int
	Stack     []string
	SortOrder int
	Featured  bool
}

// Post, ana sayfada gösterilen yazı özetidir.
type Post struct {
	Slug           string
	Title          string
	Excerpt        string
	ContentMD      string
	PublishedAt    time.Time
	ReadingMinutes int
}

// Project, panelde ve detay sayfasında kullanılan tam proje kaydıdır.
type Project struct {
	ID        string
	Slug      string
	Title     string
	Summary   string
	ContentMD string
	Sector    string
	Role      string
	Year      int
	Stack     []string
	SortOrder int
	Featured  bool
	Published bool
}

// PostDetail, panelde ve detay sayfasında kullanılan tam yazı kaydıdır.
type PostDetail struct {
	ID             string
	Slug           string
	Title          string
	Excerpt        string
	ContentMD      string
	Status         string
	PublishedAt    *time.Time
	ReadingMinutes int
}

// Experience, şirket adı vermeden deneyim satırıdır.
type Experience struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Social, iletişim bloğundaki bağlantıdır.
type Social struct {
	Label    string `json:"label"`
	Href     string `json:"href"`
	External bool   `json:"external,omitempty"`
}

// Home, ana sayfanın içerik katmanı modelidir. Görsel katman (pages.HomeView)
// bu modelden türetilir; DB şeması değişse bile templ sözleşmesi korunur.
type Home struct {
	Name                   string
	SEOTitle               string
	SEODescription         string
	FolioLeft              string
	FolioRight             string
	ContinuationFolioLeft  string
	ContinuationFolioRight string
	HeroLines              []HeroLine
	Standfirst             string
	About                  string
	AboutLinkLabel         string
	StatusLabel            string
	StatusMain             string
	StatusMeta             string
	Experience             []Experience
	ExperienceNote         string
	ExperienceCount        string
	ContactNote            string
	Email                  string
	Socials                []Social
	OGImageURL             string
	GoogleVerification     string
	BingVerification       string
	AboutPageMD            string
	Works                  []Work
	Posts                  []Post
}

// SiteMeta, tüm public sayfalarda kullanılan site geneli SEO alanlarıdır.
type SiteMeta struct {
	Name               string
	Description        string
	OGImageURL         string
	GoogleVerification string
	BingVerification   string
}

// Store, ana sayfa içeriğini PostgreSQL'den okur.
type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

const homeQuery = `
SELECT
    name,
    seo_title,
    seo_description,
    folio_left,
    folio_right,
    continuation_folio_left,
    continuation_folio_right,
    hero_lines,
    standfirst,
    about,
    about_link_label,
    status_label,
    status_main,
    status_meta,
    experience,
    experience_note,
    experience_count,
    contact_note,
    email,
    socials,
    og_image_url,
    google_site_verification,
    bing_site_verification,
    about_page_md
FROM homepage
WHERE id = 1`

const worksQuery = `
SELECT slug, title, summary, sector, role, COALESCE(year, 0), stack, sort_order, featured
FROM projects
WHERE published
ORDER BY featured DESC, sort_order ASC, year DESC NULLS LAST, title ASC
LIMIT 3`

const postsQuery = `
SELECT slug, title, excerpt, published_at
FROM posts
WHERE status = 'published' AND published_at IS NOT NULL
ORDER BY published_at DESC
LIMIT 4`

// Load, homepage singleton'ını ve ana sayfada gösterilecek iş/yazıları okur.
func (s *Store) Load(ctx context.Context) (Home, error) {
	var (
		h             Home
		heroRaw       []byte
		experienceRaw []byte
		socialsRaw    []byte
	)

	err := s.pool.QueryRow(ctx, homeQuery).Scan(
		&h.Name,
		&h.SEOTitle,
		&h.SEODescription,
		&h.FolioLeft,
		&h.FolioRight,
		&h.ContinuationFolioLeft,
		&h.ContinuationFolioRight,
		&heroRaw,
		&h.Standfirst,
		&h.About,
		&h.AboutLinkLabel,
		&h.StatusLabel,
		&h.StatusMain,
		&h.StatusMeta,
		&experienceRaw,
		&h.ExperienceNote,
		&h.ExperienceCount,
		&h.ContactNote,
		&h.Email,
		&socialsRaw,
		&h.OGImageURL,
		&h.GoogleVerification,
		&h.BingVerification,
		&h.AboutPageMD,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Home{}, ErrNotFound
	}
	if err != nil {
		return Home{}, fmt.Errorf("homepage sorgusu: %w", err)
	}

	if err := json.Unmarshal(heroRaw, &h.HeroLines); err != nil {
		return Home{}, fmt.Errorf("hero_lines: %w", err)
	}
	if err := json.Unmarshal(experienceRaw, &h.Experience); err != nil {
		return Home{}, fmt.Errorf("experience: %w", err)
	}
	if err := json.Unmarshal(socialsRaw, &h.Socials); err != nil {
		return Home{}, fmt.Errorf("socials: %w", err)
	}

	h.Works, err = s.loadWorks(ctx)
	if err != nil {
		return Home{}, err
	}
	h.Posts, err = s.loadPosts(ctx)
	if err != nil {
		return Home{}, err
	}

	return h, nil
}

func (s *Store) loadWorks(ctx context.Context) ([]Work, error) {
	rows, err := s.pool.Query(ctx, worksQuery)
	if err != nil {
		return nil, fmt.Errorf("projects sorgusu: %w", err)
	}
	defer rows.Close()

	works := make([]Work, 0, 3)
	for rows.Next() {
		var work Work
		if err := rows.Scan(
			&work.Slug,
			&work.Title,
			&work.Summary,
			&work.Sector,
			&work.Role,
			&work.Year,
			&work.Stack,
			&work.SortOrder,
			&work.Featured,
		); err != nil {
			return nil, fmt.Errorf("project scan: %w", err)
		}
		works = append(works, work)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("projects rows: %w", err)
	}
	return works, nil
}

func (s *Store) loadPosts(ctx context.Context) ([]Post, error) {
	rows, err := s.pool.Query(ctx, postsQuery)
	if err != nil {
		return nil, fmt.Errorf("posts sorgusu: %w", err)
	}
	defer rows.Close()

	posts := make([]Post, 0, 4)
	for rows.Next() {
		var post Post
		if err := rows.Scan(&post.Slug, &post.Title, &post.Excerpt, &post.PublishedAt); err != nil {
			return nil, fmt.Errorf("post scan: %w", err)
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("posts rows: %w", err)
	}
	return posts, nil
}

var trMonths = [...]string{
	"Oca", "Şub", "Mar", "Nis", "May", "Haz",
	"Tem", "Ağu", "Eyl", "Eki", "Kas", "Ara",
}

// DateLabel, Türkçe kısa ay adıyla "12 Kas 2026" üretir.
func DateLabel(t time.Time) string {
	t = t.Local()
	return fmt.Sprintf("%d %s %d", t.Day(), trMonths[t.Month()-1], t.Year())
}

// Slugify, Türkçe karakterleri ASCII karşılıklarına çevirip URL slug'ı üretir.
func Slugify(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer(
		"ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u",
		"â", "a", "î", "i", "û", "u", "'", "",
	)
	value = replacer.Replace(value)

	var builder strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDash = false
		default:
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}

// ReadingMinutes, 200 kelime/dk varsayımıyla en az 1 dakika döndürür.
func ReadingMinutes(content string) int {
	words := len(strings.Fields(content))
	minutes := (words + 199) / 200
	if minutes < 1 {
		return 1
	}
	return minutes
}
