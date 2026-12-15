package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"omnix/internal/store"
)

func TestSecureCookieWithTrustedHTTPSProxy(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_TRUSTED_PROXIES", "127.0.0.1")
	r := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-Forwarded-Proto", "https")
	if !isHTTPSRequest(r) {
		t.Fatal("expected secure context")
	}

	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	sessionTTL = defaultSessionTTL
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser("u1", "pw12345", "admin"); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	setSession(w, r, "u1")
	cookies := w.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == sessionCookie {
			found = true
			if !c.Secure {
				t.Fatal("expected secure cookie")
			}
		}
	}
	if !found {
		t.Fatal("session cookie not set")
	}
}

func TestSecureCookieLocalHTTP(t *testing.T) {
	t.Setenv("OMNIX_TRUSTED_PROXIES", "")
	r := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("X-Forwarded-Proto", "https")
	if isHTTPSRequest(r) {
		t.Fatal("should not trust xfp without trusted proxy")
	}
}
