package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"

	adminapp "ozkansen.com/internal/admin"
	"ozkansen.com/internal/assets"
	"ozkansen.com/internal/auth"
	"ozkansen.com/internal/config"
	"ozkansen.com/internal/db"
	"ozkansen.com/internal/feeds"
	"ozkansen.com/internal/home"
	"ozkansen.com/internal/httputil"
	"ozkansen.com/internal/i18n"
	"ozkansen.com/internal/media"
	"ozkansen.com/internal/middleware"
	"ozkansen.com/internal/views/pages"
)

// shutdownTimeout, kapanma sinyali alındıktan sonra uçuştaki isteklerin
// tamamlanması için tanınan süre. Docker/K8s'in varsayılan SIGTERM -> SIGKILL
// süresi 10 saniyedir; graceful kapanma şansı vermek için bu değer ondan
// küçük seçilmelidir, aksi halde süreç kapanmadan zorla öldürülür.
const shutdownTimeout = 10 * time.Second

// newRouter, uygulamanın route ve middleware zincirini kurar. main'den ayrı
// tutulmasının nedeni test edilebilirlik: zincir sırası (özellikle Recoverer'ın
// Logger'ın içinde olması) çalışma zamanında doğrulanabilmelidir.
//
// staticRoot boşsa assets.New varsayılan kökü kullanır. Ortam okuması main'de
// yapılır ki bu fonksiyon çevresel değişkene bağımlı olmasın.
type homeProvider func(context.Context) (pages.HomeView, error)

func newRouter(logger *slog.Logger, staticRoot string, homePage homeProvider, adminApp *adminapp.App, content *home.Store, siteURL string, mediaStore *media.Store) (*chi.Mux, error) {
	r := chi.NewRouter()

	// Middleware zinciri: stdlib uyumlu imza (func(http.Handler) http.Handler)
	// doğrudan Use ile takılır. Sıra önemlidir ve dıştan içe doğru işler:
	//   SecureHeaders → Logger → Recoverer → handler
	// Recoverer en içte olmalıdır; aksi halde panik Logger'ın next.ServeHTTP
	// çağrısını atlar ve istek logu hiç yazılmaz.
	// Not: chi'de tüm Use çağrıları route kayıtlarından ÖNCE yapılmalıdır.
	r.Use(middleware.SecureHeaders) // en dış: hata yanıtları dahil her yanıt korumalı
	r.Use(middleware.Logger(logger))
	r.Use(middleware.Recoverer(logger))

	// 1. Statik Dosyalar
	// Varlık kökü verilmezse çalışma dizinindeki ./static kullanılır.
	// Erişilemiyorsa sunucu hiç başlamaz: sessiz 404'ler üretmek, hatayı
	// başlangıçta göstermekten daha kötüdür.
	staticHandler, err := assets.New(staticRoot)
	if err != nil {
		return nil, err
	}
	r.Handle("/static/*", http.StripPrefix("/static/", staticHandler))

	// 2. Sayfa ve API Route'ları
	// chi'de metot-kayıtlı route'lar diğer metotlara otomatik 405 + Allow döner;
	// bilinmeyen yollar NotFound handler'a (404) gider — catch-all önceliği tuzağı yoktur.
	r.Get("/", homePageHandler(logger, homePage))
	r.Get("/api/status", apiStatusHandler)
	r.Get("/healthz", healthzHandler(content))
	r.Get("/hakkimda", aboutPageHandler(logger, homePage))
	r.Get("/rss.xml", rssHandler(logger, content, siteURL))
	r.Get("/sitemap.xml", sitemapHandler(logger, content, siteURL))
	r.Get("/robots.txt", robotsHandler(siteURL))
	r.Get("/llms.txt", llmsHandler(logger, homePage, siteURL))
	if content != nil {
		r.Get("/projeler", projectIndexHandler(logger, content, siteURL))
		r.Get("/yazilar", writingIndexHandler(logger, content, siteURL))
		r.Get("/projeler/{slug}", projectPageHandler(logger, content, siteURL))
		r.Get("/yazilar/{slug}", postPageHandler(logger, content, siteURL))
	}
	if mediaStore != nil {
		r.Handle("/uploads/*", http.StripPrefix("/uploads/", mediaStore))
	}
	if adminApp != nil {
		adminApp.Mount(r)
	}
	r.NotFound(notFoundHandler(logger, content))

	return r, nil
}

