package store

import (
	"path/filepath"
	"testing"
)

func TestValidatePasswordStrength(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		wantErr  bool
	}{
		{name: "len7", username: "alice", password: "Abc123!", wantErr: true},
		{name: "len8_3classes", username: "alice", password: "Abc123!x", wantErr: false},
		{name: "only2classes", username: "alice", password: "abcdefgh", wantErr: true},
		{name: "same_as_username", username: "admin123", password: "Admin123", wantErr: true},
		{name: "contains_username_case_insensitive", username: "Alice", password: "xxALICE!1", wantErr: true},
		{name: "strong", username: "alice", password: "GoodPass1!", wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePasswordStrength(tt.username, tt.password)
			if tt.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestInitAdminRejectsWeakPassword(t *testing.T) {
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
	if _, err := InitAdmin("admin", "weak"); err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateUserWithRolesRejectsWeakPassword(t *testing.T) {
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
	if err := CreateUserWithRoles("alice", "weak", nil); err == nil {
		t.Fatal("expected error")
	}
}

func TestUpdateUserRejectsWeakPasswordAndKeepsPassword(t *testing.T) {
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
	if _, err := InitAdmin("admin", "Str0ng!Pass"); err != nil {
		t.Fatal(err)
	}
	u, err := GetUser("admin")
	if err != nil || u == nil {
		t.Fatalf("get user: %v %v", u, err)
	}
	oldHash := u.PasswordHash
	oldVer := u.SessionVersion
	if err := UpdateUser(u.ID, "weak", nil); err == nil {
		t.Fatal("expected error")
	}
	got, err := GetUser("admin")
	if err != nil || got == nil {
		t.Fatalf("get user: %v %v", got, err)
	}
	if got.PasswordHash != oldHash {
		t.Fatal("password hash changed")
	}
	if got.SessionVersion != oldVer {
		t.Fatalf("session version changed: %d -> %d", oldVer, got.SessionVersion)
	}
	// also ensure strong password works
	role, err := GetRoleByCode("admin")
	if err != nil || role == nil {
		t.Fatalf("role: %v %v", role, err)
	}
	if err := UpdateUser(u.ID, "N3w!Strong", []int64{role.ID}); err != nil {
		t.Fatal(err)
	}
	got2, _ := GetUser("admin")
	if got2.SessionVersion != oldVer+1 {
		t.Fatalf("expected session bump, got %d", got2.SessionVersion)
	}
	if !VerifyPassword("N3w!Strong", got2.PasswordHash) {
		t.Fatal("new password not applied")
	}
}
