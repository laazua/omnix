package store

import (
	"database/sql"
	"errors"
	"fmt"
	"omnix/internal/domain"
	"strings"
)

func ListRoles() ([]domain.Role, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id,name,code,description,created_at,updated_at FROM role ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Role
	for rows.Next() {
		var r domain.Role
		if err := rows.Scan(&r.ID, &r.Name, &r.Code, &r.Description, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func GetRole(id int64) (*domain.Role, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var r domain.Role
	err = db.QueryRow(`SELECT id,name,code,description,created_at,updated_at FROM role WHERE id=$1`, id).
		Scan(&r.ID, &r.Name, &r.Code, &r.Description, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func GetRoleByCode(code string) (*domain.Role, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var r domain.Role
	err = db.QueryRow(`SELECT id,name,code,description,created_at,updated_at FROM role WHERE code=$1`, code).
		Scan(&r.ID, &r.Name, &r.Code, &r.Description, &r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func CreateRole(name, code, description string) (int64, error) {
	if err := domain.ValidateRole(name, code); err != nil {
		return 0, err
	}
	db, err := Open()
	if err != nil {
		return 0, err
	}
	var exists int
	switch err := db.QueryRow(`SELECT COUNT(1) FROM role WHERE code=$1`, strings.TrimSpace(code)).Scan(&exists); {
	case err != nil:
		return 0, err
	case exists > 0:
		return 0, fmt.Errorf("角色 code 已存在: %s", code)
	}
	now := domain.Now()
	var idOut int64
	err = db.QueryRow(`INSERT INTO role (name,code,description,created_at,updated_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		strings.TrimSpace(name), strings.TrimSpace(code), description, now, now).Scan(&idOut)
	return idOut, err
}

func UpdateRole(id int64, name, description string) error {
	if strings.TrimSpace(name) == "" {
		return domain.NewValidationError("角色名称不能为空")
	}
	db, err := Open()
	if err != nil {
		return err
	}
	res, err := db.Exec(`UPDATE role SET name=$1, description=$2, updated_at=$3 WHERE id=$4`,
		strings.TrimSpace(name), description, domain.Now(), id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func txCountUsersWithPermissionExceptRole(tx *sql.Tx, code string, roleID int64) (int, error) {
	q := `
		SELECT COUNT(DISTINCT ur.user_id)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE p.code = $1 AND ur.role_id != $2`
	if IsPostgres() {
		rows, err := tx.Query(`SELECT id FROM "user" WHERE id IN (
			SELECT DISTINCT ur.user_id FROM user_role ur
			JOIN role_permission rp ON rp.role_id = ur.role_id
			JOIN permission p ON p.id = rp.permission_id
			WHERE p.code=$1
		) FOR UPDATE`, code)
		if err != nil {
			return 0, err
		}
		rows.Close()
	}
	var n int
	err := tx.QueryRow(q, code, roleID).Scan(&n)
	return n, err
}

func guardLastAdminForRoleChange(tx *sql.Tx, roleID int64, newPermissionIDs []int64, deleting bool) error {
	grantsNow, err := txRoleGrantsPermission(tx, roleID, "system.permissions")
	if err != nil {
		return err
	}
	if !grantsNow {
		return nil
	}
	willGrant := false
	if !deleting {
		for _, pid := range newPermissionIDs {
			var code string
			err := tx.QueryRow(`SELECT code FROM permission WHERE id=$1`, pid).Scan(&code)
			if err == sql.ErrNoRows {
				continue
			}
			if err != nil {
				return err
			}
			if code == "system.permissions" {
				willGrant = true
				break
			}
		}
	}
	if willGrant {
		return nil
	}
	n, err := txCountUsersWithPermissionExceptRole(tx, "system.permissions", roleID)
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.NewValidationError("必须保留至少一个可管理权限的用户")
	}
	return nil
}

func DeleteRole(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	hadAdmin, err := txRoleGrantsPermission(tx, id, "system.permissions")
	if err != nil {
		tx.Rollback()
		return err
	}
	if err := guardLastAdminForRoleChange(tx, id, nil, true); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`UPDATE "user" SET session_version = session_version + 1 WHERE id IN (SELECT user_id FROM user_role WHERE role_id=$1)`, id); err != nil {
		tx.Rollback()
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM user_role WHERE role_id=$1`,
		`DELETE FROM role_permission WHERE role_id=$1`,
		`DELETE FROM role WHERE id=$1`,
	} {
		if _, err := tx.Exec(stmt, id); err != nil {
			tx.Rollback()
			return err
		}
	}
	if hadAdmin {
		if err := ensureLastAdminRemains(tx); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func SetRolePermissions(roleID int64, permissionIDs []int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	hadAdmin, err := txRoleGrantsPermission(tx, roleID, "system.permissions")
	if err != nil {
		tx.Rollback()
		return err
	}
	if err := guardLastAdminForRoleChange(tx, roleID, permissionIDs, false); err != nil {
		tx.Rollback()
		return err
	}
	if _, err := tx.Exec(`DELETE FROM role_permission WHERE role_id=$1`, roleID); err != nil {
		tx.Rollback()
		return err
	}
	seen := map[int64]bool{}
	for _, pid := range permissionIDs {
		if seen[pid] {
			continue
		}
		seen[pid] = true
		if _, err := tx.Exec(`INSERT INTO role_permission (role_id,permission_id) VALUES ($1,$2)`, roleID, pid); err != nil {
			tx.Rollback()
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE "user" SET session_version = session_version + 1 WHERE id IN (SELECT user_id FROM user_role WHERE role_id=$1)`, roleID); err != nil {
		tx.Rollback()
		return err
	}
	if hadAdmin {
		if err := ensureLastAdminRemains(tx); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func GetRolePermissionIDs(roleID int64) ([]int64, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT permission_id FROM role_permission WHERE role_id=$1 ORDER BY permission_id`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func ListPermissions() ([]domain.Permission, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`SELECT id,code,name,type,parent_id,sort,created_at,updated_at FROM permission ORDER BY sort,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Permission
	for rows.Next() {
		var p domain.Permission
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Type, &p.ParentID, &p.Sort, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func GetPermission(id int64) (*domain.Permission, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var p domain.Permission
	err = db.QueryRow(`SELECT id,code,name,type,parent_id,sort,created_at,updated_at FROM permission WHERE id=$1`, id).
		Scan(&p.ID, &p.Code, &p.Name, &p.Type, &p.ParentID, &p.Sort, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func GetPermissionByCode(code string) (*domain.Permission, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var p domain.Permission
	err = db.QueryRow(`SELECT id,code,name,type,parent_id,sort,created_at,updated_at FROM permission WHERE code=$1`, code).
		Scan(&p.ID, &p.Code, &p.Name, &p.Type, &p.ParentID, &p.Sort, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func CreatePermission(code, name, typ string, parentID sql.NullInt64, sort int) (int64, error) {
	if err := domain.ValidatePermission(code, name, typ); err != nil {
		return 0, err
	}
	db, err := Open()
	if err != nil {
		return 0, err
	}
	var exists int
	switch err := db.QueryRow(`SELECT COUNT(1) FROM permission WHERE code=$1`, strings.TrimSpace(code)).Scan(&exists); {
	case err != nil:
		return 0, err
	case exists > 0:
		return 0, domain.NewValidationError("权限 code 已存在: " + code)
	}
	now := domain.Now()
	var idOut int64
	err = db.QueryRow(`INSERT INTO permission (code,name,type,parent_id,sort,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`,
		strings.TrimSpace(code), strings.TrimSpace(name), typ, parentID, sort, now, now).Scan(&idOut)
	return idOut, err
}

func UpdatePermission(id int64, code, name, typ string, parentID sql.NullInt64, sort int) error {
	if err := domain.ValidatePermission(code, name, typ); err != nil {
		return err
	}
	db, err := Open()
	if err != nil {
		return err
	}
	code = strings.TrimSpace(code)
	var exists int
	if err := db.QueryRow(`SELECT COUNT(1) FROM permission WHERE code=$1 AND id<>$2`, code, id).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return domain.NewValidationError("权限 code 已存在: " + code)
	}
	res, err := db.Exec(`UPDATE permission SET code=$1, name=$2, type=$3, parent_id=$4, sort=$5, updated_at=$6 WHERE id=$7`,
		code, strings.TrimSpace(name), typ, parentID, sort, domain.Now(), id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func DeletePermission(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM role_permission WHERE permission_id=$1`,
		`DELETE FROM permission WHERE id=$1`,
	} {
		if _, err := tx.Exec(stmt, id); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func SetUserRoles(userID int64, roleIDs []int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM user_role WHERE user_id=$1`, userID); err != nil {
		tx.Rollback()
		return err
	}
	seen := map[int64]bool{}
	for _, rid := range roleIDs {
		if seen[rid] {
			continue
		}
		seen[rid] = true
		if _, err := tx.Exec(`INSERT INTO user_role (user_id,role_id) VALUES ($1,$2)`, userID, rid); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func GetUserRoleIDs(userID int64) ([]int64, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	return userRoleIDs(db, userID)
}

func userRoleIDs(db *sql.DB, userID int64) ([]int64, error) {
	rows, err := db.Query(`SELECT role_id FROM user_role WHERE user_id=$1 ORDER BY role_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func ListUserPermissionCodes(userID int64) ([]string, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	return userPermissionCodes(db, userID)
}

func userPermissionCodes(db *sql.DB, userID int64) ([]string, error) {
	rows, err := db.Query(`
		SELECT DISTINCT p.code
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE ur.user_id = $1
		ORDER BY p.code`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	codes := []string{}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		codes = append(codes, c)
	}
	return codes, rows.Err()
}

func UserHasPermission(userID int64, code string) (bool, error) {
	db, err := Open()
	if err != nil {
		return false, err
	}
	var n int
	err = db.QueryRow(`
		SELECT COUNT(1)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE ur.user_id = $1 AND p.code = $2`, userID, code).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// CountUsersWithPermission 返回拥有指定权限码的用户数，用于防锁死校验。
func CountUsersWithPermission(code string) (int, error) {
	db, err := Open()
	if err != nil {
		return 0, err
	}
	var n int
	err = db.QueryRow(`
		SELECT COUNT(DISTINCT ur.user_id)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE p.code = $1`, code).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func GetUserByID(id int64) (*domain.User, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	var u domain.User
	err = db.QueryRow(`SELECT id,username,password_hash,role,session_version FROM "user" WHERE id=$1`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.SessionVersion)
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

func CreateUserWithRoles(username, password string, roleIDs []int64) error {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return domain.NewValidationError("用户名和密码不能为空")
	}
	if err := validatePasswordStrength(username, password); err != nil {
		return err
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
	if err := tx.QueryRow(`INSERT INTO "user" (username,password_hash,role) VALUES ($1,$2,$3) RETURNING id`, username, hash, "requester").Scan(&uid); err != nil {
		tx.Rollback()
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return domain.NewValidationError("用户名已存在")
		}
		return err
	}
	seen := map[int64]bool{}
	for _, rid := range roleIDs {
		if seen[rid] {
			continue
		}
		seen[rid] = true
		if _, err := tx.Exec(`INSERT INTO user_role (user_id,role_id) VALUES ($1,$2)`, uid, rid); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func txHasPermissionUser(tx *sql.Tx, userID int64, code string) (bool, error) {
	var n int
	err := tx.QueryRow(`
		SELECT COUNT(1)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE ur.user_id = $1 AND p.code = $2`, userID, code).Scan(&n)
	return n > 0, err
}

func txRoleGrantsPermission(tx *sql.Tx, roleID int64, code string) (bool, error) {
	var n int
	err := tx.QueryRow(`
		SELECT COUNT(1) FROM role_permission rp
		JOIN permission p ON p.id = rp.permission_id
		WHERE rp.role_id = $1 AND p.code = $2`, roleID, code).Scan(&n)
	return n > 0, err
}

func txCountUsersWithPermission(tx *sql.Tx, code string) (int, error) {
	q := `
		SELECT COUNT(DISTINCT ur.user_id)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE p.code = $1`
	if IsPostgres() {
		// 锁定相关用户行，避免并发守卫竞态。
		rows, err := tx.Query(`SELECT id FROM "user" WHERE id IN (
			SELECT DISTINCT ur.user_id FROM user_role ur
			JOIN role_permission rp ON rp.role_id = ur.role_id
			JOIN permission p ON p.id = rp.permission_id
			WHERE p.code=$1
		) FOR UPDATE`, code)
		if err != nil {
			return 0, err
		}
		rows.Close()
	}
	var n int
	err := tx.QueryRow(q, code).Scan(&n)
	return n, err
}

func guardLastAdminForUserUpdate(tx *sql.Tx, userID int64, roleIDs []int64) error {
	hasNow, err := txHasPermissionUser(tx, userID, "system.permissions")
	if err != nil {
		return err
	}
	if !hasNow {
		return nil
	}
	willHave := false
	for _, rid := range roleIDs {
		ok, err := txRoleGrantsPermission(tx, rid, "system.permissions")
		if err != nil {
			return err
		}
		if ok {
			willHave = true
			break
		}
	}
	if willHave {
		return nil
	}
	n, err := txCountUsersWithPermission(tx, "system.permissions")
	if err != nil {
		return err
	}
	if n <= 1 {
		return domain.NewValidationError("必须保留至少一个可管理权限的用户")
	}
	return nil
}

func guardLastAdminForUserDelete(tx *sql.Tx, userID int64) error {
	hasNow, err := txHasPermissionUser(tx, userID, "system.permissions")
	if err != nil {
		return err
	}
	if !hasNow {
		return nil
	}
	n, err := txCountUsersWithPermission(tx, "system.permissions")
	if err != nil {
		return err
	}
	if n <= 1 {
		return domain.NewValidationError("必须保留至少一个可管理权限的用户")
	}
	return nil
}

func ensureLastAdminRemains(tx *sql.Tx) error {
	n, err := txCountUsersWithPermission(tx, "system.permissions")
	if err != nil {
		return err
	}
	if n <= 0 {
		return domain.NewValidationError("必须保留至少一个可管理权限的用户")
	}
	return nil
}

func UpdateUser(id int64, password string, roleIDs []int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	var username string
	if err := tx.QueryRow(`SELECT username FROM "user" WHERE id=$1`, id).Scan(&username); err != nil {
		tx.Rollback()
		return err
	}
	if password != "" {
		if err := validatePasswordStrength(username, password); err != nil {
			tx.Rollback()
			return err
		}
	}
	hadAdmin, err := txHasPermissionUser(tx, id, "system.permissions")
	if err != nil {
		tx.Rollback()
		return err
	}
	if err := guardLastAdminForUserUpdate(tx, id, roleIDs); err != nil {
		tx.Rollback()
		return err
	}
	if password != "" {
		hash, err := HashPassword(password)
		if err != nil {
			tx.Rollback()
			return err
		}
		if _, err := tx.Exec(`UPDATE "user" SET password_hash=$1 WHERE id=$2`, hash, id); err != nil {
			tx.Rollback()
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM user_role WHERE user_id=$1`, id); err != nil {
		tx.Rollback()
		return err
	}
	seen := map[int64]bool{}
	for _, rid := range roleIDs {
		if seen[rid] {
			continue
		}
		seen[rid] = true
		if _, err := tx.Exec(`INSERT INTO user_role (user_id,role_id) VALUES ($1,$2)`, id, rid); err != nil {
			tx.Rollback()
			return err
		}
	}
	if _, err := tx.Exec(`UPDATE "user" SET session_version = session_version + 1 WHERE id=$1`, id); err != nil {
		tx.Rollback()
		return err
	}
	if hadAdmin {
		if err := ensureLastAdminRemains(tx); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func DeleteUser(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	hadAdmin, err := txHasPermissionUser(tx, id, "system.permissions")
	if err != nil {
		tx.Rollback()
		return err
	}
	if err := guardLastAdminForUserDelete(tx, id); err != nil {
		tx.Rollback()
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM user_role WHERE user_id=$1`,
		`DELETE FROM "user" WHERE id=$1`,
	} {
		if _, err := tx.Exec(stmt, id); err != nil {
			tx.Rollback()
			return err
		}
	}
	if hadAdmin {
		if err := ensureLastAdminRemains(tx); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func RoleGrantsPermission(roleID int64, code string) (bool, error) {
	db, err := Open()
	if err != nil {
		return false, err
	}
	var n int
	err = db.QueryRow(`
		SELECT COUNT(1) FROM role_permission rp
		JOIN permission p ON p.id = rp.permission_id
		WHERE rp.role_id = $1 AND p.code = $2`, roleID, code).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// CountUsersWithPermissionExceptRole 返回除指定角色外仍拥有该权限的用户数。
func CountUsersWithPermissionExceptRole(code string, roleID int64) (int, error) {
	db, err := Open()
	if err != nil {
		return 0, err
	}
	var n int
	err = db.QueryRow(`
		SELECT COUNT(DISTINCT ur.user_id)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE p.code = $1 AND ur.role_id != $2`, code, roleID).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}

// PermissionCodesByRoleIDs returns distinct permission codes granted by the given roles.
func PermissionCodesByRoleIDs(roleIDs []int64) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, id := range roleIDs {
		rows, err := db.Query(`
			SELECT p.code FROM role_permission rp
			JOIN permission p ON p.id = rp.permission_id
			WHERE rp.role_id = $1`, id)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var code string
			if err := rows.Scan(&code); err != nil {
				rows.Close()
				return nil, err
			}
			if !seen[code] {
				seen[code] = true
				out = append(out, code)
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return out, nil
}

// PermissionCodesByIDs returns permission codes for the given permission IDs.
func PermissionCodesByIDs(ids []int64) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}
	db, err := Open()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		var code string
		err := db.QueryRow(`SELECT code FROM permission WHERE id=$1`, id).Scan(&code)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, code)
	}
	return out, nil
}