func homePageHandler(logger *slog.Logger, provider homeProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		view, err := provider(r.Context())
		if err != nil {
			logger.Error("Ana sayfa yüklenemedi", slog.String("error", err.Error()))
			http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
			return
		}
		templ.Handler(pages.Home(view)).ServeHTTP(w, r)
	}
}

func notFoundHandler(_ *slog.Logger, store *home.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if redirectIfExists(w, r, store) {
			return
		}
		templ.Handler(pages.NotFound(), templ.WithStatus(http.StatusNotFound)).ServeHTTP(w, r)
	}
}

func redirectIfExists(w http.ResponseWriter, r *http.Request, store *home.Store) bool {
	if store == nil {
		return false
	}
	to, err := store.LookupRedirect(r.Context(), r.URL.Path)
	if errors.Is(err, home.ErrNotFound) {
		return false
	}
	if err != nil {
		return false
	}
	http.Redirect(w, r, to, http.StatusMovedPermanently)
	return true
}

func healthzHandler(store *home.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if store != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := store.Ping(ctx); err != nil {
				http.Error(w, "db unavailable", http.StatusServiceUnavailable)
				return
			}
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	}
}

func writingIndexHandler(logger *slog.Logger, store *home.Store, siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const limit = 10
		page := parsePage(r)
		posts, total, err := store.PublishedPosts(r.Context(), limit, (page-1)*limit)
		if err != nil {
			logger.Error("Yazı listesi yüklenemedi", slog.String("error", err.Error()))
			http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
			return
		}
		totalPages := pageCount(total, limit)
		if page > totalPages {
			page = totalPages
			posts, _, err = store.PublishedPosts(r.Context(), limit, (page-1)*limit)
			if err != nil {
				logger.Error("Yazı listesi yüklenemedi", slog.String("error", err.Error()))
				http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
				return
			}
		}
		site, _ := store.SiteMeta(r.Context())
		meta := pages.WritingIndexMeta(page, site, siteURL)
		templ.Handler(pages.WritingIndex(pages.WritingItems(posts, i18n.TR), page, totalPages, total, meta)).ServeHTTP(w, r)
	}
}

func projectIndexHandler(logger *slog.Logger, store *home.Store, siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const limit = 9
		page := parsePage(r)
		projects, total, err := store.PublishedProjects(r.Context(), limit, (page-1)*limit)
		if err != nil {
			logger.Error("İş listesi yüklenemedi", slog.String("error", err.Error()))
			http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
			return
		}
		totalPages := pageCount(total, limit)
		if page > totalPages {
			page = totalPages
			projects, _, err = store.PublishedProjects(r.Context(), limit, (page-1)*limit)
			if err != nil {
				logger.Error("İş listesi yüklenemedi", slog.String("error", err.Error()))
				http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
				return
			}
		}
		site, _ := store.SiteMeta(r.Context())
		meta := pages.ProjectIndexMeta(page, site, siteURL)
		templ.Handler(pages.ProjectIndex(pages.ProjectItems(projects, i18n.TR), page, totalPages, total, meta)).ServeHTTP(w, r)
	}
}

func parsePage(r *http.Request) int {
	page, err := strconv.Atoi(r.URL.Query().Get("sayfa"))
	if err != nil || page < 1 {
		return 1
	}
	return page
}

func pageCount(total, limit int) int {
	if total == 0 {
		return 1
	}
	return (total + limit - 1) / limit
}

