package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"omnix/internal/store"
)

func TestReleaseTaskMultiHostCreateAndDetail(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	r1, _, err := store.CreateResource(map[string]string{"name": "h1", "type": "云主机", "status": "在用", "owner": "ops", "department": "it", "ip": "1.1.1.1"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	r2, _, err := store.CreateResource(map[string]string{"name": "h2", "type": "云主机", "status": "在用", "owner": "ops", "department": "it", "ip": "2.2.2.2"}, "admin")
	if err != nil {
		t.Fatal(err)
	}

	resp, body := env.postJSON("/api/release/credentials", map[string]any{
		"name": "cred1", "type": "ssh", "auth_type": "password", "username": "root", "port": 22, "secret": "pw",
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create cred status=%d body=%s", resp.StatusCode, body)
	}
	var credRes map[string]any
	if err := json.Unmarshal([]byte(body), &credRes); err != nil {
		t.Fatal(err)
	}
	credID := int64(credRes["id"].(float64))

	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "deploy", "type": "ansible_host", "credential_id": credID,
		"resource_ids": []int64{r1, r2},
		"config":       map[string]any{"playbook": "a.yml"},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create task status=%d body=%s", resp.StatusCode, body)
	}
	var createRes map[string]any
	if err := json.Unmarshal([]byte(body), &createRes); err != nil {
		t.Fatal(err)
	}
	id := int64(createRes["id"].(float64))

	resp, body = env.get("/api/release/tasks/" + itoa64(id))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", resp.StatusCode, body)
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(body), &detail); err != nil {
		t.Fatal(err)
	}
	ids, ok := detail["resource_ids"].([]any)
	if !ok || len(ids) != 2 || int64(ids[0].(float64)) != r1 || int64(ids[1].(float64)) != r2 {
		t.Fatalf("resource_ids=%v body=%s", detail["resource_ids"], body)
	}
	if int64(detail["resource_id"].(float64)) != r1 {
		t.Fatalf("resource_id=%v", detail["resource_id"])
	}
}

func TestReleaseTaskLegacyResourceIDAccepted(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	r1, _, err := store.CreateResource(map[string]string{"name": "h1", "type": "云主机", "status": "在用", "owner": "ops", "department": "it", "ip": "1.1.1.1"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	resp, body := env.postJSON("/api/release/credentials", map[string]any{
		"name": "cred1", "type": "ssh", "auth_type": "password", "username": "root", "port": 22, "secret": "pw",
	})
	var credRes map[string]any
	_ = json.Unmarshal([]byte(body), &credRes)
	credID := int64(credRes["id"].(float64))

	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "deploy", "type": "ansible_host", "credential_id": credID,
		"resource_id": r1,
		"config":      map[string]any{"playbook": "a.yml"},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var createRes map[string]any
	_ = json.Unmarshal([]byte(body), &createRes)
	id := int64(createRes["id"].(float64))
	resp, body = env.get("/api/release/tasks/" + itoa64(id))
	var detail map[string]any
	_ = json.Unmarshal([]byte(body), &detail)
	ids := detail["resource_ids"].([]any)
	if len(ids) != 1 || int64(ids[0].(float64)) != r1 {
		t.Fatalf("ids=%v body=%s", ids, body)
	}
}

func itoa64(v int64) string {
	return fmtInt64(v)
}

func fmtInt64(v int64) string {
	// small helper to avoid strconv import in test
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [32]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

func TestReleaseTaskInlinePlaybookValidation(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	r1, _, err := store.CreateResource(map[string]string{"name": "h1", "type": "云主机", "status": "在用", "owner": "ops", "department": "it", "ip": "1.1.1.1"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	resp, body := env.postJSON("/api/release/credentials", map[string]any{
		"name": "cred1", "type": "ssh", "auth_type": "password", "username": "root", "port": 22, "secret": "pw",
	})
	var credRes map[string]any
	_ = json.Unmarshal([]byte(body), &credRes)
	credID := int64(credRes["id"].(float64))

	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "deploy-inline", "type": "ansible_host", "credential_id": credID,
		"resource_ids": []int64{r1},
		"config":       map[string]any{"playbook_mode": "inline", "playbook_content": "- hosts: all\n  tasks: []\n"},
	})
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "bad-inline", "type": "ansible_host", "credential_id": credID,
		"resource_ids": []int64{r1},
		"config":       map[string]any{"playbook_mode": "inline", "playbook_content": ":\n  - bad"},
	})
	if resp.StatusCode == 200 || resp.StatusCode == 201 {
		t.Fatalf("expected validation error, got %d body=%s", resp.StatusCode, body)
	}
}

func TestReleasePlaybookFileAPI(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OMNIX_PLAYBOOK_DIR", dir)
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	resp, body := env.putJSON("/api/release/playbooks/deploy.yml", map[string]any{
		"content": "- hosts: all\n  tasks: []\n",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("save status=%d body=%s", resp.StatusCode, body)
	}

	resp, body = env.doJSON("GET", "/api/release/playbooks", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("list status=%d body=%s", resp.StatusCode, body)
	}
	var list struct {
		Items []struct {
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].Name != "deploy.yml" {
		t.Fatalf("list=%s", body)
	}

	resp, body = env.doJSON("GET", "/api/release/playbooks/deploy.yml", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("get status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "hosts: all") {
		t.Fatalf("body=%s", body)
	}

	resp, body = env.putJSON("/api/release/playbooks/../bad.yml", map[string]any{"content": "x"})
	if resp.StatusCode == 200 {
		t.Fatalf("expected bad status, body=%s", body)
	}
}
