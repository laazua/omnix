package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestReleaseTaskRequiresReleaseAuthForCredential(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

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

	releaseTasksPerm := findPermID(t, env, "release.tasks")
	resp, body = env.postJSON("/api/roles", map[string]any{
		"name": "仅任务", "code": "task_only", "permission_ids": []int64{releaseTasksPerm},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create role status=%d body=%s", resp.StatusCode, body)
	}
	var roleRes map[string]any
	_ = json.Unmarshal([]byte(body), &roleRes)
	roleObj, _ := roleRes["role"].(map[string]any)
	if roleObj == nil {
		roleObj = roleRes
	}
	roleID := int64(roleObj["id"].(float64))

	resp, body = env.postJSON("/api/users", map[string]any{
		"username": "tasker", "password": "Str0ng!Pass1", "role_ids": []int64{roleID},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}

	env.mustLogin("tasker", "Str0ng!Pass1")
	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "t1", "type": "ansible", "credential_id": credID, "resource_id": 0, "config": map[string]any{},
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.StatusCode, body)
	}
}
