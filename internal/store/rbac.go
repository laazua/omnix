package store

import (
	"database/sql"
	"errors"
	"omnix/internal/domain"
	"strings"
)

var rbacSchemaSQLite = []string{
	`CREATE TABLE IF NOT EXISTS role (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		code TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS permission (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL UNIQUE,
		name TEXT NOT NULL,
		type TEXT NOT NULL CHECK (type IN ('group','page')),
		parent_id BIGINT,
		sort INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS user_role (
		user_id BIGINT NOT NULL,
		role_id BIGINT NOT NULL,
		PRIMARY KEY (user_id, role_id)
	)`,
	`CREATE TABLE IF NOT EXISTS role_permission (
		role_id BIGINT NOT NULL,
		permission_id BIGINT NOT NULL,
		PRIMARY KEY (role_id, permission_id)
	)`,
}

var rbacSchemaPostgres = []string{
	`CREATE TABLE IF NOT EXISTS role (
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		name TEXT NOT NULL,
		code TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS permission (
		id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
		code TEXT NOT NULL UNIQUE,
		name TEXT NOT NULL,
		type TEXT NOT NULL CHECK (type IN ('group','page')),
		parent_id BIGINT,
		sort INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS user_role (
		user_id BIGINT NOT NULL,
		role_id BIGINT NOT NULL,
		PRIMARY KEY (user_id, role_id)
	)`,
	`CREATE TABLE IF NOT EXISTS role_permission (
		role_id BIGINT NOT NULL,
		permission_id BIGINT NOT NULL,
		PRIMARY KEY (role_id, permission_id)
	)`,
}

type permSeed struct {
	Code   string
	Name   string
	Type   string
	Parent string
	Sort   int
}

func defaultPermissions() []permSeed {
	return []permSeed{
		{Code: "home", Name: "首页", Type: "page", Sort: 10},
		{Code: "system", Name: "系统管理", Type: "group", Sort: 20},
		{Code: "system.users", Name: "用户管理", Type: "page", Parent: "system", Sort: 21},
		{Code: "system.roles", Name: "角色管理", Type: "page", Parent: "system", Sort: 22},
		{Code: "system.permissions", Name: "权限管理", Type: "page", Parent: "system", Sort: 23},
		{Code: "resource", Name: "资源管理", Type: "group", Sort: 30},
		{Code: "resource.list", Name: "资源列表", Type: "page", Parent: "resource", Sort: 31},
		{Code: "resource.tickets", Name: "工单", Type: "page", Parent: "resource", Sort: 32},
		{Code: "resource.cloud_accounts", Name: "云账号", Type: "page", Parent: "resource", Sort: 33},
		{Code: "resource.manage", Name: "资源维护", Type: "page", Parent: "resource", Sort: 34},
		{Code: "resource.tickets.approve", Name: "工单审批", Type: "page", Parent: "resource", Sort: 35},
		{Code: "resource.tickets.manage", Name: "工单处理", Type: "page", Parent: "resource", Sort: 36},
		{Code: "release", Name: "发版管理", Type: "group", Sort: 40},
		{Code: "release.tasks", Name: "发布任务", Type: "page", Parent: "release", Sort: 41},
		{Code: "release.logs", Name: "日志管理", Type: "page", Parent: "release", Sort: 42},
		{Code: "system.credentials", Name: "认证管理", Type: "page", Parent: "system", Sort: 24},
		{Code: "assistant", Name: "AI助手", Type: "group", Sort: 50},
		{Code: "assistant.connection", Name: "诊断连接", Type: "page", Parent: "assistant", Sort: 51},
		{Code: "assistant.model", Name: "模型配置", Type: "page", Parent: "assistant", Sort: 52},
		{Code: "assistant.run", Name: "AI诊断", Type: "page", Parent: "assistant", Sort: 53},
	}
}

func defaultRolePerms() map[string][]string {
	all := []string{"home", "system", "system.users", "system.roles", "system.permissions", "system.credentials", "resource", "resource.list", "resource.tickets", "resource.cloud_accounts", "resource.manage", "resource.tickets.approve", "resource.tickets.manage", "release", "release.tasks", "release.logs", "assistant", "assistant.connection", "assistant.model", "assistant.run"}
	ops := []string{"home", "resource", "resource.list", "resource.tickets", "resource.manage", "resource.tickets.manage", "release", "release.tasks", "release.logs", "system.credentials", "assistant", "assistant.run"}
	req := []string{"home", "resource", "resource.list", "resource.tickets"}
	return map[string][]string{"admin": all, "ops": ops, "requester": req}
}