func projectPageHandler(logger *slog.Logger, store *home.Store, siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		project, err := store.ProjectBySlug(r.Context(), chi.URLParam(r, "slug"))
		if errors.Is(err, home.ErrNotFound) {
			if redirectIfExists(w, r, store) {
				return
			}
			templ.Handler(pages.NotFound(), templ.WithStatus(http.StatusNotFound)).ServeHTTP(w, r)
			return
		}
		if err != nil {
			logger.Error("Proje yüklenemedi", slog.String("error", err.Error()))
			http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
			return
		}
		site, _ := store.SiteMeta(r.Context())
		templ.Handler(pages.ProjectDetail(project, pages.ProjectMeta(project, site, siteURL))).ServeHTTP(w, r)
	}
}

func postPageHandler(logger *slog.Logger, store *home.Store, siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		post, err := store.PostBySlug(r.Context(), chi.URLParam(r, "slug"))
		if errors.Is(err, home.ErrNotFound) {
			if redirectIfExists(w, r, store) {
				return
			}
			templ.Handler(pages.NotFound(), templ.WithStatus(http.StatusNotFound)).ServeHTTP(w, r)
			return
		}
		if err != nil {
			logger.Error("Yazı yüklenemedi", slog.String("error", err.Error()))
			http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
			return
		}
		site, _ := store.SiteMeta(r.Context())
		templ.Handler(pages.PostDetail(post, pages.PostMeta(post, site, siteURL))).ServeHTTP(w, r)
	}
}

func aboutPageHandler(logger *slog.Logger, provider homeProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		view, err := provider(r.Context())
		if err != nil {
			logger.Error("Hakkımda yüklenemedi", slog.String("error", err.Error()))
			http.Error(w, "Sayfa yüklenemedi", http.StatusInternalServerError)
			return
		}
		templ.Handler(pages.About(view, pages.AboutMeta(view))).ServeHTTP(w, r)
	}
}

func llmsHandler(logger *slog.Logger, provider homeProvider, siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		view, err := provider(r.Context())
		if err != nil {
			logger.Error("llms.txt yüklenemedi", slog.String("error", err.Error()))
			http.Error(w, "llms.txt üretilemedi", http.StatusInternalServerError)
			return
		}
		base := strings.TrimRight(siteURL, "/")

		var builder strings.Builder
		builder.WriteString("# " + view.Name + "\n\n")
		builder.WriteString("> " + view.SEODescription + "\n\n")
		builder.WriteString("## Sayfalar\n\n")
		builder.WriteString("- [Ana sayfa](" + base + "/)\n")
		builder.WriteString("- [Hakkımda](" + base + "/hakkimda)\n\n")
		if len(view.Works) > 0 {
			builder.WriteString("## Projeler\n\n")
			for _, work := range view.Works {
				builder.WriteString("- [" + work.Title + "](" + base + work.Href + "): " + work.Summary + "\n")
			}
			builder.WriteString("\n")
		}
		if len(view.Posts) > 0 {
			builder.WriteString("## Yazılar\n\n")
			for _, post := range view.Posts {
				builder.WriteString("- [" + post.Title + "](" + base + post.Href + "): " + post.DateLabel + "\n")
			}
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write([]byte(builder.String()))
	}
}

