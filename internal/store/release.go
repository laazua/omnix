package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"omnix/internal/domain"
	"strings"
)

func MigrateRelease(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS release_credential (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  type TEXT NOT NULL,
  username TEXT NOT NULL DEFAULT '',
  port INTEGER NOT NULL DEFAULT 22,
  secret_ciphertext TEXT NOT NULL DEFAULT '',
  secret_nonce TEXT NOT NULL DEFAULT '',
  meta_json TEXT NOT NULL DEFAULT '{}',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`,
		`CREATE TABLE IF NOT EXISTS release_task (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  status TEXT NOT NULL,
  credential_id INTEGER NOT NULL DEFAULT 0,
  resource_id INTEGER NOT NULL DEFAULT 0,
  config_json TEXT NOT NULL DEFAULT '{}',
  log_text TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL DEFAULT '',
  finished_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);`,
		`CREATE TABLE IF NOT EXISTS release_task_run (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id INTEGER NOT NULL,
  task_name TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  log_text TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL DEFAULT '',
  finished_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);`,
		`CREATE TABLE IF NOT EXISTS release_setting (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL DEFAULT ''
);`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	_, _ = db.Exec(`ALTER TABLE release_credential ADD COLUMN auth_type TEXT NOT NULL DEFAULT ''`)
	return nil
}

func maskSecret(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) <= 4 {
		return "****"
	}
	return "****" + s[len(s)-4:]
}

func ValidateReleaseCredential(name, typ, authType, username string, port int) []string {
	var msgs []string
	if strings.TrimSpace(name) == "" {
		msgs = append(msgs, "缺少必填字段: name")
	}
	if !domain.Contains(domain.ReleaseCredentialTypes, typ) {
		msgs = append(msgs, "type 无效")
	}
	if typ == "ssh" {
		if authType == "" {
			authType = "password"
		}
		if !domain.Contains([]string{"password", "private_key", "ssh_cert"}, authType) {
			msgs = append(msgs, "auth_type 无效")
		}
		if strings.TrimSpace(username) == "" {
			msgs = append(msgs, "缺少必填字段: username")
		}
		if port <= 0 || port > 65535 {
			msgs = append(msgs, "port 无效")
		}
	}
	return msgs
}

func CreateReleaseCredential(name, typ, authType, username string, port int, secret, metaJSON string) (int64, error) {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	authType = strings.TrimSpace(authType)
	username = strings.TrimSpace(username)
	if typ == "kubernetes" && port == 0 {
		port = 0
	}
	if typ == "ssh" && port == 0 {
		port = 22
	}
	if typ == "ssh" && authType == "" {
		authType = "password"
	}
	if msgs := ValidateReleaseCredential(name, typ, authType, username, port); len(msgs) > 0 {
		return 0, &domain.ValidationError{Messages: msgs}
	}
	if strings.TrimSpace(secret) == "" {
		return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: secret"}}
	}
	ct, nonce, err := EncryptSecret(secret)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(metaJSON) == "" {
		metaJSON = "{}"
	}
	db, err := Open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	now := domain.Now()
	res, err := db.Exec(`INSERT INTO release_credential(name,type,auth_type,username,port,secret_ciphertext,secret_nonce,meta_json,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?)`,
		name, typ, authType, username, port, ct, nonce, metaJSON, now, now)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return 0, fmt.Errorf("凭证名称已存在")
		}
		return 0, err
	}
	return res.LastInsertId()
}

func ListReleaseCredentials() ([]domain.ReleaseCredential, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id,name,type,auth_type,username,port,secret_ciphertext,meta_json,created_at,updated_at FROM release_credential ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReleaseCredential
	for rows.Next() {
		var c domain.ReleaseCredential
		var ct string
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.AuthType, &c.Username, &c.Port, &ct, &c.Meta, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.HasSecret = ct != ""
		if c.HasSecret {
			c.SecretMask = "******"
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func GetReleaseCredential(id int64) (*domain.ReleaseCredential, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var c domain.ReleaseCredential
	var ct string
	err = db.QueryRow(`SELECT id,name,type,auth_type,username,port,secret_ciphertext,meta_json,created_at,updated_at FROM release_credential WHERE id=?`, id).
		Scan(&c.ID, &c.Name, &c.Type, &c.AuthType, &c.Username, &c.Port, &ct, &c.Meta, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.HasSecret = ct != ""
	if c.HasSecret {
		c.SecretMask = "******"
	}
	return &c, nil
}

func GetReleaseCredentialSecret(id int64) (string, error) {
	db, err := Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	var ct, nonce string
	err = db.QueryRow(`SELECT secret_ciphertext,secret_nonce FROM release_credential WHERE id=?`, id).Scan(&ct, &nonce)
	if err != nil {
		return "", err
	}
	return DecryptSecret(ct, nonce)
}

func UpdateReleaseCredential(id int64, name, typ, authType, username string, port int, secret, metaJSON string) error {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	authType = strings.TrimSpace(authType)
	username = strings.TrimSpace(username)
	if typ == "ssh" && port == 0 {
		port = 22
	}
	if typ == "ssh" && authType == "" {
		authType = "password"
	}
	if msgs := ValidateReleaseCredential(name, typ, authType, username, port); len(msgs) > 0 {
		return &domain.ValidationError{Messages: msgs}
	}
	if strings.TrimSpace(metaJSON) == "" {
		metaJSON = "{}"
	}
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	now := domain.Now()
	if strings.TrimSpace(secret) != "" {
		ct, nonce, err := EncryptSecret(secret)
		if err != nil {
			return err
		}
		_, err = db.Exec(`UPDATE release_credential SET name=?,type=?,auth_type=?,username=?,port=?,secret_ciphertext=?,secret_nonce=?,meta_json=?,updated_at=? WHERE id=?`,
			name, typ, authType, username, port, ct, nonce, metaJSON, now, id)
		return err
	}
	_, err = db.Exec(`UPDATE release_credential SET name=?,type=?,auth_type=?,username=?,port=?,meta_json=?,updated_at=? WHERE id=?`,
		name, typ, authType, username, port, metaJSON, now, id)
	return err
}

func DeleteReleaseCredential(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`DELETE FROM release_credential WHERE id=?`, id)
	return err
}

func CreateReleaseTask(name, typ string, credentialID, resourceID int64, config map[string]any, createdBy string) (int64, error) {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	if name == "" {
		return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: name"}}
	}
	if !domain.Contains(domain.ReleaseTaskTypes, typ) {
		return 0, &domain.ValidationError{Messages: []string{"type 无效"}}
	}
	if credentialID <= 0 {
		return 0, &domain.ValidationError{Messages: []string{"缺少必填字段: credential_id"}}
	}
	b, _ := json.Marshal(config)
	db, err := Open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	now := domain.Now()
	res, err := db.Exec(`INSERT INTO release_task(name,type,status,credential_id,resource_id,config_json,log_text,created_by,started_at,finished_at,created_at,updated_at)
VALUES(?,?,?,?,?,?,?, ?,?,?,?,?)`, name, typ, "pending", credentialID, resourceID, string(b), "", createdBy, "", "", now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ListReleaseTasks() ([]domain.ReleaseTask, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id,name,type,status,credential_id,resource_id,config_json,created_by,started_at,finished_at,created_at,updated_at FROM release_task ORDER BY id DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReleaseTask
	for rows.Next() {
		var t domain.ReleaseTask
		if err := rows.Scan(&t.ID, &t.Name, &t.Type, &t.Status, &t.CredentialID, &t.ResourceID, &t.Config, &t.CreatedBy, &t.StartedAt, &t.FinishedAt, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func GetReleaseTask(id int64) (*domain.ReleaseTask, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var t domain.ReleaseTask
	err = db.QueryRow(`SELECT id,name,type,status,credential_id,resource_id,config_json,log_text,created_by,started_at,finished_at,created_at,updated_at FROM release_task WHERE id=?`, id).
		Scan(&t.ID, &t.Name, &t.Type, &t.Status, &t.CredentialID, &t.ResourceID, &t.Config, &t.LogText, &t.CreatedBy, &t.StartedAt, &t.FinishedAt, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func UpdateReleaseTaskStatus(id int64, status, logText, startedAt, finishedAt string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`UPDATE release_task SET status=?, log_text=?, started_at=CASE WHEN ?!='' THEN ? ELSE started_at END, finished_at=?, updated_at=? WHERE id=?`,
		status, logText, startedAt, startedAt, finishedAt, domain.Now(), id)
	return err
}

func AppendReleaseTaskLog(id int64, chunk string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`UPDATE release_task SET log_text = CASE WHEN length(log_text) > 256000 THEN log_text ELSE log_text || ? END, updated_at=? WHERE id=?`, chunk, domain.Now(), id)
	return err
}

func MarkReleaseTaskRunning(id int64) (bool, error) {
	db, err := Open()
	if err != nil {
		return false, err
	}
	defer db.Close()
	now := domain.Now()
	res, err := db.Exec(`UPDATE release_task SET status='running', log_text='', started_at=?, finished_at='', updated_at=? WHERE id=? AND status IN ('pending','failed','success')`, now, now, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func FinishReleaseTask(id int64, status, logText string) error {
	return UpdateReleaseTaskStatus(id, status, logText, "", domain.Now())
}

func ReleaseKeepRuns() int {
	n := 10
	if db, err := Open(); err == nil {
		var v string
		_ = db.QueryRow(`SELECT value FROM release_setting WHERE key='keep_runs'`).Scan(&v)
		db.Close()
		v = strings.TrimSpace(v)
		if v != "" {
			fmt.Sscanf(v, "%d", &n)
		}
	}
	if n <= 0 {
		v := strings.TrimSpace(EnvOr("OMNIX_RELEASE_KEEP_RUNS", "10"))
		fmt.Sscanf(v, "%d", &n)
	}
	if n <= 0 {
		n = 10
	}
	if n > 100 {
		n = 100
	}
	return n
}

func GetReleaseKeepRuns() (int, error) { return ReleaseKeepRuns(), nil }

func SetReleaseKeepRuns(n int) error {
	if n <= 0 || n > 100 {
		return &domain.ValidationError{Messages: []string{"保留次数需在 1-100 之间"}}
	}
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO release_setting(key,value) VALUES('keep_runs',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value`, fmt.Sprintf("%d", n))
	return err
}

