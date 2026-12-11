package app

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/pbkdf2"
	_ "modernc.org/sqlite"
)

var (
	Types          = []string{"物理服务器", "云主机", "数据库", "其他"}
	Statuses       = []string{"空闲", "在用", "维护中", "已回收"}
	Roles          = []string{"admin", "ops", "requester"}
	TicketTypes    = []string{"申请", "回收"}
	TicketStatuses = []string{"待审批", "已驳回", "待处理", "处理中", "已完成", "已取消"}
	BillingCycles  = []string{"", "月付", "年付", "按量", "一次性"}
	Required       = []string{"name", "type", "status", "owner", "department"}
	Columns        = []string{
		"name", "type", "provider", "external_id", "cloud_account_id", "spec", "ip", "private_ip",
		"region", "status", "owner", "department", "business_system",
		"cost_center", "purchased_on", "expires_on", "billing_cycle", "cost_amount", "currency", "released_at", "tags", "notes",
	}
)

var dbPath = envOr("OMNIX_DB", "omnix.db")

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

const schema = `
CREATE TABLE IF NOT EXISTS user (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('admin', 'ops', 'requester'))
);
CREATE TABLE IF NOT EXISTS resource (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  external_id TEXT NOT NULL DEFAULT '',
  cloud_account_id INTEGER,
  spec TEXT NOT NULL DEFAULT '',
  ip TEXT NOT NULL DEFAULT '',
  private_ip TEXT NOT NULL DEFAULT '',
  region TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  owner TEXT NOT NULL,
  department TEXT NOT NULL,
  business_system TEXT NOT NULL DEFAULT '',
  cost_center TEXT NOT NULL DEFAULT '',
  purchased_on TEXT NOT NULL DEFAULT '',
  expires_on TEXT NOT NULL DEFAULT '',
  billing_cycle TEXT NOT NULL DEFAULT '',
  cost_amount TEXT NOT NULL DEFAULT '',
  currency TEXT NOT NULL DEFAULT 'CNY',
  released_at TEXT NOT NULL DEFAULT '',
  tags TEXT NOT NULL DEFAULT '[]',
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_resource_cloud_identity
  ON resource(IFNULL(cloud_account_id, 0), external_id)
  WHERE external_id <> '';
CREATE TABLE IF NOT EXISTS resource_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  resource_id INTEGER NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  changes TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS ticket (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  type TEXT NOT NULL CHECK (type IN ('申请', '回收')),
  title TEXT NOT NULL,
  requester TEXT NOT NULL,
  department TEXT NOT NULL DEFAULT '',
  resource_type TEXT NOT NULL DEFAULT '',
  spec TEXT NOT NULL DEFAULT '',
  quantity INTEGER NOT NULL DEFAULT 1,
  purpose TEXT NOT NULL DEFAULT '',
  due_date TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  reject_reason TEXT NOT NULL DEFAULT '',
  assignee TEXT NOT NULL DEFAULT '',
  resource_id INTEGER,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS ticket_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ticket_id INTEGER NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  changes TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS action_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  resource_id INTEGER NOT NULL,
  actor TEXT NOT NULL,
  action_id TEXT NOT NULL,
  action_name TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  connector TEXT NOT NULL,
  target_url TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
`

type ValidationError struct {
	Messages []string
}

func (e *ValidationError) Error() string { return strings.Join(e.Messages, "；") }

func validationError(messages ...string) *ValidationError {
	return &ValidationError{Messages: messages}
}

type ImportRowError struct {
	Line   int      `json:"row"`
	Name   string   `json:"name"`
	Errors []string `json:"errors"`
}

type ImportValidationError struct {
	Rows []ImportRowError
}

func (e *ImportValidationError) Error() string { return "导入校验失败" }

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         string
}

type Resource struct {
	ID             int64
	Name           string
	Type           string
	Provider       string
	ExternalID     string
	CloudAccountID sql.NullInt64
	Spec           string
	IP             string
	PrivateIP      string
	Region         string
	Status         string
	Owner          string
	Department     string
	BusinessSystem string
	CostCenter     string
	PurchasedOn    string
	ExpiresOn      string
	BillingCycle   string
	CostAmount     string
	Currency       string
	ReleasedAt     string
	Tags           string
	Notes          string
	CreatedAt      string
	UpdatedAt      string
}

func (r Resource) CloudAccountIDValue() any {
	if r.CloudAccountID.Valid {
		return r.CloudAccountID.Int64
	}
	return nil
}

func (r Resource) CloudAccountIDString() string {
	if r.CloudAccountID.Valid {
		return strconv.FormatInt(r.CloudAccountID.Int64, 10)
	}
	return ""
}

