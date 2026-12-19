package store

import (
	"testing"

	"omnix/internal/domain"
)

func TestLastAdminProtectionOnDelete(t *testing.T) {
	db := setupStoreTestDB(t)
	// bootstrap creates admin in tests sometimes; ensure there is an admin user
	_ = db
	// find admin role
	var adminRoleID int64
	if err := db.QueryRow(`SELECT id FROM role WHERE code='admin'`).Scan(&adminRoleID); err != nil {
		t.Fatalf("admin role: %v", err)
	}
	// create single admin user
	if err := CreateUserWithRoles("admin1", "Str0ng!Pass1", []int64{adminRoleID}); err != nil {
		t.Fatal(err)
	}
	u, err := GetUser("admin1")
	if err != nil || u == nil {
		t.Fatal(err)
	}
	// deleting last admin should fail
	if err := DeleteUser(u.ID); err == nil {
		t.Fatal("expected error")
	} else if _, ok := err.(*domain.ValidationError); !ok {
		t.Fatalf("err=%T %v", err, err)
	}

	// add second admin, then deleting first should work
	if err := CreateUserWithRoles("admin2", "Str0ng!Pass1", []int64{adminRoleID}); err != nil {
		t.Fatal(err)
	}
	if err := DeleteUser(u.ID); err != nil {
		t.Fatalf("delete non-last admin: %v", err)
	}
}
