package releaseexec

import (
	"encoding/base64"
	"path/filepath"
	"strings"
	"testing"

	"omnix/internal/domain"
	"omnix/internal/store"
)

func setupReleaseExecTestDB(t *testing.T) {
	t.Helper()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("OMNIX_ENCRYPTION_KEY", key)
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestRunHelmValidation(t *testing.T) {
	setupReleaseExecTestDB(t)
	credID, err := store.CreateReleaseCredential("k8s", "kubernetes", "", "", 0, "apiVersion: v1\nkind: Config\n", "{}")
	if err != nil {
		t.Fatal(err)
	}
	sink := &logSink{}
	_, err = runHelm(domain.ReleaseTask{CredentialID: credID}, map[string]any{"release_name": "-bad", "chart": "repo/app"}, sink)
	if err == nil || !strings.Contains(err.Error(), "release_name") {
		t.Fatalf("err=%v", err)
	}
	_, err = runHelm(domain.ReleaseTask{CredentialID: credID}, map[string]any{"release_name": "app", "chart": "-oci://bad"}, sink)
	if err == nil || !strings.Contains(err.Error(), "chart") {
		t.Fatalf("err=%v", err)
	}
}

func TestRunHelmCredentialTypeMismatch(t *testing.T) {
	setupReleaseExecTestDB(t)
	credID, err := store.CreateReleaseCredential("ssh1", "ssh", "password", "root", 22, "pw", "{}")
	if err != nil {
		t.Fatal(err)
	}
	sink := &logSink{}
	_, err = runHelm(domain.ReleaseTask{CredentialID: credID}, map[string]any{"release_name": "app", "chart": "repo/app"}, sink)
	if err == nil || !strings.Contains(err.Error(), "凭证类型") {
		t.Fatalf("err=%v", err)
	}
}
