package store

import (
	"path/filepath"
	"testing"
)

func setupReleaseTaskTestDB(t *testing.T) {
	t.Helper()
	DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateAndGetReleaseTaskMultiHost(t *testing.T) {
	setupReleaseTaskTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{2, 3, 2, 0}, map[string]any{"playbook": "a.yml"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil task")
	}
	if got.ResourceID != 2 {
		t.Fatalf("resource_id=%d", got.ResourceID)
	}
	if len(got.ResourceIDs) != 2 || got.ResourceIDs[0] != 2 || got.ResourceIDs[1] != 3 {
		t.Fatalf("resource_ids=%v", got.ResourceIDs)
	}
}

func TestUpdateReleaseTaskMultiHost(t *testing.T) {
	setupReleaseTaskTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{2}, map[string]any{"playbook": "a.yml"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := UpdateReleaseTask(id, "deploy2", "ansible_host", 1, 0, []int64{5, 6}, map[string]any{"playbook": "b.yml"}); err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "deploy2" || got.ResourceID != 5 || len(got.ResourceIDs) != 2 || got.ResourceIDs[1] != 6 {
		t.Fatalf("got=%+v", got)
	}
}

func TestGetReleaseTaskLegacyResourceIDFallback(t *testing.T) {
	setupReleaseTaskTestDB(t)
	db, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO release_task(name,type,status,credential_id,resource_id,resource_ids,config_json,log_text,created_by,started_at,finished_at,created_at,updated_at)
VALUES('old','ansible_host','pending',1,9,'[]','{}','','admin','','','now','now')`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(1)
	if err != nil {
		t.Fatal(err)
	}
	if got.ResourceID != 9 || len(got.ResourceIDs) != 1 || got.ResourceIDs[0] != 9 {
		t.Fatalf("got=%+v", got)
	}
}

func TestCreateAnsibleTaskRequiresResourceIDs(t *testing.T) {
	setupReleaseTaskTestDB(t)
	_, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, nil, map[string]any{"playbook": "a.yml"}, "admin")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateReleaseTaskInlinePlaybook(t *testing.T) {
	setupReleaseTaskTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{1}, map[string]any{
		"playbook_mode":    "inline",
		"playbook_content": "- hosts: all\n  tasks: []\n",
		"extra_vars":       "{}",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil || got == nil {
		t.Fatalf("get err=%v", err)
	}
	if got.Config == "" {
		t.Fatal("empty config")
	}
}

func TestCreateReleaseTaskInlinePlaybookInvalidYAML(t *testing.T) {
	setupReleaseTaskTestDB(t)
	_, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{1}, map[string]any{
		"playbook_mode":    "inline",
		"playbook_content": ":\n  - bad",
	}, "admin")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateReleaseTaskInlinePlaybookTooLarge(t *testing.T) {
	setupReleaseTaskTestDB(t)
	big := make([]byte, 256*1024+1)
	for i := range big {
		big[i] = 'a'
	}
	_, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{1}, map[string]any{
		"playbook_mode":    "inline",
		"playbook_content": string(big),
	}, "admin")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateReleaseTaskPathModeRequiresPlaybook(t *testing.T) {
	setupReleaseTaskTestDB(t)
	_, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{1}, map[string]any{
		"playbook_mode": "path",
		"playbook":      "",
	}, "admin")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateReleaseTaskPlaybookFileName(t *testing.T) {
	setupReleaseTaskTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{1}, map[string]any{
		"playbook": "deploy.yml",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil || got == nil {
		t.Fatalf("get err=%v", err)
	}
}

func TestDeleteReleaseTask(t *testing.T) {
	setupReleaseTaskTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{2}, map[string]any{"playbook": "a.yml"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateReleaseTaskRun(id, "deploy", "admin"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteReleaseTask(id); err != nil {
		t.Fatal(err)
	}
	got, err := GetReleaseTask(id)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatalf("expected deleted, got %+v", got)
	}
	runs, err := ListReleaseTaskRuns(id, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 0 {
		t.Fatalf("runs=%d", len(runs))
	}
}

func TestDeleteReleaseTaskRunningRejected(t *testing.T) {
	setupReleaseTaskTestDB(t)
	id, err := CreateReleaseTask("deploy", "ansible_host", 1, 0, []int64{2}, map[string]any{"playbook": "a.yml"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := MarkReleaseTaskRunning(id)
	if err != nil || !ok {
		t.Fatalf("mark running ok=%v err=%v", ok, err)
	}
	if err := DeleteReleaseTask(id); err == nil {
		t.Fatal("expected error")
	}
}
