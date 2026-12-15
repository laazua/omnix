package store

import "testing"

func TestAIDiagnosisRBACMigration(t *testing.T) {
	db := setupStoreTestDB(t)
	// simulate old db missing new perms by running migration (setupStoreTestDB already does Migrate+RBAC)
	perms, err := ListPermissions()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"assistant.connection": false, "assistant.model": false, "assistant.run": false}
	for _, p := range perms {
		if _, ok := want[p.Code]; ok {
			want[p.Code] = true
		}
	}
	for k, v := range want {
		if !v {
			t.Fatalf("missing permission %s", k)
		}
	}
	// admin should have them
	var n int
	for code := range want {
		if err := db.QueryRow(`SELECT COUNT(1) FROM role_permission rp JOIN role r ON r.id=rp.role_id JOIN permission p ON p.id=rp.permission_id WHERE r.code='admin' AND p.code=$1`, code).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("admin missing %s", code)
		}
	}
	// ops should have assistant.run but not model
	if err := db.QueryRow(`SELECT COUNT(1) FROM role_permission rp JOIN role r ON r.id=rp.role_id JOIN permission p ON p.id=rp.permission_id WHERE r.code='ops' AND p.code='assistant.run'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatal("ops missing assistant.run")
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM role_permission rp JOIN role r ON r.id=rp.role_id JOIN permission p ON p.id=rp.permission_id WHERE r.code='ops' AND p.code='assistant.model'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("ops should not have assistant.model")
	}
	_ = db
}
