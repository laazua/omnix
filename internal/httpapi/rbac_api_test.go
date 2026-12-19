package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func meResp(t *testing.T, env *testEnv) map[string]any {
	t.Helper()
	resp, body := env.get("/api/me")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("/api/me status=%d body=%s", resp.StatusCode, body)
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("me json: %v", err)
	}
	return out
}

func TestMeReturnsRolesAndPermissions(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	out := meResp(t, env)
	user := out["user"].(map[string]any)
	perms, _ := user["permissions"].([]any)
	if len(perms) == 0 {
		t.Fatalf("expected permissions, got %v", user)
	}
	roles, _ := user["roles"].([]any)
	if len(roles) == 0 || roles[0] != "admin" {
		t.Fatalf("expected admin role, got %v", user)
	}
}

func TestPermissionGuardBlocksUnauthorized(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/roles", map[string]any{
		"name": "只读首页", "code": "home_only", "permission_ids": []int64{},
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create role status=%d body=%s", resp.StatusCode, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &created)

	resp, body = env.postJSON("/api/users", map[string]any{
		"username": "limited", "password": "Str0ng!Pass1", "role_ids": []int64{created.ID},
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}

	env.mustLogin("limited", "Str0ng!Pass1")
	if resp, _ := env.get("/api/resources"); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("resources status=%d, want 403", resp.StatusCode)
	}
	if resp, _ := env.get("/api/users"); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("users status=%d, want 403", resp.StatusCode)
	}
	if resp, _ := env.get("/api/home"); resp.StatusCode == http.StatusForbidden {
		t.Fatal("unexpected 403 for home")
	}
}

