package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"omnix/internal/store"
)

func TestReleaseLogScopeSeparation(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	credID, err := store.CreateReleaseCredential("log-cred", "kubernetes", "password", "", 0, "dummy-secret", "{}")
	if err != nil {
		t.Fatal(err)
	}
	taskID, err := store.CreateReleaseTask("log-task", "kubernetes", credID, 0, nil, map[string]any{"deployment": "demo"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	runID, err := store.CreateReleaseTaskRun(taskID, "log-task", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AppendReleaseTaskRunLog(taskID, runID, "TASK-LOG-MARKER-123"); err != nil {
		t.Fatal(err)
	}

	makeUser := func(code, permCode, password string) {
		t.Helper()
		resp, body := env.postJSON("/api/roles", map[string]any{
			"name": code, "code": code, "permission_ids": []int64{findPermID(t, env, permCode)},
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
			"username": code + "-u", "password": password, "role_ids": []int64{roleID},
		})
		if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
			t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
		}
	}

	makeUser("logs_only_t", "release.logs", "Str0ng!Pass1")
	makeUser("tasks_only_t", "release.tasks", "Str0ng!Pass1")

	env.mustLogin("logs_only_t-u", "Str0ng!Pass1")
	resp, body := env.get("/api/release/tasks")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "log-task") {
		t.Fatalf("logs-only list status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.get("/api/release/tasks/" + itoa64(taskID))
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "TASK-LOG-MARKER-123") || !strings.Contains(body, "log_text") {
		t.Fatalf("logs-only detail status=%d body=%s", resp.StatusCode, body)
	}
	resp, _ = env.postJSON("/api/release/tasks", map[string]any{
		"name": "nope", "type": "kubernetes", "credential_id": credID, "config": map[string]any{},
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("logs-only create task status=%d", resp.StatusCode)
	}

	env.mustLogin("tasks_only_t-u", "Str0ng!Pass1")
	resp, body = env.get("/api/release/tasks")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "log-task") {
		t.Fatalf("tasks-only list status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.get("/api/release/tasks/" + itoa64(taskID))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("tasks-only detail status=%d body=%s", resp.StatusCode, body)
	}
	if strings.Contains(body, "TASK-LOG-MARKER-123") {
		t.Fatalf("tasks-only detail leaked log: %s", body)
	}
}
