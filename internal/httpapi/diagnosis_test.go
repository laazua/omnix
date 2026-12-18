package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"omnix/internal/store"
)

func createTestResource(t *testing.T, env *testEnv, name, ip string) int64 {
	t.Helper()
	resp, body := env.postJSON("/api/resources", resourcePayload(name, map[string]any{"ip": ip}))
	if resp.StatusCode != 201 {
		t.Fatalf("resource status=%d body=%s", resp.StatusCode, body)
	}
	var res struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &res)
	if res.ID == 0 {
		t.Fatalf("resource id missing: %s", body)
	}
	return res.ID
}

func TestDiagnosisConnectionCRUDAPI(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/release/credentials", map[string]any{"name": "ssh-pw", "type": "ssh", "auth_type": "password", "username": "root", "port": 22, "secret": "pw"})
	if resp.StatusCode != 201 {
		t.Fatalf("cred status=%d body=%s", resp.StatusCode, body)
	}
	var cred struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &cred)
	resp, body = env.postJSON("/api/resources", resourcePayload("host-1", map[string]any{"ip": "10.0.0.8"}))
	if resp.StatusCode != 201 {
		t.Fatalf("resource status=%d body=%s", resp.StatusCode, body)
	}
	var res struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &res)
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "c1", "type": "ssh", "credential_id": cred.ID, "resource_ids": []int64{res.ID}})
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

	resp, body = env.postJSON("/api/resources", resourcePayload("host-1", map[string]any{"ip": "10.0.0.1"}))
	if resp.StatusCode != 201 {
		t.Fatalf("resource status=%d body=%s", resp.StatusCode, body)
	}
	var res struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &res)

	// bind credential, no secret copy
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "c1", "type": "ssh", "credential_id": created.ID, "resource_ids": []int64{res.ID}})
	if resp.StatusCode != 200 {
		t.Fatalf("conn status=%d body=%s", resp.StatusCode, body)
	}

	// all SSH auth types are accepted and listed
	resp, body = env.postJSON("/api/release/credentials", map[string]any{"name": "ssh-cert", "type": "ssh", "auth_type": "ssh_cert", "username": "root", "port": 22, "secret": "key-cert"})
	if resp.StatusCode != 201 {
		t.Fatalf("cert cred status=%d body=%s", resp.StatusCode, body)
	}
	var cert struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &cert)
	resp, body = env.postJSON("/api/release/credentials", map[string]any{"name": "ca", "type": "ssh", "auth_type": "ssh_ca_agent", "username": "root", "meta_json": `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`})
	if resp.StatusCode != 201 {
		t.Fatalf("ca cred status=%d body=%s", resp.StatusCode, body)
	}
	var ca struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &ca)
	resp, body = env.get("/api/diagnosis/credential-options?type=ssh")
	if resp.StatusCode != 200 {
		t.Fatalf("options status=%d body=%s", resp.StatusCode, body)
	}
	for _, name := range []string{"ssh-pw", "ssh-cert", "ca"} {
		if !strings.Contains(string(body), name) {
			t.Fatalf("ssh options missing %s: %s", name, body)
		}
	}
	if strings.Contains(string(body), `"secret"`) {
		t.Fatalf("options leaked secret: %s", body)
	}
	resp, body = env.postJSON("/api/release/credentials", map[string]any{"name": "k8s-cred", "type": "kubernetes", "secret": "apiVersion: v1"})
	if resp.StatusCode != 201 {
		t.Fatalf("k8s cred status=%d body=%s", resp.StatusCode, body)
	}
	var k8s struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &k8s)
	resp, body = env.get("/api/diagnosis/credential-options?type=kubernetes")
	if resp.StatusCode != 200 || !strings.Contains(string(body), "k8s-cred") || strings.Contains(string(body), "ssh-pw") {
		t.Fatalf("k8s options status=%d body=%s", resp.StatusCode, body)
	}

	resID := createTestResource(t, env, "host-bind", "10.0.0.2")
	// ssh_cert and ssh_ca_agent credentials can be bound
	for i, credID := range []int64{cert.ID, ca.ID} {
		resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "ssh-conn-" + string(rune('a'+i)), "type": "ssh", "credential_id": credID, "resource_ids": []int64{resID}})
		if resp.StatusCode != 200 {
			t.Fatalf("bind cred %d status=%d body=%s", credID, resp.StatusCode, body)
		}
	}

	// credential type mismatch is rejected
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "bad", "type": "ssh", "credential_id": k8s.ID, "resource_ids": []int64{resID}})
	if resp.StatusCode == 200 {
		t.Fatalf("expected rejection, body=%s", body)
	}
}

