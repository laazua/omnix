package store

import (
	"database/sql"
	"fmt"
	"reflect"
	"testing"
)

var devResetPreservedTables = []string{
	"user",
	"role",
	"permission",
	"user_role",
	"role_permission",
	"cloud_account",
	"release_credential",
	"release_setting",
	"diagnosis_model_config",
	"diagnosis_connection",
	"notification_sent",
}

type resourceResetFixture struct {
	resourceA, resourceB          int64
	linkedTicket, unlinkedTicket  int64
	linkedTask, unlinkedTask      int64
	linkedRun, unlinkedRun        int64
	signTask, signRun             int64
	signUnlinked, signDiagnosis   int64
	linkedDiagnosis, unlinkedDiag int64
}

func devResetExec(t *testing.T, db *sql.DB, query string, args ...any) sql.Result {
	t.Helper()
	res, err := db.Exec(query, args...)
	if err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
	return res
}

func devResetInsertID(t *testing.T, db *sql.DB, query string, args ...any) int64 {
	t.Helper()
	res := devResetExec(t, db, query, args...)
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId %q: %v", query, err)
	}
	return id
}

func devResetSnapshot(t *testing.T, db *sql.DB, tables []string) map[string]int64 {
	t.Helper()
	out := make(map[string]int64, len(tables))
	for _, table := range tables {
		var n int64
		if err := db.QueryRow(`SELECT COUNT(*) FROM "` + table + `"`).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		out[table] = n
	}
	return out
}

func devResetExists(t *testing.T, db *sql.DB, table string, id int64) bool {
	t.Helper()
	var n int64
	if err := db.QueryRow(`SELECT COUNT(*) FROM "`+table+`" WHERE id = ?`, id).Scan(&n); err != nil {
		t.Fatalf("exists %s/%d: %v", table, id, err)
	}
	return n > 0
}

