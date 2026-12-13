package admin

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"ozkansen.com/internal/auth"
	"ozkansen.com/internal/home"
	"ozkansen.com/internal/media"
	adminviews "ozkansen.com/internal/views/admin"
)

func (a *App) projectList(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	projects, err := a.home.ListProjects(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	saved := r.URL.Query().Get("kaydedildi") == "1"
	render(w, r, http.StatusOK, adminviews.ProjectList(user.Email, csrf, projects, saved))
}

func (a *App) projectNew(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.ProjectForm(user.Email, csrf, home.Project{Published: true}, a.listMedia(r.Context()), true, ""))
}

func (a *App) projectEdit(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	project, err := a.home.ProjectByID(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, home.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.ProjectForm(user.Email, csrf, project, a.listMedia(r.Context()), false, ""))
}

func (a *App) projectCreate(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	project, err := parseProjectForm(r)
	if err == nil {
		_, err = a.home.CreateProject(r.Context(), project)
	}
	if err != nil {
		if home.IsUniqueViolation(err) {
			err = fmt.Errorf("Bu slug zaten kullanılıyor.")
		}
		a.renderProjectFormError(w, r, project, true, err)
		return
	}
	http.Redirect(w, r, "/admin/projeler?kaydedildi=1", http.StatusSeeOther)
}

func (a *App) projectUpdate(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	id := chi.URLParam(r, "id")
	old, oldErr := a.home.ProjectByID(r.Context(), id)
	if oldErr != nil {
		a.serverError(w, r, oldErr)
		return
	}
	project, err := parseProjectForm(r)
	project.ID = id
	if err == nil {
		err = a.home.UpdateProject(r.Context(), project)
	}
	if err != nil {
		if home.IsUniqueViolation(err) {
			err = fmt.Errorf("Bu slug zaten kullanılıyor.")
		}
		a.renderProjectFormError(w, r, project, false, err)
		return
	}
	if old.Slug != project.Slug {
		if err := a.home.CreateRedirect(r.Context(), "/projeler/"+old.Slug, "/projeler/"+project.Slug); err != nil {
			a.logger.Warn("proje redirect yazılamadı", slog.String("error", err.Error()))
		}
	}
	http.Redirect(w, r, "/admin/projeler?kaydedildi=1", http.StatusSeeOther)
}

