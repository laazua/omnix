package main

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func seedDevtoolDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "omnix.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE resource (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT)`,
		`CREATE TABLE resource_log (id INTEGER PRIMARY KEY AUTOINCREMENT, resource_id INTEGER)`,
		`CREATE TABLE action_log (id INTEGER PRIMARY KEY AUTOINCREMENT, resource_id INTEGER)`,
		`CREATE TABLE ticket (id INTEGER PRIMARY KEY AUTOINCREMENT, resource_id INTEGER)`,
		`CREATE TABLE ticket_log (id INTEGER PRIMARY KEY AUTOINCREMENT, ticket_id INTEGER)`,
		`CREATE TABLE release_task (id INTEGER PRIMARY KEY AUTOINCREMENT, resource_id INTEGER, resource_ids TEXT)`,
		`CREATE TABLE release_task_run (id INTEGER PRIMARY KEY AUTOINCREMENT, task_id INTEGER)`,
		`CREATE TABLE release_sign_request (id INTEGER PRIMARY KEY AUTOINCREMENT, task_id INTEGER, task_run_id INTEGER)`,
		`CREATE TABLE diagnosis_connection_resource (connection_id INTEGER, resource_id INTEGER)`,
		`CREATE TABLE diagnosis_run (id INTEGER PRIMARY KEY AUTOINCREMENT, resource_id INTEGER)`,
		`INSERT INTO resource(id,name) VALUES (1,'r1'),(2,'r2')`,
		`INSERT INTO resource_log(resource_id) VALUES (1)`,
		`INSERT INTO action_log(resource_id) VALUES (1)`,
		`INSERT INTO ticket(resource_id) VALUES (1),(NULL)`,
		`INSERT INTO ticket_log(ticket_id) VALUES (1),(2)`,
		`INSERT INTO release_task(resource_id,resource_ids) VALUES (1,'[]'),(0,'[]')`,
		`INSERT INTO release_task_run(task_id) VALUES (1),(2)`,
		`INSERT INTO release_sign_request(task_id,task_run_id) VALUES (1,0),(0,0)`,
		`INSERT INTO diagnosis_connection_resource(connection_id,resource_id) VALUES (1,1)`,
		`INSERT INTO diagnosis_run(resource_id) VALUES (1),(NULL)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("seed %q: %v", stmt, err)
		}
	}
	return path
}

func devtoolCounts(t *testing.T, path string) map[string]int64 {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	out := make(map[string]int64)
	for _, table := range []string{
		"resource_log", "action_log", "ticket_log", "ticket",
		"release_sign_request", "release_task_run", "release_task",
		"diagnosis_connection_resource", "diagnosis_run", "resource",
	} {
		var n int64
		if err := db.QueryRow(`SELECT COUNT(*) FROM "` + table + `"`).Scan(&n); err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		out[table] = n
	}
	return out
}

func TestRunRequiresDB(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code == 0 {
		t.Fatal("expected non-zero exit code without --db")
	}
	if !strings.Contains(errOut.String(), "--db") {
		t.Fatalf("stderr = %q, want --db usage", errOut.String())
	}
}

func TestRunRejectsMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.db")
	var out, errOut bytes.Buffer
	if code := run([]string{"--db", path}, &out, &errOut); code == 0 {
		t.Fatal("expected non-zero exit code for missing file")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("missing file was created: %v", err)
	}
}

func TestRunRejectsNonSQLiteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-sqlite.db")
	const content = "not a sqlite database"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--db", path}, &out, &errOut); code == 0 {
		t.Fatal("expected non-zero exit code for non-sqlite file")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Fatalf("file content changed: %q", got)
	}
}

func TestRunDryRunThenExecute(t *testing.T) {
	path := seedDevtoolDB(t)
	envDB := filepath.Join(t.TempDir(), "env-should-not-be-used.db")
	t.Setenv("OMNIX_DB", envDB)
	t.Setenv("OMNIX_DB_DRIVER", "postgres")
	t.Setenv("OMNIX_DB_DSN", "postgres://invalid")

	before := devtoolCounts(t, path)
	var dryOut, dryErr bytes.Buffer
	if code := run([]string{"--db", path}, &dryOut, &dryErr); code != 0 {
		t.Fatalf("dry-run exit=%d stderr=%s", code, dryErr.String())
	}
	dryText := dryOut.String()
	for _, want := range []string{
		"数据库: " + path,
		"模式: 预演（未修改数据库）",
		"resource_log: 1",
		"action_log: 1",
		"ticket_log: 1",
		"ticket: 1",
		"release_sign_request: 1",
		"release_task_run: 1",
		"release_task: 1",
		"diagnosis_connection_resource: 1",
		"diagnosis_run: 1",
		"resource: 2",
		"合计: 11",
		"未执行清理；确认后追加 --yes 执行",
	} {
		if !strings.Contains(dryText, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, dryText)
		}
	}
	if afterDry := devtoolCounts(t, path); !reflect.DeepEqual(before, afterDry) {
		t.Fatalf("dry-run changed database: before=%v after=%v", before, afterDry)
	}
	if _, err := os.Stat(envDB); !os.IsNotExist(err) {
		t.Fatalf("env database path was touched: %v", err)
	}

	var execOut, execErr bytes.Buffer
	if code := run([]string{"--db", path, "--yes"}, &execOut, &execErr); code != 0 {
		t.Fatalf("execute exit=%d stderr=%s", code, execErr.String())
	}
	execText := execOut.String()
	for _, want := range []string{
		"数据库: " + path,
		"模式: 执行",
		"resource_log: 1",
		"ticket_log: 1",
		"release_sign_request: 1",
		"release_task_run: 1",
		"release_task: 1",
		"diagnosis_connection_resource: 1",
		"diagnosis_run: 1",
		"resource: 2",
		"合计: 11",
	} {
		if !strings.Contains(execText, want) {
			t.Fatalf("execute output missing %q:\n%s", want, execText)
		}
	}
	if strings.Contains(execText, "未执行清理") {
		t.Fatalf("execute output still contains dry-run hint:\n%s", execText)
	}
	wantAfter := map[string]int64{
		"resource_log":                  0,
		"action_log":                    0,
		"ticket_log":                    1,
		"ticket":                        1,
		"release_sign_request":          1,
		"release_task_run":              1,
		"release_task":                  1,
		"diagnosis_connection_resource": 0,
		"diagnosis_run":                 1,
		"resource":                      0,
	}
	if after := devtoolCounts(t, path); !reflect.DeepEqual(after, wantAfter) {
		t.Fatalf("after execute = %v, want %v", after, wantAfter)
	}
}

func TestRunHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--help"}, &out, &errOut); code != 0 {
		t.Fatalf("help exit=%d", code)
	}
	text := errOut.String()
	if !strings.Contains(text, "用法: omnix-devtool --db <本地 SQLite 文件> [--yes]") ||
		!strings.Contains(text, "-db") || !strings.Contains(text, "-yes") {
		t.Fatalf("unexpected help output:\n%s", text)
	}
}
