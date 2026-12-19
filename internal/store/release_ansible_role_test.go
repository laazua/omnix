package store

import (
	"encoding/base64"
	"path/filepath"
	"testing"
)

func setupReleaseRoleTestDB(t *testing.T) {
	t.Helper()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("OMNIX_ENCRYPTION_KEY", key)
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateAnsibleRoleTask(t *testing.T) {
	setupReleaseRoleTestDB(t)
	hostCred, err := CreateReleaseCredential("ssh1", "ssh", "password", "root", 22, "pw", "{}")
	if err != nil {
		t.Fatal(err)
	}
	repoCred, err := CreateReleaseCredential("repo", "external", "token", "", 0, "tok", "{}")
	if err != nil {
		t.Fatal(err)
	}
	id, err := CreateReleaseTask("deploy-role", "ansible_role", hostCred, 0, []int64{1}, map[string]any{
		"repo_url": "https://github.com/example/repo.git", "ref": "main", "role_name": "nginx", "repo_credential_id": repoCred, "extra_vars": "{\"a\":1}",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil || got == nil {
		t.Fatal(err)
	}
	if got.Type != "ansible_role" {
		t.Fatalf("type=%s", got.Type)
	}
}

func TestCreateAnsibleRoleTaskRejectsBadRepoCredential(t *testing.T) {
	setupReleaseRoleTestDB(t)
	hostCred, err := CreateReleaseCredential("ssh1", "ssh", "password", "root", 22, "pw", "{}")
	if err != nil {
		t.Fatal(err)
	}
	_, err = CreateReleaseTask("deploy-role", "ansible_role", hostCred, 0, []int64{1}, map[string]any{
		"repo_url": "https://github.com/example/repo.git", "ref": "main", "role_name": "nginx", "repo_credential_id": 9999,
	}, "admin")
	if err == nil {
		t.Fatal("expected error")
	}
}