func rssHandler(logger *slog.Logger, store *home.Store, siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		posts := sampleRSSPosts()
		if store != nil {
			loaded, err := store.RSSPosts(r.Context(), 20)
			if err != nil {
				logger.Error("RSS yazıları yüklenemedi", slog.String("error", err.Error()))
				http.Error(w, "RSS üretilemedi", http.StatusInternalServerError)
				return
			}
			posts = loaded
		}

		body, err := feeds.RSS(siteURL, posts)
		if err != nil {
			logger.Error("RSS üretilemedi", slog.String("error", err.Error()))
			http.Error(w, "RSS üretilemedi", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(body)
	}
}

func sitemapHandler(logger *slog.Logger, store *home.Store, siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items := append(sampleSitemapItems(),
			home.SitemapItem{Path: "/hakkimda"},
			home.SitemapItem{Path: "/yazilar"},
			home.SitemapItem{Path: "/projeler"},
		)
		if store != nil {
			loaded, err := store.SitemapItems(r.Context())
			if err != nil {
				logger.Error("Sitemap yüklenemedi", slog.String("error", err.Error()))
				http.Error(w, "Sitemap üretilemedi", http.StatusInternalServerError)
				return
			}
			items = append(loaded,
				home.SitemapItem{Path: "/hakkimda"},
				home.SitemapItem{Path: "/yazilar"},
				home.SitemapItem{Path: "/projeler"},
			)
		}

		body, err := feeds.Sitemap(siteURL, items)
		if err != nil {
			logger.Error("Sitemap üretilemedi", slog.String("error", err.Error()))
			http.Error(w, "Sitemap üretilemedi", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(body)
	}
}

func robotsHandler(siteURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(feeds.Robots(siteURL)))
	}
}

func sampleRSSPosts() []home.PostDetail {
	sample := home.Sample()
	posts := make([]home.PostDetail, 0, len(sample.Posts))
	for _, post := range sample.Posts {
		published := post.PublishedAt
		posts = append(posts, home.PostDetail{
			Slug:        post.Slug,
			Title:       post.Title,
			Excerpt:     post.Excerpt,
			PublishedAt: &published,
		})
	}
	return posts
}

func sampleSitemapItems() []home.SitemapItem {
	sample := home.Sample()
	items := make([]home.SitemapItem, 0, len(sample.Works)+len(sample.Posts))
	for _, work := range sample.Works {
		items = append(items, home.SitemapItem{Path: "/projeler/" + work.Slug})
	}
	for _, post := range sample.Posts {
		items = append(items, home.SitemapItem{Path: "/yazilar/" + post.Slug, LastMod: post.PublishedAt})
	}
	return items
}