func MigrateRBAC(db *sql.DB) error {
	stmts := rbacSchemaSQLite
	if IsPostgres() {
		stmts = rbacSchemaPostgres
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	if err := seedRBAC(db); err != nil {
		return err
	}
	return backfillUserRoles(db)
}

func migratePermissionCodes(db *sql.DB) error {
	var oldID, newID int64
	errOld := db.QueryRow("SELECT id FROM permission WHERE code = $1", "release.auth").Scan(&oldID)
	if errors.Is(errOld, sql.ErrNoRows) {
		return nil
	}
	if errOld != nil {
		return errOld
	}
	errNew := db.QueryRow("SELECT id FROM permission WHERE code = $1", "system.credentials").Scan(&newID)
	if errors.Is(errNew, sql.ErrNoRows) {
		_, err := db.Exec(`UPDATE permission SET code=$1, name=$2, sort=$3, updated_at=$4 WHERE id=$5`, "system.credentials", "认证管理", 24, domain.Now(), oldID)
		return err
	}
	if errNew != nil {
		return errNew
	}
	if _, err := db.Exec(`INSERT INTO role_permission (role_id, permission_id)
		SELECT role_id, $1 FROM role_permission WHERE permission_id=$2
		ON CONFLICT DO NOTHING`, newID, oldID); err != nil {
		return err
	}
	if _, err := db.Exec(`DELETE FROM role_permission WHERE permission_id=$1`, oldID); err != nil {
		return err
	}
	_, err := db.Exec(`DELETE FROM permission WHERE id=$1`, oldID)
	return err
}

func seedRBAC(db *sql.DB) error {
	if err := migratePermissionCodes(db); err != nil {
		return err
	}
	now := domain.Now()
	// permissions
	idByCode := map[string]int64{}
	for _, p := range defaultPermissions() {
		var id int64
		err := db.QueryRow("SELECT id FROM permission WHERE code = $1", p.Code).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			err = db.QueryRow(`INSERT INTO permission (code,name,type,parent_id,sort,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
				p.Code, p.Name, p.Type, nil, p.Sort, now, now).Scan(&id)
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		idByCode[p.Code] = id
	}
	// set parent_id
	for _, p := range defaultPermissions() {
		if p.Parent == "" {
			continue
		}
		pid, ok := idByCode[p.Parent]
		if !ok {
			continue
		}
		if _, err := db.Exec("UPDATE permission SET parent_id = $1 WHERE code = $2 AND (parent_id IS NULL OR parent_id != $3)", pid, p.Code, pid); err != nil {
			return err
		}
	}

	// roles
	roleIDs := map[string]int64{}
	defaultRoles := []struct{ name, code, desc string }{
		{"管理员", "admin", "系统管理员"},
		{"运维", "ops", "运维人员"},
		{"申请人", "requester", "资源申请人"},
	}
	for _, r := range defaultRoles {
		var id int64
		err := db.QueryRow("SELECT id FROM role WHERE code = $1", r.code).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			res, err := db.Exec(`INSERT INTO role (name,code,description,created_at,updated_at) VALUES ($1,$2,$3,$4,$5)`,
				r.name, r.code, r.desc, now, now)
			if err != nil {
				return err
			}
			id, err = res.LastInsertId()
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		roleIDs[r.code] = id
	}

	// role_permission defaults (idempotent)
	for roleCode, perms := range defaultRolePerms() {
		rid := roleIDs[roleCode]
		for _, code := range perms {
			pid, ok := idByCode[code]
			if !ok {
				continue
			}
			if _, err := db.Exec(`INSERT INTO role_permission (role_id, permission_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, rid, pid); err != nil {
				return err
			}
		}
	}
	return nil
}

func backfillUserRoles(db *sql.DB) error {
	rows, err := db.Query(`SELECT id, role FROM user`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type ur struct {
		id   int64
		role string
	}
	var users []ur
	for rows.Next() {
		var u ur
		if err := rows.Scan(&u.id, &u.role); err != nil {
			return err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, u := range users {
		var n int
		if err := db.QueryRow(`SELECT COUNT(1) FROM user_role WHERE user_id = $1`, u.id).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		roleCode := strings.TrimSpace(u.role)
		if roleCode == "" {
			roleCode = "requester"
		}
		var rid int64
		err := db.QueryRow(`SELECT id FROM role WHERE code = $1`, roleCode).Scan(&rid)
		if errors.Is(err, sql.ErrNoRows) {
			// unknown legacy role: skip binding (will have no perms)
			continue
		}
		if err != nil {
			return err
		}
		if _, err := db.Exec(`INSERT INTO user_role (user_id, role_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, u.id, rid); err != nil {
			return err
		}
	}
	return nil
}
