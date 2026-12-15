package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginRateLimitBlocksRepeatedFailures(t *testing.T) {
	resetLoginLimiter()
	env := newTestEnv(t)
	env.bootstrapCSRF()
	for i := 0; i < 5; i++ {
		resp, _ := env.postJSON("/api/login", map[string]any{"username": "admin", "password": "wrong"})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d status=%d", i, resp.StatusCode)
		}
	}
	resp, body := env.postJSON("/api/login", map[string]any{"username": "admin", "password": "wrong"})
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	// correct creds also blocked during cooldown
	resp, body = env.postJSON("/api/login", map[string]any{"username": "admin", "password": "adminpw"})
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestLoginSuccessAfterFailuresResetsUserKey(t *testing.T) {
	resetLoginLimiter()
	env := newTestEnv(t)
	env.bootstrapCSRF()
	for i := 0; i < 3; i++ {
		resp, _ := env.postJSON("/api/login", map[string]any{"username": "admin", "password": "wrong"})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("status=%d", resp.StatusCode)
		}
	}
	resp, body := env.postJSON("/api/login", map[string]any{"username": "admin", "password": "adminpw"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestTrustedProxyClientIP(t *testing.T) {
	t.Setenv("OMNIX_TRUSTED_PROXIES", "127.0.0.1")
	r := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader("{}"))
	r.RemoteAddr = "127.0.0.1:12345"
	r.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1")
	if got := clientIP(r); got != "203.0.113.9" {
		t.Fatalf("got=%s", got)
	}

	t.Setenv("OMNIX_TRUSTED_PROXIES", "")
	r2 := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader("{}"))
	r2.RemoteAddr = "127.0.0.1:12345"
	r2.Header.Set("X-Forwarded-For", "203.0.113.9")
	if got := clientIP(r2); got != "127.0.0.1" {
		t.Fatalf("got=%s", got)
	}
}
