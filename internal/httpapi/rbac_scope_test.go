package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func findRoleID(t *testing.T, env *testEnv, code string) int64 {
	t.Helper()
	resp, body := env.get("/api/roles")
	if resp.StatusCode != 200 {
		t.Fatalf("roles status=%d body=%s", resp.StatusCode, body)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatal(err)
	}
	items, _ := m["items"].([]any)
	for _, it := range items {
		obj, _ := it.(map[string]any)
		if obj["code"] == code {
			return int64(obj["id"].(float64))
		}
	}
	t.Fatalf("role %s not found: %s", code, body)
	return 0
}

func findPermID(t *testing.T, env *testEnv, code string) int64 {
	t.Helper()
	resp, body := env.get("/api/permissions")
	if resp.StatusCode != 200 {
		t.Fatalf("perms status=%d body=%s", resp.StatusCode, body)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		t.Fatal(err)
	}
	items, _ := m["items"].([]any)
	for _, it := range items {
		obj, _ := it.(map[string]any)
		if obj["code"] == code {
			return int64(obj["id"].(float64))
		}
	}
	t.Fatalf("perm %s not found: %s", code, body)
	return 0
}

func TestRBACScope_UserCannotAssignPrivilegedRole(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	sysUsersPerm := findPermID(t, env, "system.users")
	adminRole := findRoleID(t, env, "admin")

	resp, body := env.postJSON("/api/roles", map[string]any{
		"name": "用户管理员", "code": "user_mgr", "permission_ids": []int64{sysUsersPerm},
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
	umRoleID := int64(roleObj["id"].(float64))

	resp, body = env.postJSON("/api/users", map[string]any{
		"username": "um", "password": "Str0ng!Pass1", "role_ids": []int64{umRoleID},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}

	env.mustLogin("um", "Str0ng!Pass1")
	resp, body = env.postJSON("/api/users", map[string]any{
		"username": "evil", "password": "Str0ng!Pass1", "role_ids": []int64{adminRole},
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.StatusCode, body)
	}
}

func TestRBACScope_RoleCannotGrantPermissionsOutsideCaller(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	sysRolesPerm := findPermID(t, env, "system.roles")
	sysPermsPerm := findPermID(t, env, "system.permissions")

	resp, body := env.postJSON("/api/roles", map[string]any{
		"name": "角色管理员", "code": "role_mgr", "permission_ids": []int64{sysRolesPerm},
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
	rmRoleID := int64(roleObj["id"].(float64))

	resp, body = env.postJSON("/api/users", map[string]any{
		"username": "rm", "password": "Str0ng!Pass1", "role_ids": []int64{rmRoleID},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}

	env.mustLogin("rm", "Str0ng!Pass1")
	resp, body = env.putJSON("/api/roles/"+fmt.Sprintf("%d", rmRoleID), map[string]any{
		"name": "角色管理员", "description": "", "permission_ids": []int64{sysRolesPerm, sysPermsPerm},
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.StatusCode, body)
	}
}
