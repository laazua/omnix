package store

import (
	"encoding/base64"
	"path/filepath"
	"testing"
)

func setupSSHCATrustStatusTestDB(t *testing.T) {
	t.Helper()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("OMNIX_ENCRYPTION_KEY", key)
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseSSHCATrustStatusUpsertAndList(t *testing.T) {
	setupSSHCATrustStatusTestDB(t)
	if err := UpsertReleaseSSHCATrustStatus(10, "host-a", "1.1.1.1", "failed", "boom", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := UpsertReleaseSSHCATrustStatus(10, "host-a", "1.1.1.1", "success", "ok", "admin"); err != nil {
		t.Fatal(err)
	}
	items, err := ListReleaseSSHCATrustStatuses()
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ResourceID != 10 || items[0].Status != "success" || items[0].Message != "ok" {
		t.Fatalf("items=%+v", items)
	}
}
