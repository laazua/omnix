package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"omnix/internal/store"
)

func doCASignJSON(t *testing.T, env *testEnv, path string, body any, token string) (*http.Response, string) {
	t.Helper()
	b := []byte("{}")
	if body != nil {
		var err error
		b, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(http.MethodPost, env.url(path), bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := env.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp, readBody(t, resp)
}

func TestCASignAgentAuth(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	t.Setenv("OMNIX_CA_AGENT_TOKEN", "agent-secret")
	env := newTestEnv(t)

	resp, body := doCASignJSON(t, env, "/api/internal/ca-sign/pull", map[string]any{"max": 10}, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	resp, body = doCASignJSON(t, env, "/api/internal/ca-sign/pull", map[string]any{"max": 10}, "wrong")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestCASignPullAndResult(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	t.Setenv("OMNIX_CA_AGENT_TOKEN", "agent-secret")
	env := newTestEnv(t)
	_ = env

	if err := store.CreateReleaseSignRequest(store.ReleaseSignRequest{RequestID: "req-api-1", TaskID: 1, CredentialID: 2, Mode: "user", PublicKey: "ssh-ed25519 AAAA", Principals: []string{"deploy"}, TTLSeconds: 600, Status: "pending", ExpiresAt: "2099-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}

	resp, body := doCASignJSON(t, env, "/api/internal/ca-sign/pull", map[string]any{"max": 10}, "agent-secret")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var pull struct {
		Items []store.ReleaseSignRequest `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &pull); err != nil {
		t.Fatal(err)
	}
	if len(pull.Items) != 1 || pull.Items[0].RequestID != "req-api-1" || pull.Items[0].PublicKey == "" {
		t.Fatalf("pull=%+v", pull)
	}

	resp, body = doCASignJSON(t, env, "/api/internal/ca-sign/result", map[string]any{
		"request_id":     "req-api-1",
		"status":         "signed",
		"certificate":    "ssh-ed25519-cert-v01@openssh.com AAAACERT",
		"cert_meta_json": `{"serial":"9"}`,
	}, "agent-secret")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// idempotent
	resp, body = doCASignJSON(t, env, "/api/internal/ca-sign/result", map[string]any{
		"request_id": "req-api-1",
		"status":     "denied",
		"error":      "late",
	}, "agent-secret")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	got, err := store.GetReleaseSignRequest("req-api-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "signed" {
		t.Fatalf("got=%+v", got)
	}
}

func TestCASignEndToEndCredentialAndTask(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	t.Setenv("OMNIX_CA_AGENT_TOKEN", "agent-secret")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	// create ssh_ca_agent credential
	resp, body := env.postJSON("/api/release/credentials", map[string]any{
		"name": "ca-cred", "type": "ssh", "auth_type": "ssh_ca_agent", "username": "root", "port": 22,
		"meta_json": `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create cred status=%d body=%s", resp.StatusCode, body)
	}
	var credRes map[string]any
	if err := json.Unmarshal([]byte(body), &credRes); err != nil {
		t.Fatal(err)
	}
	credID := int64(credRes["id"].(float64))

	// credential list shows it
	resp, body = env.doJSON(http.MethodGet, "/api/release/credentials", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list status=%d body=%s", resp.StatusCode, body)
	}
	if !bytes.Contains([]byte(body), []byte("ssh_ca_agent")) {
		t.Fatalf("body=%s", body)
	}

	// simulate a pending sign request (as executor would create)
	if err := store.CreateReleaseSignRequest(store.ReleaseSignRequest{RequestID: "req-e2e-1", TaskID: 1, CredentialID: credID, Mode: "user", PublicKey: "ssh-ed25519 AAAA", Principals: []string{"deploy"}, TTLSeconds: 600, Status: "pending", ExpiresAt: "2099-01-01T00:00:00Z", RequestedBy: "admin"}); err != nil {
		t.Fatal(err)
	}

	// agent pulls
	resp, body = doCASignJSON(t, env, "/api/internal/ca-sign/pull", map[string]any{"max": 10}, "agent-secret")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("pull status=%d body=%s", resp.StatusCode, body)
	}
	if !bytes.Contains([]byte(body), []byte("req-e2e-1")) {
		t.Fatalf("pull body=%s", body)
	}

	// agent returns signed cert
	resp, body = doCASignJSON(t, env, "/api/internal/ca-sign/result", map[string]any{"request_id": "req-e2e-1", "status": "signed", "certificate": "ssh-ed25519-cert-v01@openssh.com AAAACERT"}, "agent-secret")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("result status=%d body=%s", resp.StatusCode, body)
	}
	got, err := store.GetReleaseSignRequest("req-e2e-1")
	if err != nil || got.Status != "signed" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	_ = credID
}
