package auth

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userContextKey struct{}

// NewSessionManager, PostgreSQL destekli sunucu taraflı oturum yöneticisini kurar.
func NewSessionManager(pool *pgxpool.Pool, secure bool) *scs.SessionManager {
	sessions := scs.New()
	sessions.Lifetime = 12 * time.Hour
	sessions.IdleTimeout = 30 * time.Minute
	sessions.Store = pgxstore.New(pool)
	sessions.HashTokenInStore = true
	sessions.Cookie.Name = "session"
	if secure {
		sessions.Cookie.Name = "__Host-session"
	}
	sessions.Cookie.HttpOnly = true
	sessions.Cookie.Path = "/"
	sessions.Cookie.SameSite = http.SameSiteLaxMode
	sessions.Cookie.Secure = secure
	return sessions
}

// RequireAdmin, oturumdaki kullanıcıyı doğrular ve istek bağlamına koyar.
func RequireAdmin(sessions *scs.SessionManager, store *Store, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			userID := sessions.GetString(ctx, "user_id")
			epoch := sessions.GetInt(ctx, "session_epoch")
			if userID == "" {
				redirectToLogin(w, r)
				return
			}

			user, err := store.FindByID(ctx, userID)
			if err != nil || user.SessionEpoch != epoch {
				if err != nil && !errors.Is(err, ErrUserNotFound) {
					logger.Error("admin oturumu doğrulanamadı", slog.String("error", err.Error()))
				}
				_ = sessions.Destroy(ctx)
				redirectToLogin(w, r)
				return
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, userContextKey{}, user)))
		})
	}
}

// UserFrom, RequireAdmin'in bağlama koyduğu kullanıcıyı döndürür.
func UserFrom(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userContextKey{}).(User)
	return user, ok
}

// NoStore, admin yanıtlarının önbelleğe alınmasını ve indekslenmesini engeller.
func NoStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		next.ServeHTTP(w, r)
	})
}

// ClientKey, hız sınırı için IP + normalize e-posta anahtarı üretir.
func ClientKey(r *http.Request, email string) string {
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		ip = host
	}
	return ip + "|" + NormalizeEmail(email)
}

func redirectToLogin(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/admin/giris")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	http.Redirect(w, r, "/admin/giris", http.StatusSeeOther)
}
