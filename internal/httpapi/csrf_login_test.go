package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestLoginRequiresCSRFToken(t *testing.T) {
	env := newTestEnv(t)
	resp, _ := env.postJSON("/api/login", map[string]string{"username": "admin", "password": "admin123"})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d want=403", resp.StatusCode)
	}
}

func TestAPIMeReturnsCSRFWhenUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	resp, body := env.get("/api/me")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status=%d want=401 body=%s", resp.StatusCode, body)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatalf("json: %v body=%s", err, body)
	}
	csrf, _ := m["csrf"].(string)
	if csrf == "" {
		t.Fatalf("missing csrf in 401 response: %s", body)
	}
}
