package domain

import "testing"

func TestValidatePermission(t *testing.T) {
	if err := ValidatePermission("system.users", "用户管理", "page"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	bad := []struct {
		code, name, typ string
	}{
		{"", "n", "page"},
		{"1abc", "n", "page"},
		{"bad code", "n", "page"},
		{"ok", "", "page"},
		{"ok", "n", ""},
		{"ok", "n", "bad"},
	}
	for _, c := range bad {
		if err := ValidatePermission(c.code, c.name, c.typ); err == nil {
			t.Fatalf("expected error for %+v", c)
		}
	}
}

func TestValidateRole(t *testing.T) {
	if err := ValidateRole("管理员", "admin"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := ValidateRole("", "admin"); err == nil {
		t.Fatal("expected error")
	}
	if err := ValidateRole("管理员", ""); err == nil {
		t.Fatal("expected error")
	}
	if err := ValidateRole("管理员", "bad code"); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidatePermissionCode(t *testing.T) {
	if err := ValidatePermissionCode("resource.cloud_accounts"); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePermissionCode("a-b_c.d"); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePermissionCode(".bad"); err == nil {
		t.Fatal("expected error")
	}
}
