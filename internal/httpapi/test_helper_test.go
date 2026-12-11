package httpapi

import (
	"omnix/internal/store"
	"path/filepath"
	"testing"
)

func setupSyncTestDB(t *testing.T) {
	t.Helper()
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := store.InitDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
}
