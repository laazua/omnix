package store

import (
	"sync"
	"testing"
)

func TestLastAdminGuardConcurrentDemote(t *testing.T) {
	db := setupStoreTestDB(t)
	// find admin role and system.permissions role id
	var adminRoleID int64
	if err := db.QueryRow(`SELECT id FROM role WHERE code='admin'`).Scan(&adminRoleID); err != nil {
		t.Fatal(err)
	}
	// create two admin users
	if err := CreateUserWithRoles("a1", "Str0ng!Pass1", []int64{adminRoleID}); err != nil {
		t.Fatal(err)
	}
	if err := CreateUserWithRoles("a2", "Str0ng!Pass1", []int64{adminRoleID}); err != nil {
		t.Fatal(err)
	}
	u1, _ := GetUser("a1")
	u2, _ := GetUser("a2")
	if u1 == nil || u2 == nil {
		t.Fatal("users missing")
	}

	// concurrently remove admin role from both (demote to no roles)
	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	go func() { defer wg.Done(); errs[0] = UpdateUser(u1.ID, "", nil) }()
	go func() { defer wg.Done(); errs[1] = UpdateUser(u2.ID, "", nil) }()
	wg.Wait()

	success := 0
	for _, err := range errs {
		if err == nil {
			success++
		}
	}
	// at least one must fail so that one admin remains
	if success == 2 {
		t.Fatalf("both demotions succeeded, last-admin guard failed: %v", errs)
	}
	n, err := CountUsersWithPermission("system.permissions")
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 {
		t.Fatalf("no admin users left")
	}
}
