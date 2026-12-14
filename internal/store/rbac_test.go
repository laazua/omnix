package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func setupStoreTestDB(t *testing.T) *sql.DB {
	t.Helper()
	DBPath = filepath.Join(t.TempDir(), "test.db")
	DBDriver = "sqlite"
	DBDSN = ""
	if err := InitDB(); err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	db, err := Open()
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = CloseDB() })
	return db
}

func TestMigrateRBACSeedsAndBackfill(t *testing.T) {
	db := setupStoreTestDB(t)
	// seeded roles
	var n int
	if err := db.QueryRow(`SELECT COUNT(1) FROM role WHERE code IN ('admin','ops','requester')`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("expected 3 roles, got %d", n)
	}
	// seeded permissions
	if err := db.QueryRow(`SELECT COUNT(1) FROM permission WHERE code='system.users'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected system.users permission")
	}
	// create a legacy-style user then backfill
	if _, err := db.Exec(`INSERT INTO "user" (username,password_hash,role) VALUES ('u1','h','ops')`); err != nil {
		t.Fatal(err)
	}
	if err := backfillUserRoles(db); err != nil {
		t.Fatal(err)
	}
	var code string
	if err := db.QueryRow(`SELECT r.code FROM role r JOIN user_role ur ON ur.role_id=r.id JOIN user u ON u.id=ur.user_id WHERE u.username='u1'`).Scan(&code); err != nil {
		t.Fatal(err)
	}
	if code != "ops" {
		t.Fatalf("expected ops, got %s", code)
	}
	// idempotent
	if err := MigrateRBAC(db); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM user_role ur JOIN user u ON u.id=ur.user_id WHERE u.username='u1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1 binding, got %d", n)
	}
}

func TestMigrateRBACIdempotent(t *testing.T) {
	_ = setupStoreTestDB(t)
	if err := InitDB(); err != nil {
		t.Fatalf("second InitDB: %v", err)
	}
}

func TestRBACRoleAndPermissionCRUD(t *testing.T) {
	db := setupStoreTestDB(t)
	rid, err := CreateRole("测试角色", "tester", "测试用")
	if err != nil {
		t.Fatal(err)
	}
	role, err := GetRole(rid)
	if err != nil || role == nil || role.Code != "tester" {
		t.Fatalf("role: %+v %v", role, err)
	}
	if err := UpdateRole(rid, "测试角色2", "更新"); err != nil {
		t.Fatal(err)
	}
	role, _ = GetRole(rid)
	if role.Name != "测试角色2" {
		t.Fatalf("name = %s", role.Name)
	}
	if _, err := CreateRole("dup", "tester", ""); err == nil {
		t.Fatal("expected duplicate role error")
	}

	pid, err := CreatePermission("test.read", "测试读", "page", sql.NullInt64{}, 99)
	if err != nil {
		t.Fatal(err)
	}
	if err := UpdatePermission(pid, "测试读2", "page", sql.NullInt64{}, 98); err != nil {
		t.Fatal(err)
	}
	p, _ := GetPermission(pid)
	if p.Name != "测试读2" || p.Code != "test.read" {
		t.Fatalf("permission: %+v", p)
	}
	if _, err := CreatePermission("test.read", "dup", "page", sql.NullInt64{}, 0); err == nil {
		t.Fatal("expected duplicate permission error")
	}

	if err := SetRolePermissions(rid, []int64{pid}); err != nil {
		t.Fatal(err)
	}
	ids, err := GetRolePermissionIDs(rid)
	if err != nil || len(ids) != 1 || ids[0] != pid {
		t.Fatalf("ids=%v err=%v", ids, err)
	}
	if err := DeletePermission(pid); err != nil {
		t.Fatal(err)
	}
	if ids, _ := GetRolePermissionIDs(rid); len(ids) != 0 {
		t.Fatalf("expected bindings removed, got %v", ids)
	}
	if err := DeleteRole(rid); err != nil {
		t.Fatal(err)
	}
	if role, _ := GetRole(rid); role != nil {
		t.Fatal("role not deleted")
	}
	_ = db
}

func TestRBACUserRolesAndPermissionUnion(t *testing.T) {
	_ = setupStoreTestDB(t)
	if err := CreateUserWithRoles("multi", "pw", []int64{}); err != nil {
		t.Fatal(err)
	}
	u, err := GetUser("multi")
	if err != nil || u == nil {
		t.Fatalf("user: %v %v", u, err)
	}
	// requester gives home/resource.*; ops adds release/assistant
	ops, _ := GetRoleByCode("ops")
	req, _ := GetRoleByCode("requester")
	if err := SetUserRoles(u.ID, []int64{req.ID, ops.ID}); err != nil {
		t.Fatal(err)
	}
	codes, err := ListUserPermissionCodes(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	has := map[string]bool{}
	for _, c := range codes {
		has[c] = true
	}
	if !has["home"] || !has["resource.list"] || !has["release.tasks"] || !has["assistant"] {
		t.Fatalf("missing union permissions: %v", codes)
	}
	ok, err := UserHasPermission(u.ID, "release.tasks")
	if err != nil || !ok {
		t.Fatalf("UserHasPermission: %v %v", ok, err)
	}
	n, err := CountUsersWithPermission("release.tasks")
	if err != nil || n != 1 {
		t.Fatalf("count = %d err=%v", n, err)
	}

	// reload user includes roles + permissions
	u2, _ := GetUser("multi")
	if len(u2.Roles) != 2 || len(u2.Permissions) == 0 {
		t.Fatalf("rbac not loaded: %+v", u2)
	}

	if err := UpdateUser(u.ID, "newpw", []int64{req.ID}); err != nil {
		t.Fatal(err)
	}
	if err := DeleteUser(u.ID); err != nil {
		t.Fatal(err)
	}
	if u, _ := GetUser("multi"); u != nil {
		t.Fatal("user not deleted")
	}
}