func TestDiagnosisCAFailureDoesNotCreateRun(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	t.Setenv("OMNIX_CA_SIGN_TIMEOUT_SECONDS", "1")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.putJSON("/api/diagnosis/model", map[string]any{"base_url": "https://api.example.com/v1", "model": "gpt-x", "api_key": "k"})
	if resp.StatusCode != 200 {
		t.Fatalf("model status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.postJSON("/api/release/credentials", map[string]any{"name": "ca", "type": "ssh", "auth_type": "ssh_ca_agent", "username": "root", "meta_json": `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`})
	if resp.StatusCode != 201 {
		t.Fatalf("ca cred status=%d body=%s", resp.StatusCode, body)
	}
	var ca struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &ca)
	resID := createTestResource(t, env, "host-ca", "10.0.0.2")
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "ca-conn", "type": "ssh", "credential_id": ca.ID, "resource_ids": []int64{resID}})
	if resp.StatusCode != 200 {
		t.Fatalf("conn status=%d body=%s", resp.StatusCode, body)
	}
	var conn struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &conn)
	resp, body = env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": conn.ID, "symptom": "cpu high"})
	if resp.StatusCode != 400 || !strings.Contains(body, "SSH CA 签发失败") {
		t.Fatalf("run status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.get("/api/diagnosis/runs")
	if resp.StatusCode != 200 || strings.Contains(string(body), `"id":`) {
		t.Fatalf("run should not be created: status=%d body=%s", resp.StatusCode, body)
	}
}

func TestDiagnosisModelTestAPI(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": "ok"}}},
		})
	}))
	defer srv.Close()

	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	// 未配置时直接测试应失败
	resp, body := env.postJSON("/api/diagnosis/model/test", map[string]any{"base_url": "", "model": ""})
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// 成功（使用请求中的配置，不依赖已存 key）
	resp, body = env.postJSON("/api/diagnosis/model/test", map[string]any{"base_url": srv.URL, "model": "gpt-x", "api_key": "k"})
	if resp.StatusCode != 200 || strings.Contains(body, "\"api_key\"") || !strings.Contains(body, "测试成功") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// 保存配置后，不传 key 也可测试（回退已存 key）
	resp, body = env.putJSON("/api/diagnosis/model", map[string]any{"base_url": srv.URL, "model": "gpt-x", "api_key": "saved-key"})
	if resp.StatusCode != 200 {
		t.Fatalf("save status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.postJSON("/api/diagnosis/model/test", map[string]any{})
	if resp.StatusCode != 200 || strings.Contains(body, "saved-key") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestDiagnosisConnectionTestAPIPermission(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.get("/api/permissions")
	if resp.StatusCode != 200 {
		t.Fatalf("perms %d %s", resp.StatusCode, body)
	}
	var p struct {
		Items []struct {
			ID   int64  `json:"id"`
			Code string `json:"code"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatal(err)
	}
	var homeID int64
	for _, it := range p.Items {
		if it.Code == "home" {
			homeID = it.ID
		}
	}
	resp, body = env.postJSON("/api/roles", map[string]any{"name": "homeonly3", "code": "homeonly3", "permission_ids": []int64{homeID}})
	if resp.StatusCode != 201 {
		t.Fatalf("role status=%d body=%s", resp.StatusCode, body)
	}
	var role struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &role)
	rid := role.ID
	if rid == 0 {
		var wrap struct {
			Role struct {
				ID int64 `json:"id"`
			} `json:"role"`
		}
		_ = json.Unmarshal([]byte(body), &wrap)
		rid = wrap.Role.ID
	}
	resp, body = env.postJSON("/api/users", map[string]any{"username": "noconn", "password": "Pass12345!", "role_ids": []int64{rid}})
	if resp.StatusCode != 201 {
		t.Fatalf("user status=%d body=%s", resp.StatusCode, body)
	}
	env.mustLogin("noconn", "Pass12345!")
	resp, body = env.postJSON("/api/diagnosis/connections/1/test", map[string]any{})
	if resp.StatusCode != 403 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestDiagnosisConnectionTestAPIFailures(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	// SSH bad host -> clear failure
	resp, body := env.postJSON("/api/release/credentials", map[string]any{"name": "ssh-bad", "type": "ssh", "auth_type": "password", "username": "root", "port": 1, "secret": "pw"})
	if resp.StatusCode != 201 {
		t.Fatalf("cred status=%d body=%s", resp.StatusCode, body)
	}
	var cred struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &cred)
	resID := createTestResource(t, env, "host-badssh", "127.0.0.1")
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "badssh", "type": "ssh", "credential_id": cred.ID, "resource_ids": []int64{resID}})
	if resp.StatusCode != 200 {
		t.Fatalf("conn status=%d body=%s", resp.StatusCode, body)
	}
	var conn struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &conn)
	resp, body = env.postJSON("/api/diagnosis/connections/"+fmt.Sprintf("%d", conn.ID)+"/test", map[string]any{})
	if resp.StatusCode != 400 || !strings.Contains(body, "SSH") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// K8s bad kubeconfig -> failure
	resp, body = env.postJSON("/api/release/credentials", map[string]any{"name": "k8s-bad", "type": "kubernetes", "secret": "not-a-kubeconfig"})
	if resp.StatusCode != 201 {
		t.Fatalf("k8s cred status=%d body=%s", resp.StatusCode, body)
	}
	var kcred struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &kcred)
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "badk8s", "type": "k8s", "credential_id": kcred.ID})
	if resp.StatusCode != 200 {
		t.Fatalf("k8s conn status=%d body=%s", resp.StatusCode, body)
	}
	var kconn struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &kconn)
	resp, body = env.postJSON("/api/diagnosis/connections/"+fmt.Sprintf("%d", kconn.ID)+"/test", map[string]any{})
	if resp.StatusCode != 400 || !strings.Contains(strings.ToLower(body), "k8s") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestDiagnosisConnectionTestCAVaultFailure(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	t.Setenv("OMNIX_CA_SIGN_TIMEOUT_SECONDS", "1")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/release/credentials", map[string]any{"name": "ca", "type": "ssh", "auth_type": "ssh_ca_agent", "username": "root", "meta_json": `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`})
	if resp.StatusCode != 201 {
		t.Fatalf("ca cred status=%d body=%s", resp.StatusCode, body)
	}
	var ca struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &ca)
	resID := createTestResource(t, env, "host-ca3", "10.0.0.2")
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "ca-conn", "type": "ssh", "credential_id": ca.ID, "resource_ids": []int64{resID}})
	if resp.StatusCode != 200 {
		t.Fatalf("conn status=%d body=%s", resp.StatusCode, body)
	}
	var conn struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &conn)
	resp, body = env.postJSON("/api/diagnosis/connections/"+fmt.Sprintf("%d", conn.ID)+"/test", map[string]any{})
	if resp.StatusCode != 400 || !strings.Contains(body, "SSH CA 签发失败") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if strings.Contains(strings.ToLower(body), "password") && strings.Contains(strings.ToLower(body), "fallback") {
		t.Fatalf("should not downgrade: %s", body)
	}
}

func TestDiagnosisModelTestAPIPermission(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.get("/api/permissions")
	if resp.StatusCode != 200 {
		t.Fatalf("perms %d %s", resp.StatusCode, body)
	}
	var p struct {
		Items []struct {
			ID   int64  `json:"id"`
			Code string `json:"code"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &p); err != nil {
		t.Fatal(err)
	}
	var homeID int64
	for _, it := range p.Items {
		if it.Code == "home" {
			homeID = it.ID
		}
	}
	resp, body = env.postJSON("/api/roles", map[string]any{"name": "homeonly2", "code": "homeonly2", "permission_ids": []int64{homeID}})
	if resp.StatusCode != 201 {
		t.Fatalf("role status=%d body=%s", resp.StatusCode, body)
	}
	var role struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &role)
	rid := role.ID
	if rid == 0 {
		var wrap struct {
			Role struct {
				ID int64 `json:"id"`
			} `json:"role"`
		}
		_ = json.Unmarshal([]byte(body), &wrap)
		rid = wrap.Role.ID
	}
	resp, body = env.postJSON("/api/users", map[string]any{"username": "nomodel", "password": "Pass12345!", "role_ids": []int64{rid}})
	if resp.StatusCode != 201 {
		t.Fatalf("user status=%d body=%s", resp.StatusCode, body)
	}
	env.mustLogin("nomodel", "Pass12345!")
	resp, body = env.postJSON("/api/diagnosis/model/test", map[string]any{"base_url": "http://127.0.0.1:1", "model": "x", "api_key": "k"})
	if resp.StatusCode != 403 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestDiagnosisConnectionResourceDrivenNoManualHost(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	resp, body := env.postJSON("/api/resources", resourcePayload("host-1", map[string]any{"ip": "10.0.0.8"}))
	if resp.StatusCode != 201 {
		t.Fatalf("resource status=%d body=%s", resp.StatusCode, body)
	}
	var res struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &res)

	resp, body = env.postJSON("/api/release/credentials", map[string]any{"name": "ssh", "type": "ssh", "auth_type": "password", "username": "root", "port": 2222, "secret": "pw"})
	if resp.StatusCode != 201 {
		t.Fatalf("cred status=%d body=%s", resp.StatusCode, body)
	}
	var cred struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &cred)

	// resource-driven: no host/port/username
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "c-res", "type": "ssh", "credential_id": cred.ID, "resource_ids": []int64{res.ID}})
	if resp.StatusCode != 200 {
		t.Fatalf("conn status=%d body=%s", resp.StatusCode, body)
	}

	// manual mode is rejected for create
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "c-manual", "type": "ssh", "host": "1.2.3.4", "port": 22, "username": "root", "secret": "pw"})
	if resp.StatusCode != 400 || !strings.Contains(body, "主机资源") {
		t.Fatalf("manual conn should be rejected status=%d body=%s", resp.StatusCode, body)
	}

	// manual mode also rejected for update
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "c-res2", "type": "ssh", "credential_id": cred.ID, "resource_ids": []int64{res.ID}})
	if resp.StatusCode != 200 {
		t.Fatalf("conn status=%d body=%s", resp.StatusCode, body)
	}
	var created2 struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &created2)
	resp, body = env.putJSON(fmt.Sprintf("/api/diagnosis/connections/%d", created2.ID), map[string]any{"name": "c-res2", "type": "ssh", "host": "1.2.3.4", "port": 22, "username": "root", "credential_id": cred.ID})
	if resp.StatusCode != 400 || !strings.Contains(body, "主机资源") {
		t.Fatalf("manual update should be rejected status=%d body=%s", resp.StatusCode, body)
	}

	// legacy no-resource connection remains viewable/executable (compat A)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO diagnosis_connection(name,type,host,port,username,kube_context,secret_cipher,secret_nonce,credential_id,created_at,updated_at) VALUES('legacy','ssh','127.0.0.1',22,'root','', '', '', 0, '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	var legacyID int64
	if err := db.QueryRow(`SELECT id FROM diagnosis_connection WHERE name='legacy' ORDER BY id DESC LIMIT 1`).Scan(&legacyID); err != nil {
		t.Fatal(err)
	}
	conn, err := store.GetDiagnosisConnection(legacyID)
	if err != nil || conn == nil {
		t.Fatalf("legacy conn not readable err=%v", err)
	}
	if len(conn.ResourceIDs) != 0 {
		t.Fatalf("legacy should have no resources: %+v", conn.ResourceIDs)
	}
	auth, err := store.ResolveDiagnosisConnectionAuth(conn, nil)
	if err != nil {
		t.Fatalf("legacy resolve err=%v", err)
	}
	if auth.Host != "127.0.0.1" || auth.Username != "root" || auth.Port != 22 {
		t.Fatalf("legacy auth mismatch: %+v", auth)
	}
}
