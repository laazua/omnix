package httpapi

import (
	"testing"
)

func TestDiagnosisConnectionCRUDAPI(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/diagnosis/connections", map[string]any{"name": "c1", "type": "ssh", "host": "1.2.3.4", "port": 22, "username": "root", "secret": "pw"})
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.get("/api/diagnosis/connections")
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestDiagnosisModelConfigAPI(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.putJSON("/api/diagnosis/model", map[string]any{"base_url": "https://api.example.com/v1", "model": "gpt-x", "api_key": "k"})
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.get("/api/diagnosis/model")
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}