func TestRoleCRUDAndPermissionBinding(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	resp, body := env.get("/api/permissions")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("permissions status=%d body=%s", resp.StatusCode, body)
	}
	var perms struct {
		Items []struct {
			ID   int64  `json:"id"`
			Code string `json:"code"`
		} `json:"items"`
	}
	_ = json.Unmarshal([]byte(body), &perms)
	var homeID int64
	for _, p := range perms.Items {
		if p.Code == "home" {
			homeID = p.ID
		}
	}
	if homeID == 0 {
		t.Fatal("home permission missing")
	}

	resp, body = env.postJSON("/api/roles", map[string]any{
		"name": "测试", "code": "tester", "description": "d", "permission_ids": []int64{homeID},
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create role status=%d body=%s", resp.StatusCode, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &created)

	resp, body = env.get("/api/roles")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list roles status=%d body=%s", resp.StatusCode, body)
	}
	var roles struct {
		Items []struct {
			ID            int64   `json:"id"`
			Code          string  `json:"code"`
			PermissionIDs []int64 `json:"permission_ids"`
		} `json:"items"`
	}
	_ = json.Unmarshal([]byte(body), &roles)
	found := false
	for _, r := range roles.Items {
		if r.ID == created.ID {
			found = true
			if len(r.PermissionIDs) != 1 || r.PermissionIDs[0] != homeID {
				t.Fatalf("permission_ids=%v", r.PermissionIDs)
			}
		}
	}
	if !found {
		t.Fatal("created role missing")
	}

	resp, body = env.putJSON("/api/roles/"+itoa(created.ID), map[string]any{
		"name": "测试2", "permission_ids": []int64{},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update role status=%d body=%s", resp.StatusCode, body)
	}
	if resp, body := env.del("/api/roles/" + itoa(created.ID)); resp.StatusCode != http.StatusOK {
		t.Fatalf("delete role status=%d body=%s", resp.StatusCode, body)
	}
}

func TestPermissionCRUDCodeEditable(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/permissions", map[string]any{
		"code": "test.read", "name": "测试读", "type": "page", "sort": 99,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create permission status=%d body=%s", resp.StatusCode, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &created)

	resp, body = env.putJSON("/api/permissions/"+itoa(created.ID), map[string]any{
		"code": "test.write", "name": "改名", "type": "page", "sort": 98,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("code change status=%d body=%s", resp.StatusCode, body)
	}
	resp, body = env.postJSON("/api/permissions", map[string]any{
		"code": "test.other", "name": "其他", "type": "page", "sort": 97,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create other status=%d body=%s", resp.StatusCode, body)
	}
	var other struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal([]byte(body), &other)
	resp, body = env.putJSON("/api/permissions/"+itoa(other.ID), map[string]any{
		"code": "test.write", "name": "其他", "type": "page", "sort": 97,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("dup code status=%d body=%s", resp.StatusCode, body)
	}
	if resp, body := env.del("/api/permissions/" + itoa(created.ID)); resp.StatusCode != http.StatusOK {
		t.Fatalf("delete permission status=%d body=%s", resp.StatusCode, body)
	}
	if resp, body := env.del("/api/permissions/" + itoa(other.ID)); resp.StatusCode != http.StatusOK {
		t.Fatalf("delete permission status=%d body=%s", resp.StatusCode, body)
	}

	// system.permissions is protected
	resp, body = env.get("/api/permissions")
	var perms struct {
		Items []struct {
			ID   int64  `json:"id"`
			Code string `json:"code"`
		} `json:"items"`
	}
	_ = json.Unmarshal([]byte(body), &perms)
	for _, p := range perms.Items {
		if p.Code == "system.permissions" {
			if resp, body := env.del("/api/permissions/" + itoa(p.ID)); resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("delete system.permissions status=%d body=%s", resp.StatusCode, body)
			}
		}
	}
}

func TestUserMultiRoleUpdateDeleteAndLockout(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	resp, body := env.get("/api/roles")
	var roles struct {
		Items []struct {
			ID   int64  `json:"id"`
			Code string `json:"code"`
		} `json:"items"`
	}
	_ = json.Unmarshal([]byte(body), &roles)
	idByCode := map[string]int64{}
	for _, r := range roles.Items {
		idByCode[r.Code] = r.ID
	}

	resp, body = env.postJSON("/api/users", map[string]any{
		"username": "alice", "password": "Str0ng!Pass1", "role_ids": []int64{idByCode["ops"], idByCode["requester"]},
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}

	resp, body = env.get("/api/users")
	var users struct {
		Items []struct {
			ID       int64   `json:"id"`
			Username string  `json:"username"`
			RoleIDs  []int64 `json:"role_ids"`
		} `json:"items"`
	}
	_ = json.Unmarshal([]byte(body), &users)
	var aliceID int64
	for _, u := range users.Items {
		if u.Username == "alice" {
			aliceID = u.ID
			if len(u.RoleIDs) != 2 {
				t.Fatalf("alice role_ids=%v", u.RoleIDs)
			}
		}
	}
	if aliceID == 0 {
		t.Fatal("alice missing")
	}

	resp, body = env.putJSON("/api/users/"+itoa(aliceID), map[string]any{"role_ids": []int64{idByCode["requester"]}})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update user status=%d body=%s", resp.StatusCode, body)
	}
	if resp, body := env.del("/api/users/" + itoa(aliceID)); resp.StatusCode != http.StatusOK {
		t.Fatalf("delete user status=%d body=%s", resp.StatusCode, body)
	}

	// 最后一个管理员不能被删除或去权
	var adminID int64
	for _, u := range users.Items {
		if u.Username == "admin" {
			adminID = u.ID
		}
	}
	if resp, body := env.del("/api/users/" + itoa(adminID)); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("self delete status=%d body=%s", resp.StatusCode, body)
	}
	if resp, body := env.putJSON("/api/users/"+itoa(adminID), map[string]any{"role_ids": []int64{idByCode["requester"]}}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("lockout update status=%d body=%s", resp.StatusCode, body)
	}
	if resp, body := env.del("/api/roles/" + itoa(idByCode["admin"])); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("lockout role delete status=%d body=%s", resp.StatusCode, body)
	}
}