func CreateReleaseTaskRun(taskID int64, taskName, createdBy string) (int64, error) {
	db, err := Open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	now := domain.Now()
	res, err := db.Exec(`INSERT INTO release_task_run(task_id,task_name,status,log_text,created_by,started_at,finished_at,created_at) VALUES(?,?,?,?,?,?,?,?)`,
		taskID, taskName, "running", "", createdBy, now, "", now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func AppendReleaseTaskRunLog(taskID, runID int64, chunk string) error {
	if chunk == "" {
		return nil
	}
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	now := domain.Now()
	if runID > 0 {
		_, _ = db.Exec(`UPDATE release_task_run SET log_text = CASE WHEN length(log_text) > 256000 THEN log_text ELSE log_text || ? END WHERE id=? AND task_id=?`, chunk, runID, taskID)
	}
	_, err = db.Exec(`UPDATE release_task SET log_text = CASE WHEN length(log_text) > 256000 THEN log_text ELSE log_text || ? END, updated_at=? WHERE id=?`, chunk, now, taskID)
	return err
}

func FinishReleaseTaskRun(taskID, runID int64, status, logText string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	now := domain.Now()
	if runID > 0 {
		_, _ = db.Exec(`UPDATE release_task_run SET status=?, log_text=?, finished_at=? WHERE id=? AND task_id=?`, status, logText, now, runID, taskID)
	}
	_, err = db.Exec(`UPDATE release_task SET status=?, log_text=?, finished_at=?, updated_at=? WHERE id=?`, status, logText, now, now, taskID)
	if err != nil {
		return err
	}
	return cleanupReleaseTaskRuns(db, taskID)
}

func cleanupReleaseTaskRuns(db *sql.DB, taskID int64) error {
	keep := ReleaseKeepRuns()
	_, err := db.Exec(`DELETE FROM release_task_run WHERE task_id=? AND id NOT IN (SELECT id FROM release_task_run WHERE task_id=? ORDER BY id DESC LIMIT ?)`, taskID, taskID, keep)
	return err
}

func ListReleaseTaskRuns(taskID int64, limit int) ([]domain.ReleaseTaskRun, error) {
	if limit <= 0 {
		limit = ReleaseKeepRuns()
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id,task_id,task_name,status,log_text,created_by,started_at,finished_at,created_at FROM release_task_run WHERE task_id=? ORDER BY id DESC LIMIT ?`, taskID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReleaseTaskRun
	for rows.Next() {
		var it domain.ReleaseTaskRun
		if err := rows.Scan(&it.ID, &it.TaskID, &it.TaskName, &it.Status, &it.LogText, &it.CreatedBy, &it.StartedAt, &it.FinishedAt, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func UpdateReleaseTask(id int64, name, typ string, credentialID, resourceID int64, config map[string]any) error {
	name = strings.TrimSpace(name)
	typ = strings.TrimSpace(typ)
	if name == "" {
		return &domain.ValidationError{Messages: []string{"缺少必填字段: name"}}
	}
	if !domain.Contains(domain.ReleaseTaskTypes, typ) {
		return &domain.ValidationError{Messages: []string{"type 无效"}}
	}
	if credentialID <= 0 {
		return &domain.ValidationError{Messages: []string{"缺少必填字段: credential_id"}}
	}
	b, _ := json.Marshal(config)
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := db.Exec(`UPDATE release_task SET name=?, type=?, credential_id=?, resource_id=?, config_json=?, updated_at=? WHERE id=? AND status <> 'running'`,
		name, typ, credentialID, resourceID, string(b), domain.Now(), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("任务不存在或正在执行中")
	}
	return nil
}
