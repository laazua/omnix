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
	defer db.Close()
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
	defer db.Close()
	var r domain.Role
	err = db.QueryRow(`SELECT id,name,code,description,created_at,updated_at FROM role WHERE id=?`, id).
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
	defer db.Close()
	var r domain.Role
	err = db.QueryRow(`SELECT id,name,code,description,created_at,updated_at FROM role WHERE code=?`, code).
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
	defer db.Close()
	var exists int
	switch err := db.QueryRow(`SELECT COUNT(1) FROM role WHERE code=?`, strings.TrimSpace(code)).Scan(&exists); {
	case err != nil:
		return 0, err
	case exists > 0:
		return 0, fmt.Errorf("角色 code 已存在: %s", code)
	}
	now := domain.Now()
	res, err := db.Exec(`INSERT INTO role (name,code,description,created_at,updated_at) VALUES (?,?,?,?,?)`,
		strings.TrimSpace(name), strings.TrimSpace(code), description, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func UpdateRole(id int64, name, description string) error {
	if strings.TrimSpace(name) == "" {
		return domain.NewValidationError("角色名称不能为空")
	}
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := db.Exec(`UPDATE role SET name=?, description=?, updated_at=? WHERE id=?`,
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

func DeleteRole(id int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM user_role WHERE role_id=?`,
		`DELETE FROM role_permission WHERE role_id=?`,
		`DELETE FROM role WHERE id=?`,
	} {
		if _, err := tx.Exec(stmt, id); err != nil {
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
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM role_permission WHERE role_id=?`, roleID); err != nil {
		tx.Rollback()
		return err
	}
	seen := map[int64]bool{}
	for _, pid := range permissionIDs {
		if seen[pid] {
			continue
		}
		seen[pid] = true
		if _, err := tx.Exec(`INSERT INTO role_permission (role_id,permission_id) VALUES (?,?)`, roleID, pid); err != nil {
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
	defer db.Close()
	rows, err := db.Query(`SELECT permission_id FROM role_permission WHERE role_id=? ORDER BY permission_id`, roleID)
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
	defer db.Close()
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
	defer db.Close()
	var p domain.Permission
	err = db.QueryRow(`SELECT id,code,name,type,parent_id,sort,created_at,updated_at FROM permission WHERE id=?`, id).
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
	defer db.Close()
	var p domain.Permission
	err = db.QueryRow(`SELECT id,code,name,type,parent_id,sort,created_at,updated_at FROM permission WHERE code=?`, code).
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
	defer db.Close()
	var exists int
	switch err := db.QueryRow(`SELECT COUNT(1) FROM permission WHERE code=?`, strings.TrimSpace(code)).Scan(&exists); {
	case err != nil:
		return 0, err
	case exists > 0:
		return 0, fmt.Errorf("权限 code 已存在: %s", code)
	}
	now := domain.Now()
	res, err := db.Exec(`INSERT INTO permission (code,name,type,parent_id,sort,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`,
		strings.TrimSpace(code), strings.TrimSpace(name), typ, parentID, sort, now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func UpdatePermission(id int64, name, typ string, parentID sql.NullInt64, sort int) error {
	if err := domain.ValidatePermission("code", name, typ); err != nil {
		return err
	}
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	res, err := db.Exec(`UPDATE permission SET name=?, type=?, parent_id=?, sort=?, updated_at=? WHERE id=?`,
		strings.TrimSpace(name), typ, parentID, sort, domain.Now(), id)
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
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM role_permission WHERE permission_id=?`,
		`DELETE FROM permission WHERE id=?`,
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
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM user_role WHERE user_id=?`, userID); err != nil {
		tx.Rollback()
		return err
	}
	seen := map[int64]bool{}
	for _, rid := range roleIDs {
		if seen[rid] {
			continue
		}
		seen[rid] = true
		if _, err := tx.Exec(`INSERT INTO user_role (user_id,role_id) VALUES (?,?)`, userID, rid); err != nil {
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
	defer db.Close()
	return userRoleIDs(db, userID)
}

func userRoleIDs(db *sql.DB, userID int64) ([]int64, error) {
	rows, err := db.Query(`SELECT role_id FROM user_role WHERE user_id=? ORDER BY role_id`, userID)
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
	defer db.Close()
	return userPermissionCodes(db, userID)
}

func userPermissionCodes(db *sql.DB, userID int64) ([]string, error) {
	rows, err := db.Query(`
		SELECT DISTINCT p.code
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE ur.user_id = ?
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
	defer db.Close()
	var n int
	err = db.QueryRow(`
		SELECT COUNT(1)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE ur.user_id = ? AND p.code = ?`, userID, code).Scan(&n)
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
	defer db.Close()
	var n int
	err = db.QueryRow(`
		SELECT COUNT(DISTINCT ur.user_id)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE p.code = ?`, code).Scan(&n)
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
	defer db.Close()
	var u domain.User
	err = db.QueryRow(`SELECT id,username,password_hash,role FROM user WHERE id=?`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role)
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
		return fmt.Errorf("用户名和密码不能为空")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	res, err := tx.Exec(`INSERT INTO user (username,password_hash,role) VALUES (?,?,?)`, username, hash, "requester")
	if err != nil {
		tx.Rollback()
		return err
	}
	uid, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return err
	}
	seen := map[int64]bool{}
	for _, rid := range roleIDs {
		if seen[rid] {
			continue
		}
		seen[rid] = true
		if _, err := tx.Exec(`INSERT INTO user_role (user_id,role_id) VALUES (?,?)`, uid, rid); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func UpdateUser(id int64, password string, roleIDs []int64) error {
	db, err := Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if password != "" {
		hash, err := HashPassword(password)
		if err != nil {
			tx.Rollback()
			return err
		}
		if _, err := tx.Exec(`UPDATE user SET password_hash=? WHERE id=?`, hash, id); err != nil {
			tx.Rollback()
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM user_role WHERE user_id=?`, id); err != nil {
		tx.Rollback()
		return err
	}
	seen := map[int64]bool{}
	for _, rid := range roleIDs {
		if seen[rid] {
			continue
		}
		seen[rid] = true
		if _, err := tx.Exec(`INSERT INTO user_role (user_id,role_id) VALUES (?,?)`, id, rid); err != nil {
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
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM user_role WHERE user_id=?`,
		`DELETE FROM user WHERE id=?`,
	} {
		if _, err := tx.Exec(stmt, id); err != nil {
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
	defer db.Close()
	var n int
	err = db.QueryRow(`
		SELECT COUNT(1) FROM role_permission rp
		JOIN permission p ON p.id = rp.permission_id
		WHERE rp.role_id = ? AND p.code = ?`, roleID, code).Scan(&n)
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
	defer db.Close()
	var n int
	err = db.QueryRow(`
		SELECT COUNT(DISTINCT ur.user_id)
		FROM user_role ur
		JOIN role_permission rp ON rp.role_id = ur.role_id
		JOIN permission p ON p.id = rp.permission_id
		WHERE p.code = ? AND ur.role_id != ?`, code, roleID).Scan(&n)
	if err != nil {
		return 0, err
	}
	return n, nil
}
