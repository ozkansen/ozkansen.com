package admin

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"

	"ozkansen.com/internal/auth"
	"ozkansen.com/internal/home"
	"ozkansen.com/internal/media"
	adminviews "ozkansen.com/internal/views/admin"
)

// App, yönetim panelinin HTTP katmanını taşır.
type App struct {
	logger   *slog.Logger
	sessions *scs.SessionManager
	users    *auth.Store
	home     *home.Store
	media    *media.Store
	limiter  *auth.Limiter
}

func New(logger *slog.Logger, sessions *scs.SessionManager, users *auth.Store, content *home.Store, mediaStore *media.Store) *App {
	sessions.ErrorFunc = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error("oturum hatası", slog.String("error", err.Error()))
		http.Error(w, "Oturum yüklenemedi", http.StatusInternalServerError)
	}
	return &App{
		logger:   logger,
		sessions: sessions,
		users:    users,
		home:     content,
		media:    mediaStore,
		limiter:  auth.NewLimiter(5, 15*time.Minute),
	}
}

func (a *App) Mount(r chi.Router) {
	r.Route("/admin", func(r chi.Router) {
		r.Use(a.sessions.LoadAndSave)
		r.Use(auth.NoStore)

		r.Get("/giris", a.loginPage)
		r.Post("/giris", a.login)

		r.Group(func(r chi.Router) {
			r.Use(auth.RequireAdmin(a.sessions, a.users, a.logger))
			r.Get("/", a.dashboard)
			r.Get("/ana-sayfa", a.homeEditor)
			r.Post("/ana-sayfa", a.updateHome)

			r.Get("/projeler", a.projectList)
			r.Get("/projeler/yeni", a.projectNew)
			r.Get("/projeler/{id}/duzenle", a.projectEdit)
			r.Post("/projeler", a.projectCreate)
			r.Post("/projeler/{id}/duzenle", a.projectUpdate)
			r.Post("/projeler/{id}/durum", a.updateProjectFlags)
			r.Post("/projeler/{id}/sil", a.projectDelete)

			r.Get("/yazilar", a.postList)
			r.Get("/yazilar/yeni", a.postNew)
			r.Get("/yazilar/{id}/duzenle", a.postEdit)
			r.Post("/yazilar", a.postCreate)
			r.Post("/yazilar/{id}/duzenle", a.postUpdate)
			r.Post("/yazilar/{id}/durum", a.updatePostStatus)
			r.Post("/yazilar/{id}/sil", a.postDelete)
			r.Post("/onizleme", a.previewMarkdown)

			r.Get("/hesap", a.account)
			r.Get("/medya", a.mediaPage)
			r.Post("/medya", a.mediaUpload)
			r.Post("/medya/{id}/sil", a.mediaDelete)

			r.Get("/yonlendirmeler", a.redirectList)
			r.Post("/yonlendirmeler/{id}/sil", a.redirectDelete)

			r.Post("/hesap", a.updatePassword)

			r.Post("/cikis", a.logout)
		})
	})
}

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if a.sessions.GetString(ctx, "user_id") != "" {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	csrf := auth.CSRFToken(ctx, a.sessions)
	notice := ""
	if r.URL.Query().Get("sifre") == "1" {
		notice = "Şifre güncellendi. Yeniden giriş yap."
	}
	render(w, r, http.StatusOK, adminviews.Login("", "", notice, csrf))
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}

	email := auth.NormalizeEmail(r.FormValue("email"))
	password := r.FormValue("password")
	if email == "" || password == "" {
		a.renderLoginError(w, r, email, "E-posta ve şifre gerekli.", http.StatusUnprocessableEntity)
		return
	}

	key := auth.ClientKey(r, email)
	if !a.limiter.Allow(key) {
		a.renderLoginError(w, r, email, "Çok fazla deneme. 15 dakika sonra tekrar dene.", http.StatusTooManyRequests)
		return
	}

	user, err := a.users.FindByEmail(ctx, email)
	if errors.Is(err, auth.ErrUserNotFound) {
		a.limiter.Fail(key)
		a.renderLoginError(w, r, email, "E-posta veya şifre hatalı.", http.StatusUnauthorized)
		return
	}
	if err != nil {
		a.logger.Error("yönetici sorgulanamadı", slog.String("error", err.Error()))
		a.renderLoginError(w, r, email, "Giriş şu an yapılamıyor.", http.StatusInternalServerError)
		return
	}

	match, err := auth.VerifyPassword(password, user.PasswordHash)
	if err != nil || !match {
		a.limiter.Fail(key)
		a.renderLoginError(w, r, email, "E-posta veya şifre hatalı.", http.StatusUnauthorized)
		return
	}

	if err := a.sessions.RenewToken(ctx); err != nil {
		a.logger.Error("oturum yenilenemedi", slog.String("error", err.Error()))
		a.renderLoginError(w, r, email, "Giriş şu an yapılamıyor.", http.StatusInternalServerError)
		return
	}
	a.limiter.Reset(key)
	a.sessions.Put(ctx, "user_id", user.ID)
	a.sessions.Put(ctx, "session_epoch", user.SessionEpoch)
	if err := a.users.TouchLogin(ctx, user.ID); err != nil {
		a.logger.Warn("last_login güncellenemedi", slog.String("error", err.Error()))
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (a *App) renderLoginError(w http.ResponseWriter, r *http.Request, email, message string, status int) {
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, status, adminviews.Login(email, message, "", csrf))
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	if err := a.sessions.Destroy(r.Context()); err != nil {
		a.logger.Error("oturum kapatılamadı", slog.String("error", err.Error()))
	}
	http.Redirect(w, r, "/admin/giris", http.StatusSeeOther)
}

