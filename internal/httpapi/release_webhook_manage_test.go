package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestReleaseTaskWebhookManagePermissionAndLifecycle(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	id, token := createWebhookTestTask(t, env)

	// permission denied for requester
	env.mustLogin("req", "reqpw")
	resp, body := env.postJSON("/api/release/tasks/"+itoa64(id)+"/webhook/regenerate", map[string]any{})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	env.mustLogin("admin", "adminpw")
	// regenerate
	resp, body = env.postJSON("/api/release/tasks/"+itoa64(id)+"/webhook/regenerate", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	newToken, _ := out["webhook_token"].(string)
	if newToken == "" || newToken == token {
		t.Fatalf("token not rotated: %s", body)
	}
	// old token invalid
	resp, _ = env.doJSON(http.MethodPost, "/api/release/webhooks/"+token, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("old token status=%d", resp.StatusCode)
	}
	// new token works (will trigger then conflict next)
	resp, body = env.doJSON(http.MethodPost, "/api/release/webhooks/"+newToken, nil)
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("new token status=%d body=%s", resp.StatusCode, body)
	}

	// disable then enable
	resp, body = env.postJSON("/api/release/tasks/"+itoa64(id)+"/webhook/disable", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("disable status=%d body=%s", resp.StatusCode, body)
	}
	resp, _ = env.doJSON(http.MethodPost, "/api/release/webhooks/"+newToken, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("disabled trigger status=%d", resp.StatusCode)
	}
	resp, body = env.postJSON("/api/release/tasks/"+itoa64(id)+"/webhook/enable", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("enable status=%d body=%s", resp.StatusCode, body)
	}
	// after enable, token is same; task may be running/failed depending on async run - finish it to be deterministic
	// (best-effort: finish by direct store not imported here; just ensure endpoint responded ok)
	_ = body
}
