package httpapi

import (
	"encoding/json"
	"strings"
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

func TestDiagnosisCredentialOptionsAndBinding(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/release/credentials", map[string]any{"name": "ssh-pw", "type": "ssh", "auth_type": "password", "username": "root", "port": 2222, "secret": "pw"})
	if resp.StatusCode != 201 {
		t.Fatalf("cred status=%d body=%s", resp.StatusCode, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil || created.ID == 0 {
		t.Fatalf("cred id body=%s err=%v", body, err)
	}

	resp, body = env.get("/api/diagnosis/credential-options?type=ssh")
	if resp.StatusCode != 200 {
		t.Fatalf("options status=%d body=%s", resp.StatusCode, body)
	}
	if strings.Contains(string(body), "\"secret\"") || strings.Contains(string(body), "\"secret_masked\"") {
		t.Fatalf("options leaked secret: %s", body)
	}
	if !strings.Contains(string(body), "ssh-pw") {
		t.Fatalf("options missing credential: %s", body)
	}

	// bind credential, no secret copy
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "c1", "type": "ssh", "host": "10.0.0.1", "credential_id": created.ID})
	if resp.StatusCode != 200 {
		t.Fatalf("conn status=%d body=%s", resp.StatusCode, body)
	}

	// unsupported credential type is rejected
	resp, body = env.postJSON("/api/release/credentials", map[string]any{"name": "ca", "type": "ssh", "auth_type": "ssh_ca_agent", "username": "root", "meta_json": `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`})
	if resp.StatusCode != 201 {
		t.Fatalf("ca cred status=%d body=%s", resp.StatusCode, body)
	}
	var ca struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &ca)
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "bad", "type": "ssh", "host": "10.0.0.2", "credential_id": ca.ID})
	if resp.StatusCode == 200 {
		t.Fatalf("expected rejection, body=%s", body)
	}
}
