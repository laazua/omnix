package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestResourceReleaseRequiresTicketPermission(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/resources", resourcePayload("vm1", map[string]any{"status": "在用"}))
	if resp.StatusCode != 201 {
		t.Fatalf("create resource status=%d body=%s", resp.StatusCode, body)
	}
	var res map[string]any
	if err := json.Unmarshal([]byte(body), &res); err != nil {
		t.Fatal(err)
	}
	id := int64(res["id"].(float64))

	// role with only resource.list
	resourceList := findPermID(t, env, "resource.list")
	resp, body = env.postJSON("/api/roles", map[string]any{"name": "只读资源", "code": "res_read", "permission_ids": []int64{resourceList}})
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		t.Fatalf("create role status=%d body=%s", resp.StatusCode, body)
	}
	var roleRes map[string]any
	_ = json.Unmarshal([]byte(body), &roleRes)
	roleObj, _ := roleRes["role"].(map[string]any)
	if roleObj == nil {
		roleObj = roleRes
	}
	roleID := int64(roleObj["id"].(float64))
	resp, body = env.postJSON("/api/users", map[string]any{"username": "viewer", "password": "Str0ng!Pass1", "role_ids": []int64{roleID}})
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}

	env.mustLogin("viewer", "Str0ng!Pass1")
	resp, body = env.postJSON(fmt.Sprintf("/api/resources/%d/release", id), map[string]any{})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.StatusCode, body)
	}
}
