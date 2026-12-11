package app

import (
	"path/filepath"
	"testing"
)

func setupSyncTestDB(t *testing.T) {
	t.Helper()
	dbPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := initDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
}