func (a *App) dashboard(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	projects, err := a.home.ListProjects(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	posts, err := a.home.ListPosts(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	featured := 0
	for _, project := range projects {
		if project.Featured && project.Published {
			featured++
		}
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.Dashboard(user.Email, csrf, len(projects), len(posts), featured))
}

func (a *App) homeEditor(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	content, err := a.home.Load(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	projects, err := a.home.ListProjects(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	posts, err := a.home.ListPosts(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	saved := r.URL.Query().Get("kaydedildi") == "1"
	render(w, r, http.StatusOK, adminviews.HomeEditor(user.Email, csrf, normalizeForEditor(content), projects, posts, saved, ""))
}

func (a *App) updateHome(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		a.fragmentError(w, r, "Oturum doğrulanamadı.", http.StatusForbidden)
		return
	}

	content, err := parseHomeForm(r)
	if err != nil {
		a.fragmentError(w, r, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err := a.home.UpdateHomepage(r.Context(), content); err != nil {
		a.logger.Error("ana sayfa güncellenemedi", slog.String("error", err.Error()))
		a.fragmentError(w, r, "Kaydedilemedi. Lütfen tekrar dene.", http.StatusInternalServerError)
		return
	}

	if isHTMX(r) {
		render(w, r, http.StatusOK, adminviews.SaveStatus(true, ""))
		return
	}
	http.Redirect(w, r, "/admin/ana-sayfa?kaydedildi=1", http.StatusSeeOther)
}

func (a *App) updateProjectFlags(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		a.fragmentError(w, r, "Oturum doğrulanamadı.", http.StatusForbidden)
		return
	}
	id := chi.URLParam(r, "id")
	sortOrder, err := strconv.Atoi(r.FormValue("sort_order"))
	if err != nil {
		sortOrder = 0
	}
	project := home.ProjectRow{
		ID:        id,
		Featured:  r.FormValue("featured") == "on",
		SortOrder: sortOrder,
		Published: r.FormValue("published") == "on",
	}
	if err := a.home.UpdateProjectFlags(r.Context(), project.ID, project.Featured, project.SortOrder, project.Published); err != nil {
		a.logger.Error("proje güncellenemedi", slog.String("error", err.Error()))
		a.fragmentError(w, r, "Proje kaydedilemedi.", http.StatusInternalServerError)
		return
	}

	if isHTMX(r) {
		csrf := auth.CSRFToken(r.Context(), a.sessions)
		render(w, r, http.StatusOK, adminviews.ProjectRowForm(csrf, project, true))
		return
	}
	http.Redirect(w, r, "/admin/ana-sayfa", http.StatusSeeOther)
}

func (a *App) updatePostStatus(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		a.fragmentError(w, r, "Oturum doğrulanamadı.", http.StatusForbidden)
		return
	}
	id := chi.URLParam(r, "id")
	status := r.FormValue("status")
	if err := a.home.UpdatePostStatus(r.Context(), id, status); err != nil {
		a.logger.Error("yazı durumu güncellenemedi", slog.String("error", err.Error()))
		a.fragmentError(w, r, "Yazı durumu kaydedilemedi.", http.StatusInternalServerError)
		return
	}

	if isHTMX(r) {
		csrf := auth.CSRFToken(r.Context(), a.sessions)
		render(w, r, http.StatusOK, adminviews.PostStatusForm(csrf, home.PostRow{ID: id, Status: status}))
		return
	}
	http.Redirect(w, r, "/admin/ana-sayfa", http.StatusSeeOther)
}

func (a *App) fragmentError(w http.ResponseWriter, r *http.Request, message string, status int) {
	if isHTMX(r) {
		render(w, r, status, adminviews.ErrorFragment(message))
		return
	}
	http.Error(w, message, status)
}

func (a *App) serverError(w http.ResponseWriter, r *http.Request, err error) {
	a.logger.Error("admin isteği başarısız", slog.String("error", err.Error()))
	http.Error(w, "Sunucu hatası", http.StatusInternalServerError)
}

func render(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := component.Render(r.Context(), w); err != nil {
		_, _ = fmt.Fprintf(w, "render hatası")
	}
}

func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func parseHomeForm(r *http.Request) (home.Home, error) {
	_ = r.ParseForm()

	value := func(name string) string {
		return strings.TrimSpace(r.FormValue(name))
	}
	required := func(name, label string) (string, error) {
		result := value(name)
		if result == "" {
			return "", fmt.Errorf("%s boş olamaz", label)
		}
		return result, nil
	}

	name, err := required("name", "Ad")
	if err != nil {
		return home.Home{}, err
	}
	seoTitle, err := required("seo_title", "SEO başlığı")
	if err != nil {
		return home.Home{}, err
	}

	hero := make([]home.HeroLine, 0, 3)
	for i := 1; i <= 3; i++ {
		text := value(fmt.Sprintf("hero_text_%d", i))
		emphasis := value(fmt.Sprintf("hero_emphasis_%d", i))
		if text == "" && emphasis == "" {
			continue
		}
		hero = append(hero, home.HeroLine{Text: text, Emphasis: emphasis})
	}
	if len(hero) == 0 {
		return home.Home{}, fmt.Errorf("hero en az bir satır içermeli")
	}

	experience := make([]home.Experience, 0, 4)
	for i := 1; i <= 4; i++ {
		label := value(fmt.Sprintf("experience_label_%d", i))
		itemValue := value(fmt.Sprintf("experience_value_%d", i))
		if label == "" && itemValue == "" {
			continue
		}
		experience = append(experience, home.Experience{Label: label, Value: itemValue})
	}

	socials := make([]home.Social, 0, 3)
	for i := 1; i <= 3; i++ {
		label := value(fmt.Sprintf("social_label_%d", i))
		href := value(fmt.Sprintf("social_href_%d", i))
		if label == "" && href == "" {
			continue
		}
		if href == "" {
			return home.Home{}, fmt.Errorf("sosyal bağlantı %d için URL gerekli", i)
		}
		if err := validateHref(href); err != nil {
			return home.Home{}, fmt.Errorf("sosyal bağlantı %d: %w", i, err)
		}
		socials = append(socials, home.Social{
			Label:    label,
			Href:     href,
			External: r.FormValue(fmt.Sprintf("social_external_%d", i)) == "on",
		})
	}

	email := value("email")
	if email == "" {
		return home.Home{}, fmt.Errorf("e-posta boş olamaz")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return home.Home{}, fmt.Errorf("geçerli bir e-posta gir")
	}

	return home.Home{
		Name:                   name,
		SEOTitle:               seoTitle,
		SEODescription:         value("seo_description"),
		FolioLeft:              value("folio_left"),
		FolioRight:             value("folio_right"),
		ContinuationFolioLeft:  value("continuation_folio_left"),
		ContinuationFolioRight: value("continuation_folio_right"),
		HeroLines:              hero,
		Standfirst:             value("standfirst"),
		About:                  value("about"),
		AboutLinkLabel:         value("about_link_label"),
		StatusLabel:            value("status_label"),
		StatusMain:             value("status_main"),
		StatusMeta:             value("status_meta"),
		Experience:             experience,
		ExperienceNote:         value("experience_note"),
		ExperienceCount:        value("experience_count"),
		ContactNote:            value("contact_note"),
		Email:                  email,
		Socials:                socials,
		OGImageURL:             value("og_image_url"),
		GoogleVerification:     value("google_site_verification"),
		BingVerification:       value("bing_site_verification"),
		AboutPageMD:            value("about_page_md"),
	}, nil
}

func validateHref(href string) error {
	if strings.HasPrefix(href, "/") {
		return nil
	}
	parsed, err := url.Parse(href)
	if err != nil {
		return fmt.Errorf("geçersiz URL")
	}
	switch parsed.Scheme {
	case "http", "https", "mailto":
		return nil
	default:
		return fmt.Errorf("yalnızca http, https veya mailto kullanılabilir")
	}
}

func normalizeForEditor(h home.Home) home.Home {
	for len(h.HeroLines) < 3 {
		h.HeroLines = append(h.HeroLines, home.HeroLine{})
	}
	if len(h.HeroLines) > 3 {
		h.HeroLines = h.HeroLines[:3]
	}
	for len(h.Experience) < 4 {
		h.Experience = append(h.Experience, home.Experience{})
	}
	if len(h.Experience) > 4 {
		h.Experience = h.Experience[:4]
	}
	for len(h.Socials) < 3 {
		h.Socials = append(h.Socials, home.Social{})
	}
	if len(h.Socials) > 3 {
		h.Socials = h.Socials[:3]
	}
	return h
}