func (r Resource) TagsList() []string {
	var list []string
	if err := json.Unmarshal([]byte(r.Tags), &list); err == nil {
		return list
	}
	var out []string
	for _, t := range strings.Split(r.Tags, ";") {
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

type Log struct {
	ID        int64
	Actor     string
	Action    string
	Changes   map[string]any
	CreatedAt string
}

type ChangeRow struct {
	Field string `json:"field"`
	Text  string `json:"text"`
}

// Rows 把日志变更展开为模板可直接渲染的键值文本。
func (l Log) Rows() []ChangeRow {
	fields := make([]string, 0, len(l.Changes))
	for f := range l.Changes {
		fields = append(fields, f)
	}
	sort.Strings(fields)
	rows := make([]ChangeRow, 0, len(fields))
	for _, f := range fields {
		rows = append(rows, ChangeRow{Field: f, Text: changeText(l.Changes[f])})
	}
	return rows
}

func changeText(value any) string {
	if m, ok := value.(map[string]any); ok {
		return valueOrEmpty(m["from"]) + " → " + valueOrEmpty(m["to"])
	}
	return fmt.Sprint(value)
}

func valueOrEmpty(v any) string {
	if v == nil {
		return "空"
	}
	s := fmt.Sprint(v)
	if s == "" {
		return "空"
	}
	return s
}

type Ticket struct {
	ID           int64
	Type         string
	Title        string
	Requester    string
	Department   string
	ResourceType string
	Spec         string
	Quantity     int
	Purpose      string
	DueDate      string
	Status       string
	RejectReason string
	Assignee     string
	ResourceID   sql.NullInt64
	CreatedAt    string
	UpdatedAt    string
}

func now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05-07:00")
}

func open() (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func initDB() error {
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	if err := migrateUserRole(db); err != nil {
		return err
	}
	if err := migrateActionLog(db); err != nil {
		return err
	}
	if err := migrateResourceTable(db); err != nil {
		return err
	}
	if err := migrateCloudAccount(db); err != nil {
		return err
	}
	return migrateNotificationSent(db)
}

func migrateResourceTable(db *sql.DB) error {
	var ddl string
	err := db.QueryRow("SELECT sql FROM sqlite_master WHERE type='table' AND name='resource'").Scan(&ddl)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	// 已是新结构（无 name UNIQUE 且含 released_at）则只确保索引存在。
	if !strings.Contains(strings.ToUpper(ddl), "NAME TEXT NOT NULL UNIQUE") && strings.Contains(ddl, "released_at") {
		_, err = db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_resource_cloud_identity ON resource(IFNULL(cloud_account_id, 0), external_id) WHERE external_id <> ''`)
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	stmts := []string{
		`ALTER TABLE resource RENAME TO resource_old`,
		`CREATE TABLE resource (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  external_id TEXT NOT NULL DEFAULT '',
  cloud_account_id INTEGER,
  spec TEXT NOT NULL DEFAULT '',
  ip TEXT NOT NULL DEFAULT '',
  private_ip TEXT NOT NULL DEFAULT '',
  region TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  owner TEXT NOT NULL,
  department TEXT NOT NULL,
  business_system TEXT NOT NULL DEFAULT '',
  cost_center TEXT NOT NULL DEFAULT '',
  purchased_on TEXT NOT NULL DEFAULT '',
  expires_on TEXT NOT NULL DEFAULT '',
  billing_cycle TEXT NOT NULL DEFAULT '',
  cost_amount TEXT NOT NULL DEFAULT '',
  currency TEXT NOT NULL DEFAULT 'CNY',
  released_at TEXT NOT NULL DEFAULT '',
  tags TEXT NOT NULL DEFAULT '[]',
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
)`,
		`INSERT INTO resource (id, name, type, provider, external_id, cloud_account_id, spec, ip, private_ip, region, status, owner, department, business_system, cost_center, purchased_on, expires_on, billing_cycle, cost_amount, currency, released_at, tags, notes, created_at, updated_at)
SELECT id, name, type, provider, external_id, NULL, spec, ip, private_ip, region, status, owner, department, business_system, cost_center, '', '', '', '', 'CNY', '', COALESCE(tags,'[]'), COALESCE(notes,''), created_at, updated_at FROM resource_old`,
		`DROP TABLE resource_old`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_resource_cloud_identity ON resource(IFNULL(cloud_account_id, 0), external_id) WHERE external_id <> ''`,
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func migrateActionLog(db *sql.DB) error {
	rows, err := db.Query("PRAGMA table_info(action_log)")
	if err != nil {
		return err
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return err
		}
		cols[name] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if !cols["callback_token"] {
		if _, err := db.Exec("ALTER TABLE action_log ADD COLUMN callback_token TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
	}
	if !cols["updated_at"] {
		if _, err := db.Exec("ALTER TABLE action_log ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
	}
	return nil
}

// migrateUserRole 旧库的 user 表把角色限制为 admin/ops，需重建以支持 requester。
func migrateUserRole(db *sql.DB) error {
	var ddl string
	err := db.QueryRow(
		"SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'user'",
	).Scan(&ddl)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && strings.Contains(ddl, "requester")) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		ALTER TABLE user RENAME TO user_old;
		CREATE TABLE user (
		  id INTEGER PRIMARY KEY AUTOINCREMENT,
		  username TEXT NOT NULL UNIQUE,
		  password_hash TEXT NOT NULL,
		  role TEXT NOT NULL CHECK (role IN ('admin', 'ops', 'requester'))
		);
		INSERT INTO user (id, username, password_hash, role)
		  SELECT id, username, password_hash, role FROM user_old;
		DROP TABLE user_old;
	`)
	return err
}

// ---- 认证 ----

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	digest := pbkdf2.Key([]byte(password), salt, 100_000, 32, sha256.New)
	return fmt.Sprintf("pbkdf2_sha256$100000$%s$%s",
		hex.EncodeToString(salt), hex.EncodeToString(digest)), nil
}

func verifyPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2_sha256" {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	actual := pbkdf2.Key([]byte(password), salt, iterations, len(expected), sha256.New)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func createUser(username, password, role string) error {
	if !contains(Roles, role) {
		return fmt.Errorf("未知角色: %s", role)
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(
		"INSERT INTO user (username, password_hash, role) VALUES (?, ?, ?)",
		username, hash, role,
	)
	return err
}

func getUser(username string) (*User, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var u User
	err = db.QueryRow(
		"SELECT id, username, password_hash, role FROM user WHERE username = ?", username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func listUsers() ([]User, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT id, username, role FROM user ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func initAdmin(username, password string) (string, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return "", err
	}
	db, err := open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	var id int64
	err = db.QueryRow("SELECT id FROM user WHERE username = ?", username).Scan(&id)
	if err == nil {
		_, err = db.Exec(
			"UPDATE user SET password_hash = ?, role = 'admin' WHERE id = ?", hash, id,
		)
		return "updated", err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	_, err = db.Exec(
		"INSERT INTO user (username, password_hash, role) VALUES (?, ?, 'admin')",
		username, hash,
	)
	return "created", err
}

// ---- 资源 ----

func clean(data map[string]string) map[string]string {
	out := make(map[string]string, len(Columns))
	for _, col := range Columns {
		out[col] = strings.TrimSpace(data[col])
	}
	tags := out["tags"]
	if tags != "" && !strings.HasPrefix(tags, "[") {
		var parts []string
		for _, t := range strings.Split(tags, ";") {
			if t = strings.TrimSpace(t); t != "" {
				parts = append(parts, t)
			}
		}
		encoded, _ := json.Marshal(parts)
		out["tags"] = string(encoded)
	} else if tags == "" {
		out["tags"] = "[]"
	}
	if out["currency"] == "" {
		out["currency"] = "CNY"
	}
	out["currency"] = strings.ToUpper(out["currency"])
	out["cloud_account_id"] = strings.TrimSpace(out["cloud_account_id"])
	out["cost_amount"] = strings.TrimSpace(out["cost_amount"])
	out["purchased_on"] = strings.TrimSpace(out["purchased_on"])
	out["expires_on"] = strings.TrimSpace(out["expires_on"])
	out["released_at"] = strings.TrimSpace(out["released_at"])
	return out
}

func validate(data map[string]string) []string {
	var errors []string
	for _, field := range Required {
		if data[field] == "" {
			errors = append(errors, "缺少必填字段: "+field)
		}
	}
	if t := data["type"]; t != "" && !contains(Types, t) {
		errors = append(errors, "类型无效: "+t)
	}
	if s := data["status"]; s != "" && !contains(Statuses, s) {
		errors = append(errors, "状态无效: "+s)
	}
	if b := data["billing_cycle"]; b != "" && !contains(BillingCycles, b) {
		errors = append(errors, "计费周期无效: "+b)
	}
	for _, f := range []string{"purchased_on", "expires_on"} {
		if v := data[f]; v != "" && !isValidDate(v) {
			errors = append(errors, "日期格式无效: "+f)
		}
	}
	if v := data["released_at"]; v != "" && !isValidDateTime(v) {
		errors = append(errors, "日期格式无效: released_at")
	}
	if v := data["cost_amount"]; v != "" && !isValidAmount(v) {
		errors = append(errors, "金额格式无效: cost_amount")
	}
	if v := data["cloud_account_id"]; v != "" {
		if _, err := strconv.ParseInt(v, 10, 64); err != nil {
			errors = append(errors, "cloud_account_id 格式无效")
		}
	}
	return errors
}

func isValidDate(v string) bool {
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

func isValidDateTime(v string) bool {
	if _, err := time.Parse(time.RFC3339, v); err == nil {
		return true
	}
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

func isValidAmount(v string) bool {
	if v == "" {
		return true
	}
	// allow plain decimal like 123 or 123.45
	dot := false
	for i, r := range v {
		if r == '.' {
			if dot || i == 0 || i == len(v)-1 {
				return false
			}
			dot = true
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return v != "."
}

const resourceSelect = `SELECT id, name, type, provider, external_id, cloud_account_id, spec, ip, private_ip,
	region, status, owner, department, business_system, cost_center, purchased_on, expires_on, billing_cycle, cost_amount, currency, released_at, tags, notes,
	created_at, updated_at FROM resource`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanResource(s rowScanner) (Resource, error) {
	var r Resource
	err := s.Scan(
		&r.ID, &r.Name, &r.Type, &r.Provider, &r.ExternalID, &r.CloudAccountID, &r.Spec, &r.IP,
		&r.PrivateIP, &r.Region, &r.Status, &r.Owner, &r.Department,
		&r.BusinessSystem, &r.CostCenter, &r.PurchasedOn, &r.ExpiresOn, &r.BillingCycle, &r.CostAmount, &r.Currency, &r.ReleasedAt, &r.Tags, &r.Notes,
		&r.CreatedAt, &r.UpdatedAt,
	)
	return r, err
}

func addLog(tx *sql.Tx, resourceID int64, actor, action string, changes map[string]any) error {
	if actor == "" {
		actor = "system"
	}
	encoded, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		"INSERT INTO resource_log (resource_id, actor, action, changes, created_at)"+
			" VALUES (?, ?, ?, ?, ?)",
		resourceID, actor, action, string(encoded), now(),
	)
	return err
}

func resourceValue(col string, data map[string]string) any {
	v := data[col]
	if col == "cloud_account_id" {
		if v == "" {
			return nil
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil
		}
		return n
	}
	return v
}

func resourceValues(data map[string]string) []any {
	values := make([]any, 0, len(Columns))
	for _, col := range Columns {
		values = append(values, resourceValue(col, data))
	}
	return values
}

func insertResource(tx *sql.Tx, data map[string]string, actor string) (int64, error) {
	cols := append(append([]string{}, Columns...), "created_at", "updated_at")
	timestamp := now()
	values := resourceValues(data)
	values = append(values, timestamp, timestamp)
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",")
	result, err := tx.Exec(
		fmt.Sprintf("INSERT INTO resource (%s) VALUES (%s)", strings.Join(cols, ","), placeholders),
		values...,
	)
	if err != nil {
		return 0, mapResourceWriteError(err, data)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	changes := map[string]any{}
	for _, col := range Columns {
		if data[col] != "" {
			changes[col] = data[col]
		}
	}
	if err := addLog(tx, id, actor, "create", changes); err != nil {
		return 0, err
	}
	return id, nil
}

func isResourceIdentityConflict(err error, data map[string]string) bool {
	if err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		return false
	}
	return strings.TrimSpace(data["external_id"]) != ""
}

func mapResourceWriteError(err error, data map[string]string) error {
	if isResourceIdentityConflict(err, data) {
		return validationError("云资源已存在: " + data["external_id"])
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return validationError("名称已存在: " + data["name"])
	}
	return err
}

func nameWarningsTx(tx *sql.Tx, name string, excludeID int64) ([]string, error) {
	var count int
	err := tx.QueryRow("SELECT COUNT(1) FROM resource WHERE name = ? AND id <> ?", name, excludeID).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return []string{"名称与已有资源重复: " + name}, nil
	}
	return nil, nil
}

func createResource(data map[string]string, actor string) (int64, []string, error) {
	cleaned := clean(data)
	if messages := validate(cleaned); len(messages) > 0 {
		return 0, nil, &ValidationError{Messages: messages}
	}
	db, err := open()
	if err != nil {
		return 0, nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return 0, nil, err
	}
	warnings, err := nameWarningsTx(tx, cleaned["name"], 0)
	if err != nil {
		tx.Rollback()
		return 0, nil, err
	}
	id, err := insertResource(tx, cleaned, actor)
	if err != nil {
		tx.Rollback()
		return 0, nil, err
	}
	return id, warnings, tx.Commit()
}

func updateResource(resourceID int64, data map[string]string, actor string) (map[string]any, []string, error) {
	cleaned := clean(data)
	if messages := validate(cleaned); len(messages) > 0 {
		return nil, nil, &ValidationError{Messages: messages}
	}
	db, err := open()
	if err != nil {
		return nil, nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, nil, err
	}
	old, err := scanResource(tx.QueryRow(resourceSelect+" WHERE id = ?", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return nil, nil, nil
	}
	if err != nil {
		tx.Rollback()
		return nil, nil, err
	}
	warnings, err := nameWarningsTx(tx, cleaned["name"], resourceID)
	if err != nil {
		tx.Rollback()
		return nil, nil, err
	}
	changes := map[string]any{}
	for _, col := range Columns {
		if oldValue := resourceColumn(old, col); oldValue != cleaned[col] {
			changes[col] = map[string]any{"from": oldValue, "to": cleaned[col]}
		}
	}
	assignments := make([]string, 0, len(Columns))
	values := make([]any, 0, len(Columns)+2)
	for _, col := range Columns {
		assignments = append(assignments, col+" = ?")
		values = append(values, resourceValue(col, cleaned))
	}
	values = append(values, now(), resourceID)
	if _, err := tx.Exec(
		"UPDATE resource SET "+strings.Join(assignments, ", ")+", updated_at = ? WHERE id = ?",
		values...,
	); err != nil {
		tx.Rollback()
		return nil, nil, mapResourceWriteError(err, cleaned)
	}
	if len(changes) > 0 {
		if err := addLog(tx, resourceID, actor, "update", changes); err != nil {
			tx.Rollback()
			return nil, nil, err
		}
	}
	return changes, warnings, tx.Commit()
}

func resourceColumn(r Resource, col string) string {
	switch col {
	case "name":
		return r.Name
	case "type":
		return r.Type
	case "provider":
		return r.Provider
	case "external_id":
		return r.ExternalID
	case "cloud_account_id":
		return r.CloudAccountIDString()
	case "spec":
		return r.Spec
	case "ip":
		return r.IP
	case "private_ip":
		return r.PrivateIP
	case "region":
		return r.Region
	case "status":
		return r.Status
	case "owner":
		return r.Owner
	case "department":
		return r.Department
	case "business_system":
		return r.BusinessSystem
	case "cost_center":
		return r.CostCenter
	case "purchased_on":
		return r.PurchasedOn
	case "expires_on":
		return r.ExpiresOn
	case "billing_cycle":
		return r.BillingCycle
	case "cost_amount":
		return r.CostAmount
	case "currency":
		return r.Currency
	case "released_at":
		return r.ReleasedAt
	case "tags":
		return r.Tags
	case "notes":
		return r.Notes
	}
	return ""
}

func deleteResource(resourceID int64, actor string) (bool, error) {
	db, err := open()
	if err != nil {
		return false, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	old, err := scanResource(tx.QueryRow(resourceSelect+" WHERE id = ?", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return false, nil
	}
	if err != nil {
		tx.Rollback()
		return false, err
	}
	changes := map[string]any{}
	for _, col := range Columns {
		if v := resourceColumn(old, col); v != "" {
			changes[col] = v
		}
	}
	if err := addLog(tx, resourceID, actor, "delete", changes); err != nil {
		tx.Rollback()
		return false, err
	}
	if _, err := tx.Exec("DELETE FROM resource WHERE id = ?", resourceID); err != nil {
		tx.Rollback()
		return false, err
	}
	return true, tx.Commit()
}

func getResource(resourceID int64) (*Resource, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	r, err := scanResource(db.QueryRow(resourceSelect+" WHERE id = ?", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func findResourceByProviderExternal(provider, externalID string) (*Resource, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	r, err := scanResource(db.QueryRow(resourceSelect+" WHERE provider = ? AND external_id = ?", provider, externalID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func findResourceByAccountExternal(accountID int64, externalID string) (*Resource, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	row := db.QueryRow(resourceSelect+" WHERE IFNULL(cloud_account_id,0)=? AND external_id=?", accountID, externalID)
	r, err := scanResource(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

var cloudSyncFields = []string{"name", "type", "provider", "external_id", "spec", "ip", "private_ip", "region", "status", "cloud_account_id"}

func providerDisplayName(code string) string {
	switch strings.TrimSpace(code) {
	case "aliyun", "阿里云":
		return "阿里云"
	case "tencent", "腾讯云":
		return "腾讯云"
	case "aws", "AWS":
		return "AWS"
	default:
		return code
	}
}

func upsertSyncedResource(data map[string]string, actor string) (string, error) {
	return upsertSyncedResourceForAccount(0, data, actor)
}

func upsertSyncedResourceForAccount(cloudAccountID int64, data map[string]string, actor string) (string, error) {
	cleaned := clean(data)
	if cloudAccountID > 0 {
		cleaned["cloud_account_id"] = fmt.Sprintf("%d", cloudAccountID)
	}
	if strings.TrimSpace(cleaned["provider"]) == "" || strings.TrimSpace(cleaned["external_id"]) == "" {
		return "", validationError("缺少 provider 或 external_id")
	}
	if cleaned["owner"] == "" {
		cleaned["owner"] = "待分配"
	}
	if cleaned["department"] == "" {
		cleaned["department"] = "未分配"
	}
	if messages := validate(cleaned); len(messages) > 0 {
		return "", &ValidationError{Messages: messages}
	}
	db, err := open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	old, err := scanResource(tx.QueryRow(resourceSelect+" WHERE IFNULL(cloud_account_id,0)=? AND external_id=?", cloudAccountID, cleaned["external_id"]))
	if errors.Is(err, sql.ErrNoRows) {
		id, err := insertResource(tx, cleaned, actor)
		if err != nil {
			tx.Rollback()
			return "", err
		}
		_ = id
		return "created", tx.Commit()
	}
	if err != nil {
		tx.Rollback()
		return "", err
	}
	changes := map[string]any{}
	for _, col := range cloudSyncFields {
		if ov := resourceColumn(old, col); ov != cleaned[col] {
			changes[col] = map[string]any{"from": ov, "to": cleaned[col]}
		}
	}
	if len(changes) == 0 {
		tx.Rollback()
		return "unchanged", nil
	}
	assignments := make([]string, 0, len(cloudSyncFields)+1)
	values := make([]any, 0, len(cloudSyncFields)+2)
	for _, col := range cloudSyncFields {
		assignments = append(assignments, col+" = ?")
		values = append(values, cleaned[col])
	}
	values = append(values, now(), old.ID)
	if _, err := tx.Exec("UPDATE resource SET "+strings.Join(assignments, ", ")+", updated_at = ? WHERE id = ?", values...); err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "UNIQUE") {
			return "", validationError("云资源已存在: " + cleaned["external_id"])
		}
		return "", err
	}
	if err := addLog(tx, old.ID, actor, "update", changes); err != nil {
		tx.Rollback()
		return "", err
	}
	return "updated", tx.Commit()
}

func listResources(q, rtype, status, department, holding, expiring string) ([]Resource, error) {
	sqlText := resourceSelect + " WHERE 1 = 1"
	var params []any
	if q != "" {
		like := "%" + q + "%"
		sqlText += " AND (name LIKE ? OR ip LIKE ? OR private_ip LIKE ?" +
			" OR owner LIKE ? OR tags LIKE ? OR external_id LIKE ?)"
		params = append(params, like, like, like, like, like, like)
	}
	if rtype != "" {
		sqlText += " AND type = ?"
		params = append(params, rtype)
	}
	if status != "" {
		sqlText += " AND status = ?"
		params = append(params, status)
	}
	if department != "" {
		sqlText += " AND department = ?"
		params = append(params, department)
	}
	switch holding {
	case "", "current":
		sqlText += " AND released_at = ''"
	case "released":
		sqlText += " AND released_at <> ''"
	case "all":
		// no filter
	}
	if expiring == "30" || expiring == "30d" {
		sqlText += " AND released_at = '' AND expires_on <> '' AND expires_on >= date('now') AND expires_on <= date('now', '+30 day')"
	}
	sqlText += " ORDER BY updated_at DESC, id DESC"
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(sqlText, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var resources []Resource
	for rows.Next() {
		r, err := scanResource(rows)
		if err != nil {
			return nil, err
		}
		resources = append(resources, r)
	}
	return resources, rows.Err()
}

func listDepartments() ([]string, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(
		"SELECT DISTINCT department FROM resource WHERE department <> '' ORDER BY department",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var departments []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		departments = append(departments, d)
	}
	return departments, rows.Err()
}

func listLogs(resourceID int64) ([]Log, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(
		"SELECT id, actor, action, changes, created_at FROM resource_log"+
			" WHERE resource_id = ? ORDER BY id DESC", resourceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []Log
	for rows.Next() {
		var l Log
		var changes string
		if err := rows.Scan(&l.ID, &l.Actor, &l.Action, &changes, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.Changes = decodeChanges(changes)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func decodeChanges(raw string) map[string]any {
	var changes map[string]any
	if err := json.Unmarshal([]byte(raw), &changes); err != nil {
		return map[string]any{"raw": raw}
	}
	return changes
}

func cloudAccountKey(data map[string]string) int64 {
	v := strings.TrimSpace(data["cloud_account_id"])
	if v == "" {
		return 0
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0
	}
	return n
}

func identityKey(data map[string]string) string {
	eid := strings.TrimSpace(data["external_id"])
	if eid == "" {
		return ""
	}
	return fmt.Sprintf("%d\x00%s", cloudAccountKey(data), eid)
}

func importCSV(rows []map[string]string, actor string) (int, []string, error) {
	db, err := open()
	if err != nil {
		return 0, nil, err
	}
	defer db.Close()
	existingIDs := map[string]bool{}
	idRows, err := db.Query("SELECT COALESCE(cloud_account_id,0), external_id FROM resource WHERE external_id <> ''")
	if err != nil {
		return 0, nil, err
	}
	for idRows.Next() {
		var acc int64
		var eid string
		if err := idRows.Scan(&acc, &eid); err != nil {
			idRows.Close()
			return 0, nil, err
		}
		existingIDs[fmt.Sprintf("%d\x00%s", acc, eid)] = true
	}
	idRows.Close()

	prepared := make([]map[string]string, 0, len(rows))
	seenIDs := map[string]bool{}
	var rowErrors []ImportRowError
	var warnings []string
	for i, raw := range rows {
		data := clean(raw)
		messages := validate(data)
		key := identityKey(data)
		if key != "" {
			if existingIDs[key] {
				messages = append(messages, "云资源已存在: "+data["external_id"])
			}
			if seenIDs[key] {
				messages = append(messages, "文件内云资源重复: "+data["external_id"])
			}
		}
		if len(messages) > 0 {
			rowErrors = append(rowErrors, ImportRowError{Line: i + 2, Name: data["name"], Errors: messages})
		}
		if key != "" {
			seenIDs[key] = true
		}
		prepared = append(prepared, data)
	}
	if len(rowErrors) > 0 {
		return 0, nil, &ImportValidationError{Rows: rowErrors}
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, nil, err
	}
	// name duplicates are soft warnings (not blocking)
	seenNames := map[string]bool{}
	for _, data := range prepared {
		if data["name"] != "" && !seenNames[data["name"]] {
			seenNames[data["name"]] = true
			var count int
			if err := tx.QueryRow("SELECT COUNT(1) FROM resource WHERE name = ?", data["name"]).Scan(&count); err != nil {
				tx.Rollback()
				return 0, nil, err
			}
			if count > 0 {
				warnings = append(warnings, "名称与已有资源重复: "+data["name"])
			}
		}
	}
	// also warn for names duplicated inside file
	nameCounts := map[string]int{}
	for _, data := range prepared {
		nameCounts[data["name"]]++
	}
	for name, c := range nameCounts {
		if name != "" && c > 1 {
			warnings = append(warnings, fmt.Sprintf("文件内名称重复: %s (%d条)", name, c))
		}
	}
	for _, data := range prepared {
		if _, err := insertResource(tx, data, actor); err != nil {
			tx.Rollback()
			return 0, nil, err
		}
	}
	return len(prepared), warnings, tx.Commit()
}

// ---- 工单 ----

var transitions = map[string]map[string][]string{
	"申请": {
		"待审批": {"待处理", "已驳回", "已取消"},
		"待处理": {"处理中", "已取消"},
		"处理中": {"已完成"},
	},
	"回收": {
		"待处理": {"处理中", "已取消"},
		"处理中": {"已完成"},
	},
}

const ticketSelect = `SELECT id, type, title, requester, department, resource_type, spec,
	quantity, purpose, due_date, status, reject_reason, assignee, resource_id,
	created_at, updated_at FROM ticket`

func scanTicket(s rowScanner) (Ticket, error) {
	var t Ticket
	err := s.Scan(
		&t.ID, &t.Type, &t.Title, &t.Requester, &t.Department, &t.ResourceType,
		&t.Spec, &t.Quantity, &t.Purpose, &t.DueDate, &t.Status, &t.RejectReason,
		&t.Assignee, &t.ResourceID, &t.CreatedAt, &t.UpdatedAt,
	)
	return t, err
}

func checkTransition(t Ticket, target string) error {
	allowed := transitions[t.Type][t.Status]
	if !contains(allowed, target) {
		return validationError(fmt.Sprintf(
			"工单当前状态为「%s」，不能变更为「%s」", t.Status, target,
		))
	}
	return nil
}

func addTicketLog(tx *sql.Tx, ticketID int64, actor, action string, changes map[string]any) error {
	if actor == "" {
		actor = "system"
	}
	encoded, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		"INSERT INTO ticket_log (ticket_id, actor, action, changes, created_at)"+
			" VALUES (?, ?, ?, ?, ?)",
		ticketID, actor, action, string(encoded), now(),
	)
	return err
}

func getTicket(ticketID int64) (*Ticket, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	t, err := scanTicket(db.QueryRow(ticketSelect+" WHERE id = ?", ticketID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// listTickets requester 为空表示不限申请人。
func listTickets(requester, status, ttype string) ([]Ticket, error) {
	sqlText := ticketSelect + " WHERE 1 = 1"
	var params []any
	if requester != "" {
		sqlText += " AND requester = ?"
		params = append(params, requester)
	}
	if status != "" {
		sqlText += " AND status = ?"
		params = append(params, status)
	}
	if ttype != "" {
		sqlText += " AND type = ?"
		params = append(params, ttype)
	}
	sqlText += " ORDER BY id DESC"
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(sqlText, params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tickets []Ticket
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, rows.Err()
}

func listTicketLogs(ticketID int64) ([]Log, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(
		"SELECT id, actor, action, changes, created_at FROM ticket_log"+
			" WHERE ticket_id = ? ORDER BY id DESC", ticketID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []Log
	for rows.Next() {
		var l Log
		var changes string
		if err := rows.Scan(&l.ID, &l.Actor, &l.Action, &changes, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.Changes = decodeChanges(changes)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func createApplication(data map[string]string, requester string) (int64, error) {
	resourceType := strings.TrimSpace(data["resource_type"])
	purpose := strings.TrimSpace(data["purpose"])
	var messages []string
	if resourceType == "" {
		messages = append(messages, "缺少资源类型")
	}
	if purpose == "" {
		messages = append(messages, "缺少用途")
	}
	quantity := 1
	if raw := strings.TrimSpace(data["quantity"]); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return 0, validationError("数量必须是整数")
		}
		quantity = parsed
	}
	if quantity < 1 {
		messages = append(messages, "数量至少为 1")
	}
	if len(messages) > 0 {
		return 0, &ValidationError{Messages: messages}
	}
	spec := strings.TrimSpace(data["spec"])
	title := strings.TrimSpace(fmt.Sprintf("%s %s x%d", resourceType, spec, quantity))
	timestamp := now()
	db, err := open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	result, err := tx.Exec(
		`INSERT INTO ticket (type, title, requester, department, resource_type,
		 spec, quantity, purpose, due_date, status, created_at, updated_at)
		 VALUES ('申请', ?, ?, ?, ?, ?, ?, ?, ?, '待审批', ?, ?)`,
		title, requester, strings.TrimSpace(data["department"]), resourceType, spec,
		quantity, purpose, strings.TrimSpace(data["due_date"]), timestamp, timestamp,
	)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	ticketID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	if err := addTicketLog(tx, ticketID, requester, "create", map[string]any{
		"type": "申请", "title": title, "purpose": purpose,
	}); err != nil {
		tx.Rollback()
		return 0, err
	}
	return ticketID, tx.Commit()
}

func createRelease(resourceID int64, requester string) (int64, error) {
	db, err := open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	resource, err := scanResource(tx.QueryRow(resourceSelect+" WHERE id = ?", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return 0, validationError("资源不存在")
	}
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	if resource.Status != "在用" {
		tx.Rollback()
		return 0, validationError("只有在用资源可回收")
	}
	var pendingID int64
	err = tx.QueryRow(
		"SELECT id FROM ticket WHERE type = '回收' AND resource_id = ?"+
			" AND status IN ('待处理', '处理中')", resourceID,
	).Scan(&pendingID)
	if err == nil {
		tx.Rollback()
		return 0, validationError("该资源已有未完成的回收工单")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return 0, err
	}
	timestamp := now()
	title := "回收 " + resource.Name
	result, err := tx.Exec(
		`INSERT INTO ticket (type, title, requester, department, resource_type,
		 resource_id, status, created_at, updated_at)
		 VALUES ('回收', ?, ?, ?, ?, ?, '待处理', ?, ?)`,
		title, requester, resource.Department, resource.Type, resourceID,
		timestamp, timestamp,
	)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	ticketID, err := result.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	if err := addTicketLog(tx, ticketID, requester, "create", map[string]any{
		"type": "回收", "resource": resource.Name,
	}); err != nil {
		tx.Rollback()
		return 0, err
	}
	return ticketID, tx.Commit()
}

func approveTicket(ticketID int64, actor string) error {
	return mutateTicket(ticketID, actor, "approve", func(tx *sql.Tx, t Ticket) error {
		if err := checkTransition(t, "待处理"); err != nil {
			return err
		}
		if _, err := tx.Exec(
			"UPDATE ticket SET status = '待处理', updated_at = ? WHERE id = ?",
			now(), ticketID,
		); err != nil {
			return err
		}
		return addTicketLog(tx, ticketID, actor, "approve", map[string]any{
			"status": map[string]any{"from": t.Status, "to": "待处理"},
		})
	})
}

func rejectTicket(ticketID int64, actor, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return validationError("请填写驳回原因")
	}
	return mutateTicket(ticketID, actor, "reject", func(tx *sql.Tx, t Ticket) error {
		if err := checkTransition(t, "已驳回"); err != nil {
			return err
		}
		if _, err := tx.Exec(
			"UPDATE ticket SET status = '已驳回', reject_reason = ?, updated_at = ? WHERE id = ?",
			reason, now(), ticketID,
		); err != nil {
			return err
		}
		return addTicketLog(tx, ticketID, actor, "reject", map[string]any{
			"status": map[string]any{"from": t.Status, "to": "已驳回"},
			"reason": reason,
		})
	})
}

func startTicket(ticketID int64, actor string) error {
	return mutateTicket(ticketID, actor, "start", func(tx *sql.Tx, t Ticket) error {
		if err := checkTransition(t, "处理中"); err != nil {
			return err
		}
		if _, err := tx.Exec(
			"UPDATE ticket SET status = '处理中', assignee = ?, updated_at = ? WHERE id = ?",
			actor, now(), ticketID,
		); err != nil {
			return err
		}
		return addTicketLog(tx, ticketID, actor, "start", map[string]any{
			"status":   map[string]any{"from": t.Status, "to": "处理中"},
			"assignee": actor,
		})
	})
}

func fulfillTicket(ticketID int64, actor string, resourceID *int64) error {
	return mutateTicket(ticketID, actor, "fulfill", func(tx *sql.Tx, t Ticket) error {
		if err := checkTransition(t, "已完成"); err != nil {
			return err
		}
		if t.Type == "申请" {
			if resourceID == nil {
				return validationError("请选择要分配的资源")
			}
			resource, err := scanResource(tx.QueryRow(resourceSelect+" WHERE id = ?", *resourceID))
			if errors.Is(err, sql.ErrNoRows) {
				return validationError("资源不存在")
			}
			if err != nil {
				return err
			}
			if resource.Status != "空闲" {
				return validationError("只能分配空闲资源")
			}
			if _, err := tx.Exec(
				"UPDATE resource SET status = '在用', updated_at = ? WHERE id = ?",
				now(), *resourceID,
			); err != nil {
				return err
			}
			if _, err := tx.Exec(
				"UPDATE ticket SET status = '已完成', resource_id = ?, updated_at = ? WHERE id = ?",
				*resourceID, now(), ticketID,
			); err != nil {
				return err
			}
			return addTicketLog(tx, ticketID, actor, "fulfill", map[string]any{
				"resource":        resource.Name,
				"resource_status": map[string]any{"from": "空闲", "to": "在用"},
			})
		}

		if !t.ResourceID.Valid {
			return validationError("关联资源不存在")
		}
		resource, err := scanResource(tx.QueryRow(resourceSelect+" WHERE id = ?", t.ResourceID.Int64))
		if errors.Is(err, sql.ErrNoRows) {
			return validationError("关联资源不存在")
		}
		if err != nil {
			return err
		}
		if _, err := tx.Exec(
			"UPDATE resource SET status = '空闲', updated_at = ? WHERE id = ?",
			now(), t.ResourceID.Int64,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(
			"UPDATE ticket SET status = '已完成', updated_at = ? WHERE id = ?",
			now(), ticketID,
		); err != nil {
			return err
		}
		return addTicketLog(tx, ticketID, actor, "fulfill", map[string]any{
			"resource":        resource.Name,
			"resource_status": map[string]any{"from": resource.Status, "to": "空闲"},
		})
	})
}

func cancelTicket(ticketID int64, actor string) error {
	return mutateTicket(ticketID, actor, "cancel", func(tx *sql.Tx, t Ticket) error {
		if err := checkTransition(t, "已取消"); err != nil {
			return err
		}
		if _, err := tx.Exec(
			"UPDATE ticket SET status = '已取消', updated_at = ? WHERE id = ?",
			now(), ticketID,
		); err != nil {
			return err
		}
		return addTicketLog(tx, ticketID, actor, "cancel", map[string]any{
			"status": map[string]any{"from": t.Status, "to": "已取消"},
		})
	})
}

func mutateTicket(ticketID int64, actor, action string, fn func(*sql.Tx, Ticket) error) error {
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	ticket, err := scanTicket(tx.QueryRow(ticketSelect+" WHERE id = ?", ticketID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return validationError("工单不存在")
	}
	if err != nil {
		tx.Rollback()
		return err
	}
	if err := fn(tx, ticket); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}

type ActionLog struct {
	ID            int64
	ResourceID    int64
	Actor         string
	ActionID      string
	ActionName    string
	Provider      string
	Connector     string
	TargetURL     string
	Status        string
	Reason        string
	CallbackToken string
	CreatedAt     string
	UpdatedAt     string
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func addActionLog(resourceID int64, actor, actionID, actionName, provider, connector, targetURL, status, reason string) error {
	_, _, err := insertActionLog(resourceID, actor, actionID, actionName, provider, connector, targetURL, status, reason, "")
	return err
}

func insertActionLog(resourceID int64, actor, actionID, actionName, provider, connector, targetURL, status, reason, callbackToken string) (int64, string, error) {
	db, err := open()
	if err != nil {
		return 0, "", err
	}
	defer db.Close()
	res, err := db.Exec(
		`INSERT INTO action_log
		(resource_id, actor, action_id, action_name, provider, connector, target_url, status, reason, callback_token, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		resourceID, actor, actionID, actionName, provider, connector, targetURL, status, reason, callbackToken, now(), "",
	)
	if err != nil {
		return 0, "", err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, "", err
	}
	return id, callbackToken, nil
}

func updateActionLogStatus(id int64, status, reason string) error {
	db, err := open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec("UPDATE action_log SET status = ?, reason = ?, updated_at = ? WHERE id = ?", status, reason, now(), id)
	return err
}

func getActionLog(id int64) (*ActionLog, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var l ActionLog
	err = db.QueryRow(
		`SELECT id, resource_id, actor, action_id, action_name, provider, connector, target_url, status, reason, callback_token, created_at, updated_at
		FROM action_log WHERE id = ?`, id,
	).Scan(&l.ID, &l.ResourceID, &l.Actor, &l.ActionID, &l.ActionName, &l.Provider, &l.Connector, &l.TargetURL, &l.Status, &l.Reason, &l.CallbackToken, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func listActionLogs(resourceID int64) ([]ActionLog, error) {
	db, err := open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(
		`SELECT id, resource_id, actor, action_id, action_name, provider, connector, target_url, status, reason, callback_token, created_at, updated_at
		FROM action_log WHERE resource_id = ? ORDER BY id DESC`, resourceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ActionLog
	for rows.Next() {
		var l ActionLog
		if err := rows.Scan(&l.ID, &l.ResourceID, &l.Actor, &l.ActionID, &l.ActionName,
			&l.Provider, &l.Connector, &l.TargetURL, &l.Status, &l.Reason, &l.CallbackToken, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
