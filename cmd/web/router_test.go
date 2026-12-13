package main

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"ozkansen.com/internal/views/pages"
)

// testStaticRoot, testler için geçerli bir statik kök hazırlar.
func testStaticRoot(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "styles.css"), []byte("body{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// newTestRouter, gerçek route zincirini test logger'ı ile kurar.
func newTestRouter(t *testing.T) (*chi.Mux, *bytes.Buffer) {
	t.Helper()

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	r, err := newRouter(logger, testStaticRoot(t), func(context.Context) (pages.HomeView, error) {
		return pages.SampleHome(), nil
	}, nil, nil, "http://localhost:8080", nil)
	if err != nil {
		t.Fatalf("newRouter: %v", err)
	}
	return r, &buf
}

// TestRouterRecoversPanicAndLogsRequest, gerçek route zincirinin bir paniği
// 500'e çevirdiğini VE isteği logladığını doğrular.
//
// Bu testin asıl işlevi zincir SIRASINI korumaktır: Recoverer, Logger'ın
// içinde değilse panik Logger'ın çağrısını atlar ve istek logu sessizce
// kaybolur. Yanlış sırayı kuran bir düzenleme burada kırmızıya döner.
func TestRouterRecoversPanicAndLogsRequest(t *testing.T) {
	r, logs := newTestRouter(t)

	// Panik fırlatan bir route ekle: chi'de Use'tan sonra route eklenebilir.
	r.Get("/test/patlar", func(http.ResponseWriter, *http.Request) {
		panic("bilerek fırlatıldı")
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/test/patlar", http.NoBody))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("durum = %d, beklenen %d", rec.Code, http.StatusInternalServerError)
	}

	out := logs.String()
	if !strings.Contains(out, "bilerek fırlatıldı") {
		t.Errorf("panik loglanmamış: %s", out)
	}
	if !strings.Contains(out, "HTTP Request") {
		t.Errorf("istek logu kaybolmuş (muhtemelen zincir sırası bozuk): %s", out)
	}
	if !strings.Contains(out, "status=500") {
		t.Errorf("istek logu status=500 içermiyor: %s", out)
	}
	if !strings.Contains(out, "path=/test/patlar") {
		t.Errorf("istek yolu loglanmamış: %s", out)
	}
}

func TestRouterServesHome(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))

	if rec.Code != http.StatusOK {
		t.Fatalf("durum = %d, beklenen %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Yüksek trafikli") {
		t.Errorf("anasayfa hero başlığını taşımıyor")
	}
	if !strings.Contains(body, "Tüm işler") {
		t.Errorf("anasayfa devam sayfasını taşımıyor")
	}
	if !strings.Contains(body, "mailto:") {
		t.Errorf("anasayfa iletişim bağlantısını taşımıyor")
	}
	// Güvenlik başlıkları tüm zincir boyunca korunmalı.
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Error("CSP başlığı eksik")
	}
}

func TestRouterServesAboutAndSEO(t *testing.T) {
	r, _ := newTestRouter(t)

	about := httptest.NewRecorder()
	r.ServeHTTP(about, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/hakkimda", http.NoBody))
	if about.Code != http.StatusOK {
		t.Fatalf("hakkimda durum = %d", about.Code)
	}
	if !strings.Contains(about.Body.String(), "Hakkımda") {
		t.Error("hakkimda sayfası render edilmemiş")
	}

	llms := httptest.NewRecorder()
	r.ServeHTTP(llms, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/llms.txt", http.NoBody))
	if llms.Code != http.StatusOK || !strings.Contains(llms.Body.String(), "# Özkan Şen") {
		t.Errorf("llms.txt beklenen içeriği taşımıyor: %d", llms.Code)
	}

	home := httptest.NewRecorder()
	r.ServeHTTP(home, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))
	if !strings.Contains(home.Body.String(), `rel="canonical"`) {
		t.Error("ana sayfada canonical yok")
	}
	if !strings.Contains(home.Body.String(), "application/ld+json") {
		t.Error("ana sayfada JSON-LD yok")
	}
	if !strings.Contains(home.Body.String(), `hreflang="tr"`) {
		t.Error("ana sayfada hreflang yok")
	}
	if !strings.Contains(home.Body.String(), `<html lang="tr">`) {
		t.Error("ana sayfada html lang yok")
	}
}

func TestRouterServesHealthz(t *testing.T) {
	r, _ := newTestRouter(t)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/healthz", http.NoBody))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok") {
		t.Errorf("healthz = %d %q", rec.Code, rec.Body.String())
	}
}

func TestRouterServesFeeds(t *testing.T) {
	r, _ := newTestRouter(t)

	tests := []struct {
		path        string
		contentType string
		contains    string
	}{
		{"/rss.xml", "application/rss+xml", "<rss"},
		{"/sitemap.xml", "application/xml", "http://localhost:8080/projeler/kamu-api"},
		{"/robots.txt", "text/plain", "Sitemap: http://localhost:8080/sitemap.xml"},
	}

	for _, test := range tests {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, test.path, http.NoBody))
		if rec.Code != http.StatusOK {
			t.Errorf("%s durum = %d, beklenen 200", test.path, rec.Code)
			continue
		}
		if got := rec.Header().Get("Content-Type"); !strings.Contains(got, test.contentType) {
			t.Errorf("%s content-type = %q, beklenen %q", test.path, got, test.contentType)
		}
		if !strings.Contains(rec.Body.String(), test.contains) {
			t.Errorf("%s gövdesi %q içermiyor", test.path, test.contains)
		}
	}
}

func TestRouterNotFoundUsesPage(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/yok-boyle-sayfa", http.NoBody))

	if rec.Code != http.StatusNotFound {
		t.Errorf("durum = %d, beklenen %d", rec.Code, http.StatusNotFound)
	}
	if !strings.Contains(rec.Body.String(), "Sayfa bulunamadı") {
		t.Errorf("404 sayfası render edilmemiş")
	}
}

func TestRouterMethodNotAllowed(t *testing.T) {
	r, _ := newTestRouter(t)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/status", http.NoBody))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("durum = %d, beklenen %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, "GET") {
		t.Errorf("Allow başlığı GET içermiyor: %q", allow)
	}
}

func TestNewRouterFailsWithoutStaticDir(t *testing.T) {
	if _, err := newRouter(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)), "/var/tmp/ozkansen-yok-boyle-bir-dizin", func(context.Context) (pages.HomeView, error) {
		return pages.SampleHome(), nil
	}, nil, nil, "http://localhost:8080", nil); err == nil {
		t.Fatal("statik dizin yokken newRouter hata vermeli")
	}
}