func main() {
	// APP_ENV=production ile JSON + Info seviyesine geçilir; aksi halde
	// renkli metin + Debug seviyesi kullanılır.
	logger := newLogger(os.Getenv("APP_ENV"), os.Stdout)
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Konfigürasyon okunamadı", slog.String("error", err.Error()))
		os.Exit(1)
	}

	provider := homeProvider(func(context.Context) (pages.HomeView, error) {
		view := pages.SampleHome()
		view.SiteURL = cfg.SiteURL
		return view, nil
	})
	var (
		adminApp     *adminapp.App
		contentStore *home.Store
		mediaStore   *media.Store
	)

	if cfg.DatabaseURL != "" {
		startupCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

		if cfg.RunMigrations {
			if err := db.Migrate(startupCtx, cfg.DatabaseURL); err != nil {
				cancel()
				logger.Error("Migration uygulanamadı", slog.String("error", err.Error()))
				os.Exit(1)
			}
		}

		pool, err := db.Open(startupCtx, cfg.DatabaseURL)
		if err != nil {
			cancel()
			logger.Error("Veritabanına bağlanılamadı", slog.String("error", err.Error()))
			os.Exit(1)
		}
		defer pool.Close()

		store := home.NewStore(pool)
		contentStore = store
		if _, err := store.Load(startupCtx); err != nil {
			if !errors.Is(err, home.ErrNotFound) {
				cancel()
				logger.Error("Ana sayfa içeriği okunamadı", slog.String("error", err.Error()))
				os.Exit(1)
			}
			created, ensureErr := home.EnsureHomepage(startupCtx, pool)
			if ensureErr != nil {
				cancel()
				logger.Error("Ana sayfa içeriği oluşturulamadı", slog.String("error", ensureErr.Error()))
				os.Exit(1)
			}
			if created {
				logger.Warn("Ana sayfa içeriği yoktu; örnek içerikle oluşturuldu", slog.String("admin", "/admin/ana-sayfa"))
			}
		}

		provider = func(ctx context.Context) (pages.HomeView, error) {
			content, err := store.Load(ctx)
			if errors.Is(err, home.ErrNotFound) && !cfg.IsProduction() {
				view := pages.SampleHome()
				view.SiteURL = cfg.SiteURL
				return view, nil
			}
			if err != nil {
				return pages.HomeView{}, err
			}
			view := pages.HomeViewFrom(content)
			view.SiteURL = cfg.SiteURL
			return view, nil
		}

		users := auth.NewStore(pool)
		created, err := auth.Bootstrap(startupCtx, users, cfg.AdminEmail, cfg.AdminPassword)
		if err != nil {
			cancel()
			logger.Error("Yönetici oluşturulamadı", slog.String("error", err.Error()))
			os.Exit(1)
		}
		if created {
			logger.Info("İlk yönetici oluşturuldu", slog.String("email", auth.NormalizeEmail(cfg.AdminEmail)))
		}
		if count, err := users.Count(startupCtx); err == nil && count == 0 {
			logger.Warn("Yönetici kullanıcısı yok; ADMIN_EMAIL ve ADMIN_PASSWORD ile ilk kullanıcıyı oluşturun")
		}

		mediaStore, err = media.NewStore(pool, cfg.UploadDir)
		if err != nil {
			cancel()
			logger.Error("Medya dizini hazırlanamadı", slog.String("error", err.Error()))
			os.Exit(1)
		}

		adminApp = adminapp.New(logger, auth.NewSessionManager(pool, cfg.CookieSecure), users, store, mediaStore)
		cancel()
	} else {
		logger.Warn("DATABASE_URL yok; örnek içerik kullanılıyor")
	}

	r, err := newRouter(logger, cfg.StaticDir, provider, adminApp, contentStore, cfg.SiteURL, mediaStore)
	if err != nil {
		logger.Error("Router kurulamadı (statik varlıklar yüklenemedi)", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("Sunucu başlatılıyor", slog.String("port", ":8080"))
	server := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// SIGINT (Ctrl-C) ve SIGTERM (docker stop, K8s) için graceful shutdown.
	// stop() burada defer'lenmez: os.Exit(1) yolunda defer'ler çalışmaz, kaynaklar
	// her iki çıkış yolunda da açıkça bırakılır.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	// Shutdown, dinleyiciyi kapatıp ListenAndServe'i hemen serbest bırakır;
	// drain sonra sürer. Bu kanal olmadan "düzgün kapatıldı" logu drain bitmeden
	// kaybolur.
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)

		<-ctx.Done()
		stop() // varsayılan sinyal davranışı: ikinci sinyal zorlamayla sonlandırır

		logger.Info("Kapanma sinyali alındı, uçuştaki istekler bekleniyor",
			slog.Duration("timeout", shutdownTimeout))

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("Kapanma hatası, bekleyen bağlantılar tamamlanmadı",
				slog.String("error", err.Error()))
			return
		}
		logger.Info("Sunucu düzgün kapatıldı")
	}()

	// Shutdown normal kapanmayı da ErrServerClosed ile bildirir; bu bir hata değil.
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("Sunucu başlatılamadı", slog.String("error", err.Error()))
		stop()
		os.Exit(1)
	}

	<-shutdownDone
}

// statusFragment, /api/status uç noktasının HTMX fragment yanıtıdır.
const statusFragment = `<div id="status-box" class="p-4 bg-emerald-950/60 text-emerald-300 rounded-lg">🚀 Sunucu Aktif!</div>`

// apiStatusHandler, HTMX istekleri için tam sayfa yerine yalnızca
// statusFragment HTML parçasını döndürür. Route `r.Get` ile kayıtlıdır;
// diğer metotlara chi router otomatik olarak 405 Method Not Allowed + Allow döner.
func apiStatusHandler(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteHTML(w, http.StatusOK, statusFragment)
}
