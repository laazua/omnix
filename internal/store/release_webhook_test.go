package store

import (
	"encoding/base64"
	"path/filepath"
	"testing"
)

func setupReleaseWebhookTestDB(t *testing.T) {
	t.Helper()
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("OMNIX_ENCRYPTION_KEY", key)
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestReleaseTaskWebhookCreatedAndReadable(t *testing.T) {
	setupReleaseWebhookTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{2}, map[string]any{"playbook": "a.yml"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil {
		t.Fatal(err)
	}
	if !got.WebhookEnabled || got.WebhookToken == "" {
		t.Fatalf("webhook not initialized: enabled=%v token=%q", got.WebhookEnabled, got.WebhookToken)
	}
	list, err := ListReleaseTasks()
	if err != nil || len(list) != 1 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	if list[0].WebhookToken != got.WebhookToken {
		t.Fatalf("list token=%q", list[0].WebhookToken)
	}
}

func TestReleaseTaskWebhookBackfillLegacyRow(t *testing.T) {
	setupReleaseWebhookTestDB(t)
	db, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO release_task(name,type,status,credential_id,resource_id,resource_ids,config_json,log_text,created_by,started_at,finished_at,created_at,updated_at,webhook_token_enc,webhook_token_nonce,webhook_token_hash,webhook_enabled) VALUES('old','ansible_host','pending',1,2,'[2]','{}','','admin','','','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','','','',1)`)
	if err != nil {
		t.Fatal(err)
	}
	if err := backfillReleaseTaskWebhooks(db); err != nil {
		t.Fatal(err)
	}
	list, err := ListReleaseTasks()
	if err != nil || len(list) != 1 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	if list[0].WebhookToken == "" {
		t.Fatalf("expected backfilled token")
	}
}

func TestReleaseTaskWebhookLookupRegenerateDisable(t *testing.T) {
	setupReleaseWebhookTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{2}, map[string]any{"playbook": "a.yml"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	task, err := GetReleaseTask(id)
	if err != nil {
		t.Fatal(err)
	}
	oldToken := task.WebhookToken
	found, err := GetReleaseTaskByWebhookToken(oldToken)
	if err != nil || found == nil || found.ID != id {
		t.Fatalf("found=%v err=%v", found, err)
	}
	// invalid token
	none, err := GetReleaseTaskByWebhookToken(oldToken + "x")
	if err != nil || none != nil {
		t.Fatalf("expected nil, got=%v err=%v", none, err)
	}
	// regenerate invalidates old
	updated, err := RegenerateReleaseTaskWebhook(id)
	if err != nil || updated == nil {
		t.Fatalf("regen err=%v", err)
	}
	if updated.WebhookToken == "" || updated.WebhookToken == oldToken {
		t.Fatalf("token not rotated: %q", updated.WebhookToken)
	}
	oldFound, err := GetReleaseTaskByWebhookToken(oldToken)
	if err != nil || oldFound != nil {
		t.Fatalf("old token should be invalid, got=%v err=%v", oldFound, err)
	}
	newFound, err := GetReleaseTaskByWebhookToken(updated.WebhookToken)
	if err != nil || newFound == nil {
		t.Fatalf("new token not found: %v err=%v", newFound, err)
	}
	// disable
	disabled, err := SetReleaseTaskWebhookEnabled(id, false)
	if err != nil || disabled == nil || disabled.WebhookEnabled {
		t.Fatalf("disable failed: %+v err=%v", disabled, err)
	}
	none2, err := GetReleaseTaskByWebhookToken(updated.WebhookToken)
	if err != nil || none2 != nil {
		t.Fatalf("disabled token should be rejected, got=%v err=%v", none2, err)
	}
	enabled, err := SetReleaseTaskWebhookEnabled(id, true)
	if err != nil || enabled == nil || !enabled.WebhookEnabled {
		t.Fatalf("enable failed: %+v err=%v", enabled, err)
	}
	found2, err := GetReleaseTaskByWebhookToken(updated.WebhookToken)
	if err != nil || found2 == nil {
		t.Fatalf("enabled token should work: %v err=%v", found2, err)
	}
}

func TestReleaseTaskRunRecordsWebhookActor(t *testing.T) {
	setupReleaseWebhookTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{2}, map[string]any{"playbook": "a.yml"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := MarkReleaseTaskRunning(id); err != nil {
		t.Fatal(err)
	}
	runID, err := CreateReleaseTaskRun(id, "deploy", "webhook")
	if err != nil {
		t.Fatal(err)
	}
	if err := FinishReleaseTaskRun(id, runID, "failed", "x"); err != nil {
		t.Fatal(err)
	}
	runs, err := ListReleaseTaskRuns(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 || runs[0].CreatedBy != "webhook" {
		t.Fatalf("runs=%+v", runs)
	}
}
