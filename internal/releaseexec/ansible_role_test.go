package releaseexec

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"

	"omnix/internal/domain"
	"omnix/internal/store"
)

func TestRunAnsibleRoleValidation(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("OMNIX_ENCRYPTION_KEY", key)
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
	sshCred, err := store.CreateReleaseCredential("ssh1", "ssh", "password", "root", 22, "pw", "{}")
	if err != nil {
		t.Fatal(err)
	}
	// missing targets
	_, err = runAnsibleRole(domain.ReleaseTask{CredentialID: sshCred}, map[string]any{"repo_url": "https://example.com/repo.git", "ref": "main", "role_name": "nginx", "extra_vars": "{}"}, &logSink{})
	if err == nil || !strings.Contains(err.Error(), "目标主机") {
		t.Fatalf("err=%v", err)
	}
}

func TestPrepareGitAuthSSHKey(t *testing.T) {
	dir := t.TempDir()
	envFn, err := prepareGitAuth(&domain.ReleaseCredential{Type: "external", AuthType: "ssh_key"}, "KEYDATA", dir)
	if err != nil {
		t.Fatal(err)
	}
	env := envFn([]string{"A=1"})
	joined := strings.Join(env, "\n")
	if !strings.Contains(joined, "GIT_SSH_COMMAND=") || strings.Contains(joined, "KEYDATA") {
		t.Fatalf("env=%v", env)
	}
}
