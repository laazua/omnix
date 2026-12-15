package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func TestLoginRejectsOverlongPassword(t *testing.T) {
	resetLoginLimiter()
	env := newTestEnv(t)
	env.bootstrapCSRF()
	long := strings.Repeat("a", 300)
	resp, body := env.postJSON("/api/login", map[string]any{"username": "admin", "password": long})
	if resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestReadJSONBodyTooLarge(t *testing.T) {
	resetLoginLimiter()
	env := newTestEnv(t)
	env.bootstrapCSRF()
	big := strings.Repeat("x", maxJSONBodyBytes+10)
	resp, body := env.postJSON("/api/login", map[string]any{"username": "admin", "password": "pw", "pad": big})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}
