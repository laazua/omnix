package store

import (
	"path/filepath"
	"testing"
)

func TestInitAdminRejectsEmptyPassword(t *testing.T) {
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
	if _, err := InitAdmin("admin", ""); err == nil {
		t.Fatal("expected error")
	}
}

func TestInitAdminCreateOnlyWhenMissing(t *testing.T) {
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
	got, err := InitAdmin("admin", "pw1-secret")
	if err != nil {
		t.Fatal(err)
	}
	if got != "created" {
		t.Fatalf("got=%s", got)
	}
	got, err = InitAdmin("admin", "pw2-secret")
	if err != nil {
		t.Fatal(err)
	}
	if got != "exists" {
		t.Fatalf("got=%s", got)
	}
	u, err := GetUser("admin")
	if err != nil {
		t.Fatal(err)
	}
	if u == nil {
		t.Fatal("user missing")
	}
	if !VerifyPassword("pw1-secret", u.PasswordHash) {
		t.Fatal("password was overwritten")
	}
	if VerifyPassword("pw2-secret", u.PasswordHash) {
		t.Fatal("new password should not apply")
	}
}
