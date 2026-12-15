package store

import "testing"

func TestReleaseKeepRunsDoesNotCloseGlobalDB(t *testing.T) {
	setupStoreTestDB(t)
	if err := SetReleaseKeepRuns(7); err != nil {
		t.Fatalf("set keep runs: %v", err)
	}
	if got := ReleaseKeepRuns(); got != 7 {
		t.Fatalf("keep runs=%d", got)
	}
	// 回归 #6：读取 keep_runs 后全局 DB 仍可用。
	if _, err := ListReleaseTasks(); err != nil {
		t.Fatalf("db unusable after ReleaseKeepRuns: %v", err)
	}
	if err := SetReleaseKeepRuns(5); err != nil {
		t.Fatalf("set keep runs again: %v", err)
	}
}
