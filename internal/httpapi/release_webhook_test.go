package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"omnix/internal/store"
)

func createWebhookTestTask(t *testing.T, env *testEnv) (int64, string) {
	t.Helper()
	resp, body := env.postJSON("/api/release/credentials", map[string]any{
		"name": "cred-wh", "type": "ssh", "auth_type": "password", "username": "root", "port": 22, "secret": "pw",
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create cred status=%d body=%s", resp.StatusCode, body)
	}
	var cred map[string]any
	if err := json.Unmarshal([]byte(body), &cred); err != nil {
		t.Fatal(err)
	}
	credID := int64(cred["id"].(float64))
	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "deploy-wh", "type": "ansible_host", "credential_id": credID,
		"resource_ids": []int64{},
		"config":       map[string]any{"playbook": "a.yml"},
	})
	// resource_ids required for ansible_host; create a resource
	rid, _, err := store.CreateResource(map[string]string{"name": "h1", "type": "云主机", "status": "在用", "owner": "ops", "department": "it", "ip": "127.0.0.1"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "deploy-wh", "type": "ansible_host", "credential_id": credID,
		"resource_ids": []int64{rid},
		"config":       map[string]any{"playbook": "a.yml"},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create task status=%d body=%s", resp.StatusCode, body)
	}
	var task map[string]any
	if err := json.Unmarshal([]byte(body), &task); err != nil {
		t.Fatal(err)
	}
	id := int64(task["id"].(float64))
	resp, body = env.get("/api/release/tasks/" + itoa64(id))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", resp.StatusCode, body)
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(body), &detail); err != nil {
		t.Fatal(err)
	}
	token, _ := detail["webhook_token"].(string)
	if token == "" {
		t.Fatalf("missing webhook_token: %s", body)
	}
	return id, token
}

func TestReleaseWebhookTriggerSuccessAndConflict(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	id, token := createWebhookTestTask(t, env)

	// conflict when already running
	if _, err := store.MarkReleaseTaskRunning(id); err != nil {
		t.Fatal(err)
	}
	resp, body := env.doJSON(http.MethodPost, "/api/release/webhooks/"+token, nil)
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// reset to pending-like runnable state by finishing then allowing rerun
	if err := store.FinishReleaseTaskRun(id, 0, "failed", "x"); err != nil {
		t.Fatal(err)
	}
	// success (no session/csrf needed)
	resp, body = env.doJSON(http.MethodPost, "/api/release/webhooks/"+token, nil)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if int64(out["task_id"].(float64)) != id || out["ok"] != true {
		t.Fatalf("body=%s", body)
	}
}

func TestReleaseWebhookTriggerInvalidDisabledAndMethod(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	id, token := createWebhookTestTask(t, env)

	// invalid token
	resp, body := env.doJSON(http.MethodPost, "/api/release/webhooks/not-a-real-token", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// disable via store (management API tested separately)
	if _, err := store.SetReleaseTaskWebhookEnabled(id, false); err != nil {
		t.Fatal(err)
	}
	resp, body = env.doJSON(http.MethodPost, "/api/release/webhooks/"+token, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("disabled status=%d body=%s", resp.StatusCode, body)
	}

	// method not allowed (GET)
	resp, _ = env.doJSON(http.MethodGet, "/api/release/webhooks/"+token, nil)
	if resp.StatusCode != http.StatusMethodNotAllowed && resp.StatusCode != http.StatusNotFound {
		t.Fatalf("method status=%d", resp.StatusCode)
	}
}
