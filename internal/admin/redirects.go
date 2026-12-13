package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"ozkansen.com/internal/auth"
	adminviews "ozkansen.com/internal/views/admin"
)

func (a *App) redirectList(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFrom(r.Context())
	items, err := a.home.ListRedirects(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	message := ""
	if r.URL.Query().Get("hata") == "bulunamadi" {
		message = "Yönlendirme bulunamadı."
	}
	csrf := auth.CSRFToken(r.Context(), a.sessions)
	render(w, r, http.StatusOK, adminviews.RedirectsPage(user.Email, csrf, items, message))
}

func (a *App) redirectDelete(w http.ResponseWriter, r *http.Request) {
	if !auth.ValidateCSRF(r, a.sessions) {
		http.Error(w, "Oturum doğrulanamadı", http.StatusForbidden)
		return
	}
	if err := a.home.DeleteRedirect(r.Context(), chi.URLParam(r, "id")); err != nil {
		http.Redirect(w, r, "/admin/yonlendirmeler?hata=bulunamadi", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/admin/yonlendirmeler?silindi=1", http.StatusSeeOther)
}