func (a *App) projectDelete(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	if err := a.home.DeleteProject(r.Context(), chi.URLParam(r, "id")); err != nil {
		a.logger.Error("proje silinemedi", slog.String("error", err.Error()))
		http.Error(w, "Proje silinemedi", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/projeler?kaydedildi=1", http.StatusSeeOther)
}

func (a *App) renderProjectFormError(w http.ResponseWriter, r *http.Request, project home.Project, isNew bool, err error) {
	user, _ := auth.UserFrom(r.Context())
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	message := "Kaydedilemedi. Lütfen tekrar dene."
	if err != nil && !errors.Is(err, home.ErrNotFound) {
		message = err.Error()
	}
	render(w, r, http.StatusUnprocessableEntity, adminviews.ProjectForm(user.Email, csrf, project, a.listMedia(r.Context()), isNew, message))
}

func (a *App) postList(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	posts, err := a.home.ListPosts(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	saved := r.URL.Query().Get("kaydedildi") == "1"
	render(w, r, http.StatusOK, adminviews.PostList(user.Email, csrf, posts, saved))
}

func (a *App) postNew(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.PostForm(user.Email, csrf, home.PostDetail{Status: "draft", ReadingMinutes: 1}, a.listMedia(r.Context()), true, ""))
}

func (a *App) postEdit(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	post, err := a.home.PostByID(r.Context(), chi.URLParam(r, "id"))
	if errors.Is(err, home.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.PostForm(user.Email, csrf, post, a.listMedia(r.Context()), false, ""))
}

func (a *App) postCreate(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	post, err := parsePostForm(r)
	if err == nil {
		_, err = a.home.CreatePost(r.Context(), post)
	}
	if err != nil {
		if home.IsUniqueViolation(err) {
			err = fmt.Errorf("Bu slug zaten kullanılıyor.")
		}
		a.renderPostFormError(w, r, post, true, err)
		return
	}
	http.Redirect(w, r, "/admin/yazilar?kaydedildi=1", http.StatusSeeOther)
}

func (a *App) postUpdate(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	id := chi.URLParam(r, "id")
	old, oldErr := a.home.PostByID(r.Context(), id)
	if oldErr != nil {
		a.serverError(w, r, oldErr)
		return
	}
	post, err := parsePostForm(r)
	post.ID = id
	if err == nil {
		err = a.home.UpdatePost(r.Context(), post)
	}
	if err != nil {
		if home.IsUniqueViolation(err) {
			err = fmt.Errorf("Bu slug zaten kullanılıyor.")
		}
		a.renderPostFormError(w, r, post, false, err)
		return
	}
	if old.Slug != post.Slug {
		if err := a.home.CreateRedirect(r.Context(), "/yazilar/"+old.Slug, "/yazilar/"+post.Slug); err != nil {
			a.logger.Warn("yazı redirect yazılamadı", slog.String("error", err.Error()))
		}
	}
	http.Redirect(w, r, "/admin/yazilar?kaydedildi=1", http.StatusSeeOther)
}

func (a *App) postDelete(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	if err := a.home.DeletePost(r.Context(), chi.URLParam(r, "id")); err != nil {
		a.logger.Error("yazı silinemedi", slog.String("error", err.Error()))
		http.Error(w, "Yazı silinemedi", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/yazilar?kaydedildi=1", http.StatusSeeOther)
}

func (a *App) renderPostFormError(w http.ResponseWriter, r *http.Request, post home.PostDetail, isNew bool, err error) {
	user, _ := auth.UserFrom(r.Context())
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	message := "Kaydedilemedi. Lütfen tekrar dene."
	if err != nil && !errors.Is(err, home.ErrNotFound) {
		message = err.Error()
	}
	render(w, r, http.StatusUnprocessableEntity, adminviews.PostForm(user.Email, csrf, post, a.listMedia(r.Context()), isNew, message))
}

func (a *App) previewMarkdown(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	render(w, r, http.StatusOK, adminviews.MarkdownBody(r.FormValue("content_md")))
}

func (a *App) account(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.Account(user.Email, csrf, ""))
}

func (a *App) updatePassword(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	user, _ := auth.UserFrom(r.Context())
	ctx := r.Context()

	current := r.FormValue("current_password")
	next := r.FormValue("new_password")
	confirm := r.FormValue("new_password_confirm")

	fail := func(message string) {
		csrf := auth.CSRFToken(ctx, a.sessions)
		render(w, r, http.StatusUnprocessableEntity, adminviews.Account(user.Email, csrf, message))
	}

	if len(next) < 12 {
		fail("Yeni şifre en az 12 karakter olmalı.")
		return
	}
	if next != confirm {
		fail("Yeni şifreler eşleşmiyor.")
		return
	}
	match, err := auth.VerifyPassword(current, user.PasswordHash)
	if err != nil || !match {
		fail("Mevcut şifre hatalı.")
		return
	}
	hash, err := auth.HashPassword(next)
	if err != nil {
		a.logger.Error("şifre hash'lenemedi", slog.String("error", err.Error()))
		fail("Şifre güncellenemedi.")
		return
	}
	if _, err := a.users.UpdatePassword(ctx, user.ID, hash); err != nil {
		a.logger.Error("şifre güncellenemedi", slog.String("error", err.Error()))
		fail("Şifre güncellenemedi.")
		return
	}

	if err := a.sessions.Destroy(ctx); err != nil {
		a.logger.Warn("oturum kapatılamadı", slog.String("error", err.Error()))
	}
	http.Redirect(w, r, "/admin/giris?sifre=1", http.StatusSeeOther)
}

func parseProjectForm(r *http.Request) (home.Project, error) {
	_ = r.ParseForm()
	project := home.Project{
		Title:     strings.TrimSpace(r.FormValue("title")),
		Slug:      home.Slugify(r.FormValue("slug")),
		Summary:   strings.TrimSpace(r.FormValue("summary")),
		ContentMD: strings.TrimSpace(r.FormValue("content_md")),
		Sector:    strings.TrimSpace(r.FormValue("sector")),
		Role:      strings.TrimSpace(r.FormValue("role")),
		Stack:     splitList(r.FormValue("stack")),
		Featured:  r.FormValue("featured") == "on",
		Published: r.FormValue("published") == "on",
	}
	project.Year, _ = strconv.Atoi(strings.TrimSpace(r.FormValue("year")))
	project.SortOrder, _ = strconv.Atoi(strings.TrimSpace(r.FormValue("sort_order")))

	if project.Title == "" {
		return project, fmt.Errorf("Başlık gerekli.")
	}
	if project.Slug == "" {
		project.Slug = home.Slugify(project.Title)
	}
	if project.Slug == "" {
		return project, fmt.Errorf("Slug gerekli.")
	}
	return project, nil
}

func parsePostForm(r *http.Request) (home.PostDetail, error) {
	_ = r.ParseForm()
	post := home.PostDetail{
		Title:     strings.TrimSpace(r.FormValue("title")),
		Slug:      home.Slugify(r.FormValue("slug")),
		Excerpt:   strings.TrimSpace(r.FormValue("excerpt")),
		ContentMD: strings.TrimSpace(r.FormValue("content_md")),
		Status:    r.FormValue("status"),
	}
	if post.Status != "published" {
		post.Status = "draft"
	}
	post.ReadingMinutes = home.ReadingMinutes(post.ContentMD)

	if post.Title == "" {
		return post, fmt.Errorf("Başlık gerekli.")
	}
	if post.Slug == "" {
		post.Slug = home.Slugify(post.Title)
	}
	if post.Slug == "" {
		return post, fmt.Errorf("Slug gerekli.")
	}
	return post, nil
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func (a *App) listMedia(ctx context.Context) []media.Media {
	items, err := a.media.List(ctx)
	if err != nil {
		a.logger.Warn("medya listesi okunamadı", "error", err)
		return nil
	}
	return items
}
