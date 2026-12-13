package admin

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"ozkansen.com/internal/auth"
	"ozkansen.com/internal/media"
	adminviews "ozkansen.com/internal/views/admin"
)

func (a *App) mediaPage(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	items, err := a.media.List(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	msg := ""
	switch r.URL.Query().Get("hata") {
	case "kullaniliyor":
		msg = "Bu görsel bir yazı veya projede kullanılıyor; önce içerikten kaldır."
	case "bulunamadi":
		msg = "Görsel bulunamadı."
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.MediaPage(user.Email, csrf, items, msg, r.URL.Query().Get("yuklendi") == "1"))
}

func (a *App) mediaUpload(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	user, _ := auth.UserFrom(r.Context())

	if err := r.ParseMultipartForm(media.MaxBytes + (1 << 20)); err != nil {
		a.renderMediaError(w, r, "Dosya okunamadı.")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		a.renderMediaError(w, r, "Bir görsel seç.")
		return
	}
	defer file.Close()

	data, err := media.ReadUpload(file)
	if err != nil {
		a.renderMediaError(w, r, err.Error())
		return
	}
	if _, err := a.media.Save(r.Context(), data, header.Filename, strings.TrimSpace(r.FormValue("alt_text")), user.ID); err != nil {
		a.renderMediaError(w, r, err.Error())
		return
	}
	http.Redirect(w, r, "/admin/medya?yuklendi=1", http.StatusSeeOther)
}

func (a *App) mediaDelete(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	err := a.media.Delete(r.Context(), chi.URLParam(r, "id"))
	switch {
	case errors.Is(err, media.ErrInUse):
		http.Redirect(w, r, "/admin/medya?hata=kullaniliyor", http.StatusSeeOther)
	case err != nil:
		a.logger.Error("medya silinemedi", "error", err)
		http.Redirect(w, r, "/admin/medya?hata=bulunamadi", http.StatusSeeOther)
	default:
		http.Redirect(w, r, "/admin/medya?silindi=1", http.StatusSeeOther)
	}
}

func (a *App) renderMediaError(w http.ResponseWriter, r *http.Request, message string) {
	user, _ := auth.UserFrom(r.Context())
	items, err := a.media.List(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusUnprocessableEntity, adminviews.MediaPage(user.Email, csrf, items, message, false))
}
