package httpapi

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"omnix/internal/caagent"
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

func TestCASignRateLimit(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	t.Setenv("OMNIX_CA_AGENT_TOKEN", "agent-secret")
	t.Setenv("OMNIX_CA_SIGN_RATE_LIMIT", "1")
	resetCASignAuthForTest()
	t.Cleanup(resetCASignAuthForTest)
	env := newTestEnv(t)

	resp, body := doCASignJSON(t, env, "/api/internal/ca-sign/pull", map[string]any{"max": 10}, "agent-secret")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = doCASignJSON(t, env, "/api/internal/ca-sign/pull", map[string]any{"max": 10}, "agent-secret")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestCASignMTLSAuth(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	t.Setenv("OMNIX_CA_AGENT_TOKEN", "")
	dir := t.TempDir()
	rootCert := dir + "/root.crt"
	rootKey := dir + "/root.key"
	cliCertPath := dir + "/cli.crt"
	cliKeyPath := dir + "/cli.key"
	if err := caagent.InitRootCA(rootCert, rootKey, caagent.PKICertOptions{CommonName: "root", Days: 1}); err != nil {
		t.Fatal(err)
	}
	if err := caagent.IssueClientCert(rootCert, rootKey, cliCertPath, cliKeyPath, caagent.PKICertOptions{CommonName: "agent-1", Days: 1}); err != nil {
		t.Fatal(err)
	}
	certPEM, err := os.ReadFile(cliCertPath)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(certPEM)
	cliCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("OMNIX_CA_CLIENT_CA_FILE", rootCert)
	resetCASignAuthForTest()
	t.Cleanup(resetCASignAuthForTest)
	env := newTestEnv(t)

	// no client cert
	req := httptest.NewRequest(http.MethodPost, "/api/internal/ca-sign/pull", bytes.NewReader([]byte(`{"max":1}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	env.server.Config.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	// valid client cert
	req2 := httptest.NewRequest(http.MethodPost, "/api/internal/ca-sign/pull", bytes.NewReader([]byte(`{"max":1}`)))
	req2.Header.Set("Content-Type", "application/json")
	req2.TLS = &tls.ConnectionState{PeerCertificates: []*x509.Certificate{cliCert}}
	w2 := httptest.NewRecorder()
	env.server.Config.Handler.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w2.Code, w2.Body.String())
	}
}

func TestCASignMTLSAndTokenDualFactor(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	t.Setenv("OMNIX_CA_AGENT_TOKEN", "agent-secret")
	dir := t.TempDir()
	rootCert := dir + "/root.crt"
	rootKey := dir + "/root.key"
	cliCertPath := dir + "/cli.crt"
	cliKeyPath := dir + "/cli.key"
	if err := caagent.InitRootCA(rootCert, rootKey, caagent.PKICertOptions{CommonName: "root", Days: 1}); err != nil {
		t.Fatal(err)
	}
	if err := caagent.IssueClientCert(rootCert, rootKey, cliCertPath, cliKeyPath, caagent.PKICertOptions{CommonName: "agent-1", Days: 1}); err != nil {
		t.Fatal(err)
	}
	certPEM, _ := os.ReadFile(cliCertPath)
	block, _ := pem.Decode(certPEM)
	cliCert, _ := x509.ParseCertificate(block.Bytes)

	t.Setenv("OMNIX_CA_CLIENT_CA_FILE", rootCert)
	resetCASignAuthForTest()
	t.Cleanup(resetCASignAuthForTest)
	env := newTestEnv(t)

	// cert ok but missing token -> 401
	req := httptest.NewRequest(http.MethodPost, "/api/internal/ca-sign/pull", bytes.NewReader([]byte(`{"max":1}`)))
	req.Header.Set("Content-Type", "application/json")
	req.TLS = &tls.ConnectionState{PeerCertificates: []*x509.Certificate{cliCert}}
	w := httptest.NewRecorder()
	env.server.Config.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	// cert + token -> ok
	req2 := httptest.NewRequest(http.MethodPost, "/api/internal/ca-sign/pull", bytes.NewReader([]byte(`{"max":1}`)))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer agent-secret")
	req2.TLS = &tls.ConnectionState{PeerCertificates: []*x509.Certificate{cliCert}}
	w2 := httptest.NewRecorder()
	env.server.Config.Handler.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w2.Code, w2.Body.String())
	}
}

func TestCASignMTLSWrongCert(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	t.Setenv("OMNIX_CA_AGENT_TOKEN", "")
	dir := t.TempDir()
	rootA, rootAKey := dir+"/a.crt", dir+"/a.key"
	rootB, rootBKey := dir+"/b.crt", dir+"/b.key"
	cliCertPath, cliKeyPath := dir+"/cli.crt", dir+"/cli.key"
	_ = caagent.InitRootCA(rootA, rootAKey, caagent.PKICertOptions{CommonName: "a", Days: 1})
	_ = caagent.InitRootCA(rootB, rootBKey, caagent.PKICertOptions{CommonName: "b", Days: 1})
	_ = caagent.IssueClientCert(rootB, rootBKey, cliCertPath, cliKeyPath, caagent.PKICertOptions{CommonName: "agent", Days: 1})
	certPEM, _ := os.ReadFile(cliCertPath)
	block, _ := pem.Decode(certPEM)
	cliCert, _ := x509.ParseCertificate(block.Bytes)

	t.Setenv("OMNIX_CA_CLIENT_CA_FILE", rootA)
	resetCASignAuthForTest()
	t.Cleanup(resetCASignAuthForTest)
	env := newTestEnv(t)
	req := httptest.NewRequest(http.MethodPost, "/api/internal/ca-sign/pull", bytes.NewReader([]byte(`{"max":1}`)))
	req.Header.Set("Content-Type", "application/json")
	req.TLS = &tls.ConnectionState{PeerCertificates: []*x509.Certificate{cliCert}}
	w := httptest.NewRecorder()
	env.server.Config.Handler.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestReleaseSignRequestsListAPI(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	// seed data
	if err := store.CreateReleaseSignRequest(store.ReleaseSignRequest{RequestID: "l1", TaskID: 1, CredentialID: 2, Mode: "user", PublicKey: "ssh-ed25519 AAAA", Principals: []string{"deploy"}, TTLSeconds: 300, Status: "pending", RequestedBy: "admin", ExpiresAt: "2099-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateReleaseSignRequest(store.ReleaseSignRequest{RequestID: "l2", TaskID: 2, CredentialID: 2, Mode: "host", PublicKey: "ssh-ed25519 BBBB", Principals: []string{"h1"}, TTLSeconds: 60, Status: "pending", RequestedBy: "admin", ExpiresAt: "2099-01-01T00:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.SubmitReleaseSignResult("l2", "denied", "", "{}", "nope"); err != nil {
		t.Fatal(err)
	}

	resp, body := env.doJSON("GET", "/api/release/sign-requests?status=denied", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if strings.Contains(body, "ssh-ed25519 AAAA") || strings.Contains(body, "ssh-ed25519 BBBB") || strings.Contains(body, "certificate") || strings.Contains(body, "public_key") {
		t.Fatalf("leaked sensitive field: %s", body)
	}
	var got struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items=%v", got.Items)
	}
	if got.Items[0]["request_id"] != "l2" || got.Items[0]["status"] != "denied" {
		t.Fatalf("item=%v", got.Items[0])
	}
	if _, exists := got.Items[0]["certificate"]; exists {
		t.Fatalf("certificate leaked: %v", got.Items[0])
	}
	if _, exists := got.Items[0]["public_key"]; exists {
		t.Fatalf("public_key leaked: %v", got.Items[0])
	}
}

func TestReleaseSignRequestsListAPIPermission(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	resp, _ := env.doJSON("GET", "/api/release/sign-requests", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}
