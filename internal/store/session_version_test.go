package store

import "testing"

func TestSessionVersionMigrationAndBump(t *testing.T) {
	db := setupStoreTestDB(t)
	var v int64
	if err := db.QueryRow(`SELECT session_version FROM "user" WHERE id=0`).Scan(&v); err == nil {
		t.Fatal("expected no row")
	}
	// create a user via normal path
	if err := CreateUserWithRoles("u1", "Str0ng!Pass1", nil); err != nil {
		t.Fatal(err)
	}
	u, err := GetUser("u1")
	if err != nil || u == nil {
		t.Fatalf("user=%v err=%v", u, err)
	}
	if u.SessionVersion != 1 {
		t.Fatalf("v=%d", u.SessionVersion)
	}
	if err := UpdateUser(u.ID, "N3w!Strong1", nil); err != nil {
		t.Fatal(err)
	}
	u2, _ := GetUser("u1")
	if u2.SessionVersion != 2 {
		t.Fatalf("v=%d", u2.SessionVersion)
	}
}
