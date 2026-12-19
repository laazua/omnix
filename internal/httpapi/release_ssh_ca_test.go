package httpapi

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func writeTestCAPubKey(t *testing.T) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	pub := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	path := filepath.Join(t.TempDir(), "ssh-ca.pub")
	if err := os.WriteFile(path, []byte(pub+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIX_SSH_CA_PUBKEY_FILE", path)
	return pub
}

func TestReleaseSSHCAPubKeyAPI(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	pub := writeTestCAPubKey(t)
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	resp, body := env.get("/api/release/ssh-ca-pubkey")
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, pub) || !strings.Contains(body, "SHA256:") {
		t.Fatalf("body=%s", body)
	}
	if strings.Contains(body, "PRIVATE KEY") {
		t.Fatalf("leaked private key: %s", body)
	}

	bad := filepath.Join(t.TempDir(), "bad.pub")
	if err := os.WriteFile(bad, []byte("bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIX_SSH_CA_PUBKEY_FILE", bad)
	resp, body = env.get("/api/release/ssh-ca-pubkey")
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestReleaseSSHCATrustAPIPermissionAndValidation(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	writeTestCAPubKey(t)
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	// missing params
	resp, body := env.postJSON("/api/release/ssh-ca-trust", map[string]any{})
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// missing password
	resp, body = env.postJSON("/api/release/ssh-ca-trust", map[string]any{"username": "root", "resource_ids": []int64{1}})
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// resource without IP -> per-host failure; missing resource also reported
	resp, body = env.postJSON("/api/resources", resourcePayload("h1", map[string]any{"status": "在用"}))
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		t.Fatalf("create resource status=%d body=%s", resp.StatusCode, body)
	}
	var res struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &res)
	if res.ID == 0 {
		resp2, body2 := env.get("/api/resources")
		_ = resp2
		var lr struct {
			Items []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		}
		_ = json.Unmarshal([]byte(body2), &lr)
		if len(lr.Items) > 0 {
			res.ID = lr.Items[len(lr.Items)-1].ID
		}
	}

	resp, body = env.postJSON("/api/release/ssh-ca-trust", map[string]any{"username": "root", "password": "pw", "port": 22, "resource_ids": []int64{res.ID, 999999}})
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "资源缺少可用 IP") || !strings.Contains(body, "资源不存在") {
		t.Fatalf("body=%s", body)
	}
	if strings.Contains(body, "PRIVATE KEY") {
		t.Fatalf("leaked private key: %s", body)
	}
}

func TestReleaseSSHCATrustStatusAPI(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	resp, body := env.get("/api/release/ssh-ca-trust/status")
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "\"items\"") {
		t.Fatalf("body=%s", body)
	}
}
