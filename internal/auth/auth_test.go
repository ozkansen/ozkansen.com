package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
)

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("çok-gizli-bir-şifre")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "çok-gizli-bir-şifre" {
		t.Fatal("şifre düz metin olarak dönmemeli")
	}

	match, err := VerifyPassword("çok-gizli-bir-şifre", hash)
	if err != nil || !match {
		t.Fatalf("doğru şifre doğrulanamadı: match=%v err=%v", match, err)
	}

	match, err = VerifyPassword("yanlış", hash)
	if err != nil {
		t.Fatalf("yanlış şifre hatası: %v", err)
	}
	if match {
		t.Fatal("yanlış şifre kabul edildi")
	}
}

func TestLimiterBlocksAfterFiveAttempts(t *testing.T) {
	limiter := NewLimiter(5, time.Minute)
	key := "127.0.0.1|test@example.com"

	for i := 0; i < 5; i++ {
		if !limiter.Allow(key) {
			t.Fatalf("%d. denemede reddedildi", i+1)
		}
		limiter.Fail(key)
	}
	if limiter.Allow(key) {
		t.Fatal("altıncı deneme kabul edildi")
	}

	limiter.Reset(key)
	if !limiter.Allow(key) {
		t.Fatal("reset sonrası deneme reddedildi")
	}
}

func TestValidateCSRF(t *testing.T) {
	sessions := scs.New()
	ctx, err := sessions.Load(context.Background(), "")
	if err != nil {
		t.Fatalf("session load: %v", err)
	}

	token := CSRFToken(ctx, sessions)
	if token == "" {
		t.Fatal("CSRF token üretilemedi")
	}

	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/admin/ana-sayfa", strings.NewReader(url.Values{
		"_csrf": {token},
	}.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if !ValidateCSRF(request, sessions) {
		t.Fatal("doğru CSRF token reddedildi")
	}

	badRequest := httptest.NewRequestWithContext(ctx, http.MethodPost, "/admin/ana-sayfa", strings.NewReader(url.Values{
		"_csrf": {"yanlış"},
	}.Encode()))
	badRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if ValidateCSRF(badRequest, sessions) {
		t.Fatal("yanlış CSRF token kabul edildi")
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  OZKAN@Example.COM "); got != "ozkan@example.com" {
		t.Errorf("NormalizeEmail = %q", got)
	}
}