func seedResourceResetFixture(t *testing.T, db *sql.DB) resourceResetFixture {
	t.Helper()
	f := resourceResetFixture{}
	const now = "2026-12-17T00:00:00Z"

	f.resourceA = devResetInsertID(t, db, `INSERT INTO resource(name,type,status,owner,department,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		"dev-reset-a", "云主机", "运行中", "alice", "研发", now, now)
	f.resourceB = devResetInsertID(t, db, `INSERT INTO resource(name,type,status,owner,department,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		"dev-reset-b", "云主机", "运行中", "alice", "研发", now, now)

	devResetExec(t, db, `INSERT INTO resource_log(resource_id,actor,action,changes,created_at) VALUES (?,?,?,?,?)`, f.resourceA, "alice", "create", "{}", now)
	devResetExec(t, db, `INSERT INTO resource_log(resource_id,actor,action,changes,created_at) VALUES (?,?,?,?,?)`, f.resourceB, "alice", "create", "{}", now)
	devResetExec(t, db, `INSERT INTO action_log(resource_id,actor,action_id,action_name,connector,status,created_at) VALUES (?,?,?,?,?,?,?)`,
		f.resourceA, "alice", "restart", "重启", "ssh", "success", now)

	f.linkedTicket = devResetInsertID(t, db, `INSERT INTO ticket(type,title,requester,status,resource_id,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		"回收", "回收测试主机", "alice", "已完成", f.resourceA, now, now)
	f.unlinkedTicket = devResetInsertID(t, db, `INSERT INTO ticket(type,title,requester,status,resource_id,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		"申请", "待分配主机", "bob", "待处理", nil, now, now)
	devResetExec(t, db, `INSERT INTO ticket_log(ticket_id,actor,action,changes,created_at) VALUES (?,?,?,?,?)`, f.linkedTicket, "alice", "create", "{}", now)
	devResetExec(t, db, `INSERT INTO ticket_log(ticket_id,actor,action,changes,created_at) VALUES (?,?,?,?,?)`, f.unlinkedTicket, "bob", "create", "{}", now)

	f.linkedTask = devResetInsertID(t, db, `INSERT INTO release_task(name,type,status,resource_id,resource_ids,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		"dev-reset-linked", "ssh", "success", f.resourceA, fmt.Sprintf("[%d]", f.resourceA), now, now)
	f.unlinkedTask = devResetInsertID(t, db, `INSERT INTO release_task(name,type,status,resource_id,resource_ids,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		"dev-reset-unlinked", "ssh", "success", 0, "[]", now, now)
	f.linkedRun = devResetInsertID(t, db, `INSERT INTO release_task_run(task_id,status,created_at) VALUES (?,?,?)`, f.linkedTask, "success", now)
	f.unlinkedRun = devResetInsertID(t, db, `INSERT INTO release_task_run(task_id,status,created_at) VALUES (?,?,?)`, f.unlinkedTask, "success", now)

	f.signTask = devResetInsertID(t, db, `INSERT INTO release_sign_request(request_id,task_id,task_run_id,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		"dev-reset-req-task", f.linkedTask, 0, "signed", now, now)
	f.signRun = devResetInsertID(t, db, `INSERT INTO release_sign_request(request_id,task_id,task_run_id,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		"dev-reset-req-run", 0, f.linkedRun, "signed", now, now)
	f.signUnlinked = devResetInsertID(t, db, `INSERT INTO release_sign_request(request_id,task_id,task_run_id,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		"dev-reset-req-unlinked", f.unlinkedTask, f.unlinkedRun, "signed", now, now)
	f.signDiagnosis = devResetInsertID(t, db, `INSERT INTO release_sign_request(request_id,task_id,task_run_id,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		"dev-reset-req-diagnosis", 0, 0, "signed", now, now)

	connID := devResetInsertID(t, db, `INSERT INTO diagnosis_connection(name,type,created_at,updated_at) VALUES (?,?,?,?)`,
		"dev-reset-conn", "ssh", now, now)
	devResetExec(t, db, `INSERT INTO diagnosis_connection_resource(connection_id,resource_id) VALUES (?,?)`, connID, f.resourceA)
	devResetExec(t, db, `INSERT INTO diagnosis_connection_resource(connection_id,resource_id) VALUES (?,?)`, connID, f.resourceB)
	f.linkedDiagnosis = devResetInsertID(t, db, `INSERT INTO diagnosis_run(connection_id,resource_id,requester,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		connID, f.resourceA, "alice", "success", now, now)
	f.unlinkedDiag = devResetInsertID(t, db, `INSERT INTO diagnosis_run(connection_id,resource_id,requester,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		connID, nil, "alice", "success", now, now)

	uid := devResetInsertID(t, db, `INSERT INTO "user"(username,password_hash,role) VALUES (?,?,?)`, "dev-reset-user", "hash", "admin")
	var roleID int64
	if err := db.QueryRow(`SELECT id FROM role WHERE code='admin'`).Scan(&roleID); err != nil {
		t.Fatalf("seed admin role: %v", err)
	}
	devResetExec(t, db, `INSERT INTO user_role(user_id,role_id) VALUES (?,?)`, uid, roleID)
	devResetExec(t, db, `INSERT INTO cloud_account(name,provider,created_at,updated_at) VALUES (?,?,?,?)`,
		"dev-reset-account", "aliyun", now, now)
	devResetExec(t, db, `INSERT INTO release_credential(name,type,created_at,updated_at) VALUES (?,?,?,?)`,
		"dev-reset-cred", "ssh", now, now)
	devResetExec(t, db, `INSERT INTO release_setting(key,value) VALUES (?,?)`, "dev-reset", "keep")
	devResetExec(t, db, `INSERT INTO diagnosis_model_config(id,base_url,model,updated_at) VALUES (?,?,?,?)`,
		1, "https://llm.example.com/v1", "test-model", now)
	devResetExec(t, db, `INSERT INTO notification_sent(day,kind,sent_at) VALUES (?,?,?)`, "2026-12-17", "expiry", now)
	return f
}

func assertResetCounts(t *testing.T, got ResetCounts, want map[string]int64) {
	t.Helper()
	var wantTotal int64
	for _, table := range resetResourceTableOrder {
		wantTotal += want[table]
	}
	if got.Total != wantTotal {
		t.Fatalf("Total = %d, want %d (got %+v)", got.Total, wantTotal, got)
	}
	if len(got.Tables) != len(resetResourceTableOrder) {
		t.Fatalf("len(Tables) = %d, want %d", len(got.Tables), len(resetResourceTableOrder))
	}
	for i, item := range got.Tables {
		if item.Table != resetResourceTableOrder[i] {
			t.Fatalf("Tables[%d].Table = %q, want %q", i, item.Table, resetResourceTableOrder[i])
		}
		if item.Rows != want[item.Table] {
			t.Fatalf("%s rows = %d, want %d", item.Table, item.Rows, want[item.Table])
		}
	}
}

func TestResetResourceDomainRemovesResourceDataAndKeepsConfig(t *testing.T) {
	db := setupStoreTestDB(t)
	f := seedResourceResetFixture(t, db)

	allTables := append(append([]string{}, resetResourceTableOrder...), devResetPreservedTables...)
	before := devResetSnapshot(t, db, allTables)
	want := map[string]int64{
		"resource_log":                  2,
		"action_log":                    1,
		"ticket_log":                    1,
		"ticket":                        1,
		"release_sign_request":          2,
		"release_task_run":              1,
		"release_task":                  1,
		"diagnosis_connection_resource": 2,
		"diagnosis_run":                 1,
		"resource":                      2,
	}

	plan, err := ResetResourceDomain(db, false)
	if err != nil {
		t.Fatalf("dry-run ResetResourceDomain: %v", err)
	}
	assertResetCounts(t, plan, want)
	afterDryRun := devResetSnapshot(t, db, allTables)
	if !reflect.DeepEqual(before, afterDryRun) {
		t.Fatalf("dry-run changed database: before=%v after=%v", before, afterDryRun)
	}

	executed, err := ResetResourceDomain(db, true)
	if err != nil {
		t.Fatalf("ResetResourceDomain: %v", err)
	}
	assertResetCounts(t, executed, want)
	if !reflect.DeepEqual(executed, plan) {
		t.Fatalf("execute counts = %+v, want %+v", executed, plan)
	}

	afterExecute := devResetSnapshot(t, db, allTables)
	wantAfter := map[string]int64{
		"resource_log":                  0,
		"action_log":                    0,
		"ticket_log":                    1,
		"ticket":                        1,
		"release_sign_request":          2,
		"release_task_run":              1,
		"release_task":                  1,
		"diagnosis_connection_resource": 0,
		"diagnosis_run":                 1,
		"resource":                      0,
	}
	for table, rows := range wantAfter {
		if afterExecute[table] != rows {
			t.Fatalf("after execute %s rows = %d, want %d", table, afterExecute[table], rows)
		}
	}
	for _, table := range devResetPreservedTables {
		if afterExecute[table] != before[table] {
			t.Fatalf("preserved table %s rows = %d, want %d", table, afterExecute[table], before[table])
		}
	}

	for table, id := range map[string]int64{
		"ticket":               f.unlinkedTicket,
		"release_task":         f.unlinkedTask,
		"release_task_run":     f.unlinkedRun,
		"release_sign_request": f.signUnlinked,
		"diagnosis_run":        f.unlinkedDiag,
	} {
		if !devResetExists(t, db, table, id) {
			t.Fatalf("expected unlinked %s/%d preserved", table, id)
		}
	}
	if !devResetExists(t, db, "release_sign_request", f.signDiagnosis) {
		t.Fatalf("expected diagnosis sign request %d preserved", f.signDiagnosis)
	}
	for table, id := range map[string]int64{
		"ticket":               f.linkedTicket,
		"release_task":         f.linkedTask,
		"release_task_run":     f.linkedRun,
		"release_sign_request": f.signTask,
		"diagnosis_run":        f.linkedDiagnosis,
	} {
		if devResetExists(t, db, table, id) {
			t.Fatalf("expected linked %s/%d deleted", table, id)
		}
	}
	if devResetExists(t, db, "release_sign_request", f.signRun) {
		t.Fatalf("expected run-linked sign request %d deleted", f.signRun)
	}

	newResourceID := devResetInsertID(t, db, `INSERT INTO resource(name,type,status,owner,department,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		"dev-reset-new", "云主机", "运行中", "alice", "研发", "2026-12-17T00:00:00Z", "2026-12-17T00:00:00Z")
	if newResourceID <= f.resourceB {
		t.Fatalf("resource sequence reset: new id=%d, old max=%d", newResourceID, f.resourceB)
	}
}

func TestResetResourceDomainTreatsInvalidResourceIDsAsReferenced(t *testing.T) {
	db := setupStoreTestDB(t)
	const now = "2026-12-17T00:00:00Z"
	insertTask := func(name string, resourceID int64, resourceIDs string) int64 {
		return devResetInsertID(t, db, `INSERT INTO release_task(name,type,status,resource_id,resource_ids,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
			name, "ssh", "success", resourceID, resourceIDs, now, now)
	}

	invalidJSON := insertTask("invalid-json", 0, "not-json")
	emptyRaw := insertTask("empty-raw", 0, "")
	selectedByList := insertTask("selected-by-list", 0, "[7]")
	zeroOnly := insertTask("zero-only", 0, "[0]")
	emptyList := insertTask("empty-list", 0, "[]")

	invalidRun := devResetInsertID(t, db, `INSERT INTO release_task_run(task_id,status,created_at) VALUES (?,?,?)`, invalidJSON, "success", now)
	zeroRun := devResetInsertID(t, db, `INSERT INTO release_task_run(task_id,status,created_at) VALUES (?,?,?)`, zeroOnly, "success", now)
	signInvalid := devResetInsertID(t, db, `INSERT INTO release_sign_request(request_id,task_id,task_run_id,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		"dev-reset-invalid", invalidJSON, 0, "signed", now, now)
	signZero := devResetInsertID(t, db, `INSERT INTO release_sign_request(request_id,task_id,task_run_id,status,created_at,updated_at) VALUES (?,?,?,?,?,?)`,
		"dev-reset-zero", zeroOnly, zeroRun, "signed", now, now)

	plan, err := ResetResourceDomain(db, false)
	if err != nil {
		t.Fatalf("dry-run ResetResourceDomain: %v", err)
	}
	want := map[string]int64{
		"release_task":         3,
		"release_task_run":     1,
		"release_sign_request": 1,
	}
	assertResetCounts(t, plan, want)

	if _, err := ResetResourceDomain(db, true); err != nil {
		t.Fatalf("ResetResourceDomain: %v", err)
	}
	for _, id := range []int64{invalidJSON, emptyRaw, selectedByList} {
		if devResetExists(t, db, "release_task", id) {
			t.Fatalf("expected selected release_task %d deleted", id)
		}
	}
	for _, id := range []int64{zeroOnly, emptyList} {
		if !devResetExists(t, db, "release_task", id) {
			t.Fatalf("expected non-referencing release_task %d preserved", id)
		}
	}
	if devResetExists(t, db, "release_task_run", invalidRun) {
		t.Fatalf("expected invalid-json task run %d deleted", invalidRun)
	}
	if !devResetExists(t, db, "release_task_run", zeroRun) {
		t.Fatalf("expected zero-only task run %d preserved", zeroRun)
	}
	if devResetExists(t, db, "release_sign_request", signInvalid) {
		t.Fatalf("expected invalid-json task sign request %d deleted", signInvalid)
	}
	if !devResetExists(t, db, "release_sign_request", signZero) {
		t.Fatalf("expected zero-only task sign request %d preserved", signZero)
	}
}

func TestResetResourceDomainRollsBackOnDeleteFailure(t *testing.T) {
	db := setupStoreTestDB(t)
	seedResourceResetFixture(t, db)
	allTables := append(append([]string{}, resetResourceTableOrder...), devResetPreservedTables...)
	before := devResetSnapshot(t, db, allTables)

	devResetExec(t, db, `CREATE TRIGGER dev_reset_fail_resource BEFORE DELETE ON resource BEGIN SELECT RAISE(ABORT, 'boom'); END`)
	if _, err := ResetResourceDomain(db, true); err == nil {
		t.Fatal("expected ResetResourceDomain error from trigger")
	}
	after := devResetSnapshot(t, db, allTables)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("failed reset was not rolled back: before=%v after=%v", before, after)
	}
}
