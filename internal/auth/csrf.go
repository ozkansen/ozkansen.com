package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"

	"github.com/alexedwards/scs/v2"
)

const csrfSessionKey = "csrf_token"

// CSRFToken, oturumda yoksa yeni bir synchronizer token üretir.
func CSRFToken(ctx context.Context, sessions *scs.SessionManager) string {
	if token := sessions.GetString(ctx, csrfSessionKey); token != "" {
		return token
	}
	token, err := randomToken(32)
	if err != nil {
		return ""
	}
	sessions.Put(ctx, csrfSessionKey, token)
	return token
}

// ValidateCSRF, formdaki _csrf alanını oturumdaki token ile sabit zamanlı
// karşılaştırır.
func ValidateCSRF(r *http.Request, sessions *scs.SessionManager) bool {
	expected := sessions.GetString(r.Context(), csrfSessionKey)
	actual := r.FormValue("_csrf")
	if expected == "" || actual == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1
}

func randomToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
