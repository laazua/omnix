package store

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"omnix/internal/domain"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/pbkdf2"
	_ "modernc.org/sqlite"
)

var DBPath = ""

func dbPath() string {
	if DBPath != "" {
		return DBPath
	}
	return EnvOr("OMNIX_DB", "omnix.db")
}

var (
	globalDB *sql.DB
	DBDriver = ""
	DBDSN    = ""
)

func dbDriver() string {
	if DBDriver != "" {
		return strings.ToLower(DBDriver)
	}
	return strings.ToLower(EnvOr("OMNIX_DB_DRIVER", "sqlite"))
}
func dbDSN() string {
	if DBDSN != "" {
		return DBDSN
	}
	return EnvOr("OMNIX_DB_DSN", "")
}

func EnvOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func IsPostgres() bool { d := dbDriver(); return d == "postgres" || d == "postgresql" || d == "pg" }

func rebind(query string) string {
	if !IsPostgres() {
		return query
	}
	var b strings.Builder
	n := 1
	inSingle := false
	for i := 0; i < len(query); i++ {
		ch := query[i]
		if ch == '\'' {
			inSingle = !inSingle
			b.WriteByte(ch)
			continue
		}
		if ch == '?' && !inSingle {
			b.WriteString("$")
			b.WriteString(strconv.Itoa(n))
			n++
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}

func rebindArgs(args ...any) []any { return args }

const schemaSQLite = `
CREATE TABLE IF NOT EXISTS "user" (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('admin', 'ops', 'requester')),
  session_version INTEGER NOT NULL DEFAULT 1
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

const schemaPostgres = `
CREATE TABLE IF NOT EXISTS "user" (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  username TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK (role IN ('admin', 'ops', 'requester')),
  session_version BIGINT NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS resource (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  external_id TEXT NOT NULL DEFAULT '',
  cloud_account_id BIGINT,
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
CREATE TABLE IF NOT EXISTS resource_log (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  resource_id BIGINT NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  changes TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS ticket (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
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
  resource_id BIGINT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS ticket_log (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  ticket_id BIGINT NOT NULL,
  actor TEXT NOT NULL,
  action TEXT NOT NULL,
  changes TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS action_log (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  resource_id BIGINT NOT NULL,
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

var dbMu sync.Mutex

func InitDB() error {
	dbMu.Lock()
	defer dbMu.Unlock()
	if globalDB != nil {
		_ = globalDB.Close()
		globalDB = nil
	}
	db, err := openDB()
	if err != nil {
		return err
	}
	globalDB = db
	return migrateDB(globalDB)
}

func openDB() (*sql.DB, error) {
	if IsPostgres() {
		dsn := dbDSN()
		if dsn == "" {
			return nil, errors.New("OMNIX_DB_DSN is required when OMNIX_DB_DRIVER=postgres")
		}
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(30 * time.Minute)
		if err := db.Ping(); err != nil {
			db.Close()
			return nil, err
		}
		return db, nil
	}
	path := dbDSN()
	if path == "" {
		path = dbPath()
	}
	db, err := sql.Open("sqlite", path)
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

func Open() (*sql.DB, error) {
	if globalDB == nil {
		return nil, errors.New("database not initialized")
	}
	return globalDB, nil
}

func CloseDB() error {
	dbMu.Lock()
	defer dbMu.Unlock()
	if globalDB == nil {
		return nil
	}
	err := globalDB.Close()
	globalDB = nil
	return err
}

func MigrateUserSessionVersion(db *sql.DB) error {
	if IsPostgres() {
		_, err := db.Exec(`ALTER TABLE "user" ADD COLUMN IF NOT EXISTS session_version BIGINT NOT NULL DEFAULT 1`)
		return err
	}
	rows, err := db.Query(`PRAGMA table_info("user")`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == "session_version" {
			return rows.Err()
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = db.Exec(`ALTER TABLE "user" ADD COLUMN session_version INTEGER NOT NULL DEFAULT 1`)
	return err
}

func migrateDB(db *sql.DB) error {
	schema := schemaSQLite
	if IsPostgres() {
		schema = schemaPostgres
	}
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	if err := MigrateUserRole(db); err != nil {
		return err
	}
	if err := MigrateUserSessionVersion(db); err != nil {
		return err
	}
	if err := MigrateActionLog(db); err != nil {
		return err
	}
	if err := MigrateResourceTable(db); err != nil {
		return err
	}
	if err := MigrateCloudAccount(db); err != nil {
		return err
	}
	if err := MigrateNotificationSent(db); err != nil {
		return err
	}
	if err := MigrateRelease(db); err != nil {
		return err
	}
	if err := MigrateTicket(db); err != nil {
		return err
	}
	if err := MigrateDiagnosis(db); err != nil {
		return err
	}
	return MigrateRBAC(db)
}

func MigrateTicket(db *sql.DB) error {
	_, err := db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_ticket_pending_release ON ticket(resource_id) WHERE type='回收' AND status IN ('待处理','处理中')`)
	return err
}

func MigrateResourceTable(db *sql.DB) error {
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

func MigrateActionLog(db *sql.DB) error {
	if IsPostgres() {
		stmts := []string{
			`ALTER TABLE action_log ADD COLUMN IF NOT EXISTS callback_token TEXT NOT NULL DEFAULT ''`,
			`ALTER TABLE action_log ADD COLUMN IF NOT EXISTS updated_at TEXT NOT NULL DEFAULT ''`,
			`CREATE UNIQUE INDEX IF NOT EXISTS idx_action_log_callback_token ON action_log(callback_token) WHERE callback_token <> ''`,
		}
		for _, stmt := range stmts {
			if _, err := db.Exec(stmt); err != nil {
				return err
			}
		}
		return nil
	}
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
func MigrateUserRole(db *sql.DB) error {
	if IsPostgres() {
		return nil
	}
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
		ALTER TABLE "user" RENAME TO user_old;
		CREATE TABLE "user" (
		  id INTEGER PRIMARY KEY AUTOINCREMENT,
		  username TEXT NOT NULL UNIQUE,
		  password_hash TEXT NOT NULL,
		  role TEXT NOT NULL CHECK (role IN ('admin', 'ops', 'requester'))
		);
		INSERT INTO "user" (id, username, password_hash, role)
		  SELECT id, username, password_hash, role FROM user_old;
		DROP TABLE user_old;
	`)
	return err
}

// ---- 认证 ----

const maxPasswordBytes = 256
const minPasswordBytes = 8

func validatePasswordStrength(username, password string) error {
	msg := "密码强度不足：至少 8 位，且包含大写字母/小写字母/数字/符号中的 3 类，不能与用户名相同或包含用户名"
	if len([]byte(password)) < minPasswordBytes {
		return domain.NewValidationError(msg)
	}
	if len(password) > maxPasswordBytes {
		return domain.NewValidationError("密码长度超过限制")
	}
	var hasUpper, hasLower, hasDigit, hasSymbol bool
	for _, r := range password {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		default:
			hasSymbol = true
		}
	}
	classes := 0
	for _, ok := range []bool{hasUpper, hasLower, hasDigit, hasSymbol} {
		if ok {
			classes++
		}
	}
	if classes < 3 {
		return domain.NewValidationError(msg)
	}
	u := strings.TrimSpace(username)
	if u != "" {
		lp := strings.ToLower(password)
		lu := strings.ToLower(u)
		if lp == lu || strings.Contains(lp, lu) {
			return domain.NewValidationError(msg)
		}
	}
	return nil
}

func HashPassword(password string) (string, error) {
	if len(password) > maxPasswordBytes {
		return "", domain.NewValidationError("密码长度超过限制")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	digest := pbkdf2.Key([]byte(password), salt, 100_000, 32, sha256.New)
	return fmt.Sprintf("pbkdf2_sha256$100000$%s$%s",
		hex.EncodeToString(salt), hex.EncodeToString(digest)), nil
}

func VerifyPassword(password, stored string) bool {
	if len(password) > maxPasswordBytes {
		return false
	}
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

func CreateUser(username, password, role string) error {
	if !domain.Contains(domain.Roles, role) {
		return domain.NewValidationError("未知角色: " + role)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	var uid int64
	if err := tx.QueryRow(
		`INSERT INTO "user" (username, password_hash, role) VALUES ($1, $2, $3) RETURNING id`,
		username, hash, role,
	).Scan(&uid); err != nil {
		tx.Rollback()
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.NewValidationError("用户名已存在")
		}
		return err
	}
	var rid int64
	if err := tx.QueryRow("SELECT id FROM role WHERE code = $1", role).Scan(&rid); err == nil {
		if _, err := tx.Exec("INSERT INTO user_role (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", uid, rid); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func GetUser(username string) (*domain.User, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var u domain.User
	err = db.QueryRow(
		"SELECT id, username, password_hash, role, session_version FROM \"user\" WHERE username = $1", username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.SessionVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if err := loadUserRBAC(db, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func loadUserRBAC(db *sql.DB, u *domain.User) error {
	rows, err := db.Query(`
		SELECT r.id, r.code FROM role r
		JOIN user_role ur ON ur.role_id = r.id
		WHERE ur.user_id = $1 ORDER BY r.id`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	roles := []string{}
	roleIDs := []int64{}
	for rows.Next() {
		var id int64
		var c string
		if err := rows.Scan(&id, &c); err != nil {
			return err
		}
		roleIDs = append(roleIDs, id)
		roles = append(roles, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	u.Roles = roles
	u.RoleIDs = roleIDs
	if len(roles) > 0 {
		u.Role = roles[0]
	}
	perms, err := userPermissionCodes(db, u.ID)
	if err != nil {
		return err
	}
	u.Permissions = perms
	return nil
}

func ListUsers() ([]domain.User, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id, username, role FROM "user" ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []domain.User
	byID := map[int64]int{}
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role); err != nil {
			return nil, err
		}
		byID[u.ID] = len(users)
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rrows, err := db.Query(`SELECT ur.user_id, r.id, r.code FROM user_role ur JOIN role r ON r.id=ur.role_id ORDER BY ur.user_id, r.id`)
	if err != nil {
		return nil, err
	}
	defer rrows.Close()
	for rrows.Next() {
		var uid, rid int64
		var code string
		if err := rrows.Scan(&uid, &rid, &code); err != nil {
			return nil, err
		}
		if i, ok := byID[uid]; ok {
			users[i].Roles = append(users[i].Roles, code)
			users[i].RoleIDs = append(users[i].RoleIDs, rid)
			if len(users[i].Roles) > 0 {
				users[i].Role = users[i].Roles[0]
			}
		}
	}
	return users, rrows.Err()
}

func InitAdmin(username, password string) (string, error) {
	username = strings.TrimSpace(username)
	if username == "" || strings.TrimSpace(password) == "" {
		return "", domain.NewValidationError("管理员用户名和密码不能为空")
	}
	if err := validatePasswordStrength(username, password); err != nil {
		return "", err
	}
	db, err := Open()
	if err != nil {
		return "", err
	}
	var id int64
	err = db.QueryRow(`SELECT id FROM "user" WHERE username = $1`, username).Scan(&id)
	if err == nil {
		// 安全默认：不在启动引导时覆盖既有管理员密码/角色。
		return "exists", bindAdminRole(db, id)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return "", err
	}
	if err := db.QueryRow(
		`INSERT INTO "user" (username, password_hash, role) VALUES ($1, $2, 'admin') RETURNING id`,
		username, hash,
	).Scan(&id); err != nil {
		return "", err
	}
	return "created", bindAdminRole(db, id)
}

func bindAdminRole(db *sql.DB, userID int64) error {
	var rid int64
	if err := db.QueryRow("SELECT id FROM role WHERE code = 'admin'").Scan(&rid); err != nil {
		return err
	}
	_, err := db.Exec("INSERT INTO user_role (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", userID, rid)
	return err
}

// ---- 资源 ----

const ResourceSelect = `SELECT id, name, type, provider, external_id, cloud_account_id, spec, ip, private_ip,
	region, status, owner, department, business_system, cost_center, purchased_on, expires_on, billing_cycle, cost_amount, currency, released_at, tags, notes,
	created_at, updated_at FROM resource`

type rowScanner interface {
	Scan(dest ...any) error
}

func ScanResource(s rowScanner) (domain.Resource, error) {
	var r domain.Resource
	err := s.Scan(
		&r.ID, &r.Name, &r.Type, &r.Provider, &r.ExternalID, &r.CloudAccountID, &r.Spec, &r.IP,
		&r.PrivateIP, &r.Region, &r.Status, &r.Owner, &r.Department,
		&r.BusinessSystem, &r.CostCenter, &r.PurchasedOn, &r.ExpiresOn, &r.BillingCycle, &r.CostAmount, &r.Currency, &r.ReleasedAt, &r.Tags, &r.Notes,
		&r.CreatedAt, &r.UpdatedAt,
	)
	return r, err
}

func AddLog(tx *sql.Tx, resourceID int64, actor, action string, changes map[string]any) error {
	if actor == "" {
		actor = "system"
	}
	encoded, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		"INSERT INTO resource_log (resource_id, actor, action, changes, created_at)"+
			" VALUES ($1, $2, $3, $4, $5)",
		resourceID, actor, action, string(encoded), domain.Now(),
	)
	return err
}

func ResourceValue(col string, data map[string]string) any {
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

func ResourceValues(data map[string]string) []any {
	values := make([]any, 0, len(domain.Columns))
	for _, col := range domain.Columns {
		values = append(values, ResourceValue(col, data))
	}
	return values
}

func InsertResource(tx *sql.Tx, data map[string]string, actor string) (int64, error) {
	cols := append(append([]string{}, domain.Columns...), "created_at", "updated_at")
	timestamp := domain.Now()
	values := ResourceValues(data)
	values = append(values, timestamp, timestamp)
	ph := make([]string, len(cols))
	for i := range cols {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	placeholders := strings.Join(ph, ",")
	var id int64
	err := tx.QueryRow(
		fmt.Sprintf("INSERT INTO resource (%s) VALUES (%s) RETURNING id", strings.Join(cols, ","), placeholders),
		values...,
	).Scan(&id)
	if err != nil {
		return 0, MapResourceWriteError(err, data)
	}
	changes := map[string]any{}
	for _, col := range domain.Columns {
		if data[col] != "" {
			changes[col] = data[col]
		}
	}
	if err := AddLog(tx, id, actor, "create", changes); err != nil {
		return 0, err
	}
	return id, nil
}

func IsResourceIdentityConflict(err error, data map[string]string) bool {
	if err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		return false
	}
	return strings.TrimSpace(data["external_id"]) != ""
}

func MapResourceWriteError(err error, data map[string]string) error {
	if IsResourceIdentityConflict(err, data) {
		return domain.NewValidationError("云资源已存在: " + data["external_id"])
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return domain.NewValidationError("名称已存在: " + data["name"])
	}
	return err
}

func NameWarningsTx(tx *sql.Tx, name string, excludeID int64) ([]string, error) {
	var count int
	err := tx.QueryRow("SELECT COUNT(1) FROM resource WHERE name = $1 AND id <> $2", name, excludeID).Scan(&count)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return []string{"名称与已有资源重复: " + name}, nil
	}
	return nil, nil
}

func CreateResource(data map[string]string, actor string) (int64, []string, error) {
	cleaned := domain.Clean(data)
	if messages := domain.Validate(cleaned); len(messages) > 0 {
		return 0, nil, &domain.ValidationError{Messages: messages}
	}
	db, err := Open()
	if err != nil {
		return 0, nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, nil, err
	}
	warnings, err := NameWarningsTx(tx, cleaned["name"], 0)
	if err != nil {
		tx.Rollback()
		return 0, nil, err
	}
	id, err := InsertResource(tx, cleaned, actor)
	if err != nil {
		tx.Rollback()
		return 0, nil, err
	}
	return id, warnings, tx.Commit()
}

func UpdateResource(resourceID int64, data map[string]string, actor string) (map[string]any, []string, error) {
	cleaned := domain.Clean(data)
	if messages := domain.Validate(cleaned); len(messages) > 0 {
		return nil, nil, &domain.ValidationError{Messages: messages}
	}
	db, err := Open()
	if err != nil {
		return nil, nil, err
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, nil, err
	}
	old, err := ScanResource(tx.QueryRow(ResourceSelect+" WHERE id = $1", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return nil, nil, nil
	}
	if err != nil {
		tx.Rollback()
		return nil, nil, err
	}
	warnings, err := NameWarningsTx(tx, cleaned["name"], resourceID)
	if err != nil {
		tx.Rollback()
		return nil, nil, err
	}
	changes := map[string]any{}
	for _, col := range domain.Columns {
		if oldValue := ResourceColumn(old, col); oldValue != cleaned[col] {
			changes[col] = map[string]any{"from": oldValue, "to": cleaned[col]}
		}
	}
	assignments := make([]string, 0, len(domain.Columns))
	values := make([]any, 0, len(domain.Columns)+2)
	for _, col := range domain.Columns {
		assignments = append(assignments, col+" = ?")
		values = append(values, ResourceValue(col, cleaned))
	}
	values = append(values, domain.Now(), resourceID)
	if _, err := tx.Exec(
		rebind("UPDATE resource SET "+strings.Join(assignments, ", ")+", updated_at = ? WHERE id = ?"),
		values...,
	); err != nil {
		tx.Rollback()
		return nil, nil, MapResourceWriteError(err, cleaned)
	}
	if len(changes) > 0 {
		if err := AddLog(tx, resourceID, actor, "update", changes); err != nil {
			tx.Rollback()
			return nil, nil, err
		}
	}
	return changes, warnings, tx.Commit()
}

func ResourceColumn(r domain.Resource, col string) string {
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

func DeleteResource(resourceID int64, actor string) (bool, error) {
	db, err := Open()
	if err != nil {
		return false, err
	}
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	old, err := ScanResource(tx.QueryRow(ResourceSelect+" WHERE id = $1", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return false, nil
	}
	if err != nil {
		tx.Rollback()
		return false, err
	}
	changes := map[string]any{}
	for _, col := range domain.Columns {
		if v := ResourceColumn(old, col); v != "" {
			changes[col] = v
		}
	}
	var openTicketID int64
	err = tx.QueryRow(
		"SELECT id FROM ticket WHERE resource_id = $1 AND status IN ('待处理','处理中') LIMIT 1",
		resourceID,
	).Scan(&openTicketID)
	if err == nil {
		tx.Rollback()
		return false, domain.NewValidationError("该资源存在未完成工单，请先处理关联工单")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return false, err
	}
	if err := AddLog(tx, resourceID, actor, "delete", changes); err != nil {
		tx.Rollback()
		return false, err
	}
	if _, err := tx.Exec("DELETE FROM resource WHERE id = $1", resourceID); err != nil {
		tx.Rollback()
		return false, err
	}
	return true, tx.Commit()
}

func GetResource(resourceID int64) (*domain.Resource, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	r, err := ScanResource(db.QueryRow(ResourceSelect+" WHERE id = $1", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func FindResourceByProviderExternal(provider, externalID string) (*domain.Resource, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	r, err := ScanResource(db.QueryRow(ResourceSelect+" WHERE provider = $1 AND external_id = $2", provider, externalID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func FindResourceByAccountExternal(accountID int64, externalID string) (*domain.Resource, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	row := db.QueryRow(ResourceSelect+" WHERE IFNULL(cloud_account_id,0)=$1 AND external_id=$2", accountID, externalID)
	r, err := ScanResource(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

var cloudSyncFields = []string{"name", "type", "provider", "external_id", "spec", "ip", "private_ip", "region", "status", "cloud_account_id"}

func ProviderDisplayName(code string) string {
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

func UpsertSyncedResource(data map[string]string, actor string) (string, error) {
	return UpsertSyncedResourceForAccount(0, data, actor)
}

func UpsertSyncedResourceForAccount(cloudAccountID int64, data map[string]string, actor string) (string, error) {
	cleaned := domain.Clean(data)
	if cloudAccountID > 0 {
		cleaned["cloud_account_id"] = fmt.Sprintf("%d", cloudAccountID)
	}
	if strings.TrimSpace(cleaned["provider"]) == "" || strings.TrimSpace(cleaned["external_id"]) == "" {
		return "", domain.NewValidationError("缺少 provider 或 external_id")
	}
	if cleaned["owner"] == "" {
		cleaned["owner"] = "待分配"
	}
	if cleaned["department"] == "" {
		cleaned["department"] = "未分配"
	}
	if messages := domain.Validate(cleaned); len(messages) > 0 {
		return "", &domain.ValidationError{Messages: messages}
	}
	db, err := Open()
	if err != nil {
		return "", err
	}
	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	old, err := ScanResource(tx.QueryRow(ResourceSelect+" WHERE IFNULL(cloud_account_id,0)=$1 AND external_id=$2", cloudAccountID, cleaned["external_id"]))
	if errors.Is(err, sql.ErrNoRows) {
		id, err := InsertResource(tx, cleaned, actor)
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
		if ov := ResourceColumn(old, col); ov != cleaned[col] {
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
	values = append(values, domain.Now(), old.ID)
	if _, err := tx.Exec(rebind("UPDATE resource SET "+strings.Join(assignments, ", ")+", updated_at = ? WHERE id = ?"), values...); err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "UNIQUE") {
			return "", domain.NewValidationError("云资源已存在: " + cleaned["external_id"])
		}
		return "", err
	}
	if err := AddLog(tx, old.ID, actor, "update", changes); err != nil {
		tx.Rollback()
		return "", err
	}
	return "updated", tx.Commit()
}

func ListResources(qs, rtype, status, department, holding, expiring string) ([]domain.Resource, error) {
	sqlText := ResourceSelect + " WHERE 1 = 1"
	var params []any
	if qs != "" {
		like := "%" + qs + "%"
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
		if IsPostgres() {
			sqlText += " AND released_at = '' AND expires_on <> '' AND expires_on >= to_char(CURRENT_DATE, 'YYYY-MM-DD') AND expires_on <= to_char(CURRENT_DATE + interval '30 day', 'YYYY-MM-DD')"
		} else {
			sqlText += " AND released_at = '' AND expires_on <> '' AND expires_on >= date('now') AND expires_on <= date('now', '+30 day')"
		}
	}
	sqlText += " ORDER BY updated_at DESC, id DESC"
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(rebind(sqlText), params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var resources []domain.Resource
	for rows.Next() {
		r, err := ScanResource(rows)
		if err != nil {
			return nil, err
		}
		resources = append(resources, r)
	}
	return resources, rows.Err()
}

func ListDepartments() ([]string, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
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

func ListLogs(resourceID int64) ([]domain.Log, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(
		"SELECT id, actor, action, changes, created_at FROM resource_log"+
			" WHERE resource_id = $1 ORDER BY id DESC", resourceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []domain.Log
	for rows.Next() {
		var l domain.Log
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

func ImportCSV(rows []map[string]string, actor string) (int, []string, error) {
	db, err := Open()
	if err != nil {
		return 0, nil, err
	}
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
	var rowErrors []domain.ImportRowError
	var warnings []string
	for i, raw := range rows {
		data := domain.Clean(raw)
		messages := domain.Validate(data)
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
			rowErrors = append(rowErrors, domain.ImportRowError{Line: i + 2, Name: data["name"], Errors: messages})
		}
		if key != "" {
			seenIDs[key] = true
		}
		prepared = append(prepared, data)
	}
	if len(rowErrors) > 0 {
		return 0, nil, &domain.ImportValidationError{Rows: rowErrors}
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
			if err := tx.QueryRow("SELECT COUNT(1) FROM resource WHERE name = $1", data["name"]).Scan(&count); err != nil {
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
		if _, err := InsertResource(tx, data, actor); err != nil {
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

func ScanTicket(s rowScanner) (domain.Ticket, error) {
	var t domain.Ticket
	err := s.Scan(
		&t.ID, &t.Type, &t.Title, &t.Requester, &t.Department, &t.ResourceType,
		&t.Spec, &t.Quantity, &t.Purpose, &t.DueDate, &t.Status, &t.RejectReason,
		&t.Assignee, &t.ResourceID, &t.CreatedAt, &t.UpdatedAt,
	)
	return t, err
}

func checkTransition(t domain.Ticket, target string) error {
	allowed := transitions[t.Type][t.Status]
	if !domain.Contains(allowed, target) {
		return domain.NewValidationError(fmt.Sprintf(
			"工单当前状态为「%s」，不能变更为「%s」", t.Status, target,
		))
	}
	return nil
}

func AddTicketLog(tx *sql.Tx, ticketID int64, actor, action string, changes map[string]any) error {
	if actor == "" {
		actor = "system"
	}
	encoded, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	_, err = tx.Exec(
		"INSERT INTO ticket_log (ticket_id, actor, action, changes, created_at)"+
			" VALUES ($1, $2, $3, $4, $5)",
		ticketID, actor, action, string(encoded), domain.Now(),
	)
	return err
}

func GetTicket(ticketID int64) (*domain.Ticket, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	t, err := ScanTicket(db.QueryRow(ticketSelect+" WHERE id = $1", ticketID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// listTickets requester 为空表示不限申请人。
func ListTickets(requester, status, ttype string) ([]domain.Ticket, error) {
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
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(rebind(sqlText), params...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tickets []domain.Ticket
	for rows.Next() {
		t, err := ScanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, rows.Err()
}

func ListTicketLogs(ticketID int64) ([]domain.Log, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(
		"SELECT id, actor, action, changes, created_at FROM ticket_log"+
			" WHERE ticket_id = $1 ORDER BY id DESC", ticketID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []domain.Log
	for rows.Next() {
		var l domain.Log
		var changes string
		if err := rows.Scan(&l.ID, &l.Actor, &l.Action, &changes, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.Changes = decodeChanges(changes)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}

func CreateApplication(data map[string]string, requester string) (int64, error) {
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
			return 0, domain.NewValidationError("数量必须是整数")
		}
		quantity = parsed
	}
	if quantity < 1 {
		messages = append(messages, "数量至少为 1")
	}
	if len(messages) > 0 {
		return 0, &domain.ValidationError{Messages: messages}
	}
	spec := strings.TrimSpace(data["spec"])
	title := strings.TrimSpace(fmt.Sprintf("%s %s x%d", resourceType, spec, quantity))
	timestamp := domain.Now()
	db, err := Open()
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	var ticketID int64
	if err := tx.QueryRow(
		`INSERT INTO ticket (type, title, requester, department, resource_type,
		 spec, quantity, purpose, due_date, status, created_at, updated_at)
		 VALUES ('申请', $1, $2, $3, $4, $5, $6, $7, $8, '待审批', $9, $10) RETURNING id`,
		title, requester, strings.TrimSpace(data["department"]), resourceType, spec,
		quantity, purpose, strings.TrimSpace(data["due_date"]), timestamp, timestamp,
	).Scan(&ticketID); err != nil {
		tx.Rollback()
		return 0, err
	}
	if err := AddTicketLog(tx, ticketID, requester, "create", map[string]any{
		"type": "申请", "title": title, "purpose": purpose,
	}); err != nil {
		tx.Rollback()
		return 0, err
	}
	return ticketID, tx.Commit()
}

func CreateRelease(resourceID int64, requester string) (int64, error) {
	db, err := Open()
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	resource, err := ScanResource(tx.QueryRow(ResourceSelect+" WHERE id = $1", resourceID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return 0, domain.NewValidationError("资源不存在")
	}
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	if resource.Status != "在用" {
		tx.Rollback()
		return 0, domain.NewValidationError("只有在用资源可回收")
	}
	var pendingID int64
	err = tx.QueryRow(
		"SELECT id FROM ticket WHERE type = '回收' AND resource_id = $1"+
			" AND status IN ('待处理', '处理中')", resourceID,
	).Scan(&pendingID)
	if err == nil {
		tx.Rollback()
		return 0, domain.NewValidationError("该资源已有未完成的回收工单")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return 0, err
	}
	timestamp := domain.Now()
	title := "回收 " + resource.Name
	var ticketID int64
	if err := tx.QueryRow(
		`INSERT INTO ticket (type, title, requester, department, resource_type,
		 resource_id, status, created_at, updated_at)
		 VALUES ('回收', $1, $2, $3, $4, $5, '待处理', $6, $7) RETURNING id`,
		title, requester, resource.Department, resource.Type, resourceID,
		timestamp, timestamp,
	).Scan(&ticketID); err != nil {
		tx.Rollback()
		if isUniqueConstraintErr(err) {
			return 0, domain.NewValidationError("该资源已有未完成的回收工单")
		}
		return 0, err
	}
	if err := AddTicketLog(tx, ticketID, requester, "create", map[string]any{
		"type": "回收", "resource": resource.Name,
	}); err != nil {
		tx.Rollback()
		return 0, err
	}
	return ticketID, tx.Commit()
}

func ApproveTicket(ticketID int64, actor string) error {
	return mutateTicket(ticketID, actor, "approve", func(tx *sql.Tx, t domain.Ticket) error {
		if err := checkTransition(t, "待处理"); err != nil {
			return err
		}
		res, err := tx.Exec(
			"UPDATE ticket SET status = '待处理', updated_at = $1 WHERE id = $2 AND status = $3",
			domain.Now(), ticketID, t.Status,
		)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.NewValidationError("工单状态已变更，请刷新后重试")
		}
		return AddTicketLog(tx, ticketID, actor, "approve", map[string]any{
			"status": map[string]any{"from": t.Status, "to": "待处理"},
		})
	})
}

func RejectTicket(ticketID int64, actor, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return domain.NewValidationError("请填写驳回原因")
	}
	return mutateTicket(ticketID, actor, "reject", func(tx *sql.Tx, t domain.Ticket) error {
		if err := checkTransition(t, "已驳回"); err != nil {
			return err
		}
		res, err := tx.Exec(
			"UPDATE ticket SET status = '已驳回', reject_reason = $1, updated_at = $2 WHERE id = $3 AND status = $4",
			reason, domain.Now(), ticketID, t.Status,
		)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.NewValidationError("工单状态已变更，请刷新后重试")
		}
		return AddTicketLog(tx, ticketID, actor, "reject", map[string]any{
			"status": map[string]any{"from": t.Status, "to": "已驳回"},
			"reason": reason,
		})
	})
}

func StartTicket(ticketID int64, actor string) error {
	return mutateTicket(ticketID, actor, "start", func(tx *sql.Tx, t domain.Ticket) error {
		if err := checkTransition(t, "处理中"); err != nil {
			return err
		}
		res, err := tx.Exec(
			"UPDATE ticket SET status = '处理中', assignee = $1, updated_at = $2 WHERE id = $3 AND status = $4",
			actor, domain.Now(), ticketID, t.Status,
		)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.NewValidationError("工单状态已变更，请刷新后重试")
		}
		return AddTicketLog(tx, ticketID, actor, "start", map[string]any{
			"status":   map[string]any{"from": t.Status, "to": "处理中"},
			"assignee": actor,
		})
	})
}

func FulfillTicket(ticketID int64, actor string, resourceID *int64) error {
	return mutateTicket(ticketID, actor, "fulfill", func(tx *sql.Tx, t domain.Ticket) error {
		if err := checkTransition(t, "已完成"); err != nil {
			return err
		}
		if t.Type == "申请" {
			if resourceID == nil {
				return domain.NewValidationError("请选择要分配的资源")
			}
			resource, err := ScanResource(tx.QueryRow(ResourceSelect+" WHERE id = $1", *resourceID))
			if errors.Is(err, sql.ErrNoRows) {
				return domain.NewValidationError("资源不存在")
			}
			if err != nil {
				return err
			}
			res, err := tx.Exec(
				"UPDATE resource SET status = '在用', updated_at = $1 WHERE id = $2 AND status = '空闲'",
				domain.Now(), *resourceID,
			)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return domain.NewValidationError("只能分配空闲资源")
			}
			res, err = tx.Exec(
				"UPDATE ticket SET status = '已完成', resource_id = $1, updated_at = $2 WHERE id = $3 AND status = $4",
				*resourceID, domain.Now(), ticketID, t.Status,
			)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return domain.NewValidationError("工单状态已变更，请刷新后重试")
			}
			return AddTicketLog(tx, ticketID, actor, "fulfill", map[string]any{
				"resource":        resource.Name,
				"resource_status": map[string]any{"from": "空闲", "to": "在用"},
			})
		}

		if !t.ResourceID.Valid {
			return domain.NewValidationError("关联资源不存在")
		}
		resource, err := ScanResource(tx.QueryRow(ResourceSelect+" WHERE id = $1", t.ResourceID.Int64))
		if errors.Is(err, sql.ErrNoRows) {
			return domain.NewValidationError("关联资源不存在")
		}
		if err != nil {
			return err
		}
		res, err := tx.Exec(
			"UPDATE resource SET status = '空闲', updated_at = $1 WHERE id = $2 AND status = '在用'",
			domain.Now(), t.ResourceID.Int64,
		)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.NewValidationError("只有在用资源可回收")
		}
		res, err = tx.Exec(
			"UPDATE ticket SET status = '已完成', updated_at = $1 WHERE id = $2 AND status = $3",
			domain.Now(), ticketID, t.Status,
		)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.NewValidationError("工单状态已变更，请刷新后重试")
		}
		return AddTicketLog(tx, ticketID, actor, "fulfill", map[string]any{
			"resource":        resource.Name,
			"resource_status": map[string]any{"from": resource.Status, "to": "空闲"},
		})
	})
}

func CancelTicket(ticketID int64, actor string) error {
	return mutateTicket(ticketID, actor, "cancel", func(tx *sql.Tx, t domain.Ticket) error {
		if err := checkTransition(t, "已取消"); err != nil {
			return err
		}
		res, err := tx.Exec(
			"UPDATE ticket SET status = '已取消', updated_at = $1 WHERE id = $2 AND status = $3",
			domain.Now(), ticketID, t.Status,
		)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return domain.NewValidationError("工单状态已变更，请刷新后重试")
		}
		return AddTicketLog(tx, ticketID, actor, "cancel", map[string]any{
			"status": map[string]any{"from": t.Status, "to": "已取消"},
		})
	})
}

func mutateTicket(ticketID int64, actor, action string, fn func(*sql.Tx, domain.Ticket) error) error {
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	ticket, err := ScanTicket(tx.QueryRow(ticketSelect+" WHERE id = $1", ticketID))
	if errors.Is(err, sql.ErrNoRows) {
		tx.Rollback()
		return domain.NewValidationError("工单不存在")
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

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint") || strings.Contains(msg, "duplicate key")
}

func RandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func AddActionLog(resourceID int64, actor, actionID, actionName, provider, connector, targetURL, status, reason string) error {
	_, _, err := InsertActionLog(resourceID, actor, actionID, actionName, provider, connector, targetURL, status, reason, "")
	return err
}

func InsertActionLog(resourceID int64, actor, actionID, actionName, provider, connector, targetURL, status, reason, callbackToken string) (int64, string, error) {
	db, err := Open()
	if err != nil {
		return 0, "", err
	}
	res, err := db.Exec(
		`INSERT INTO action_log
		(resource_id, actor, action_id, action_name, provider, connector, target_url, status, reason, callback_token, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		resourceID, actor, actionID, actionName, provider, connector, targetURL, status, reason, callbackToken, domain.Now(), "",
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

func UpdateActionLogStatus(id int64, status, reason string) error {
	db, err := Open()
	if err != nil {
		return err
	}
	_, err = db.Exec("UPDATE action_log SET status = $1, reason = $2, updated_at = $3 WHERE id = $4", status, reason, domain.Now(), id)
	return err
}

func GetActionLog(id int64) (*domain.ActionLog, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var l domain.ActionLog
	err = db.QueryRow(
		`SELECT id, resource_id, actor, action_id, action_name, provider, connector, target_url, status, reason, callback_token, created_at, updated_at
		FROM action_log WHERE id = $1`, id,
	).Scan(&l.ID, &l.ResourceID, &l.Actor, &l.ActionID, &l.ActionName, &l.Provider, &l.Connector, &l.TargetURL, &l.Status, &l.Reason, &l.CallbackToken, &l.CreatedAt, &l.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func ListActionLogs(resourceID int64) ([]domain.ActionLog, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(
		`SELECT id, resource_id, actor, action_id, action_name, provider, connector, target_url, status, reason, callback_token, created_at, updated_at
		FROM action_log WHERE resource_id = $1 ORDER BY id DESC`, resourceID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ActionLog
	for rows.Next() {
		var l domain.ActionLog
		if err := rows.Scan(&l.ID, &l.ResourceID, &l.Actor, &l.ActionID, &l.ActionName,
			&l.Provider, &l.Connector, &l.TargetURL, &l.Status, &l.Reason, &l.CallbackToken, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
