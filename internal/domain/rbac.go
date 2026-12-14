package domain

import (
	"database/sql"
	"regexp"
	"strings"
)

var PermissionTypes = []string{"group", "page"}

var permissionCodeRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9._-]*$`)

type Role struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type Permission struct {
	ID        int64         `json:"id"`
	Code      string        `json:"code"`
	Name      string        `json:"name"`
	Type      string        `json:"type"`
	ParentID  sql.NullInt64 `json:"-"`
	Sort      int           `json:"sort"`
	CreatedAt string        `json:"created_at"`
	UpdatedAt string        `json:"updated_at"`
}

func (p Permission) ParentIDValue() any {
	if p.ParentID.Valid {
		return p.ParentID.Int64
	}
	return nil
}

func ValidatePermissionCode(code string) error {
	code = strings.TrimSpace(code)
	if code == "" {
		return NewValidationError("权限 code 不能为空")
	}
	if !permissionCodeRe.MatchString(code) {
		return NewValidationError("权限 code 格式无效")
	}
	return nil
}

func ValidatePermission(code, name, typ string) error {
	var msgs []string
	if strings.TrimSpace(name) == "" {
		msgs = append(msgs, "权限名称不能为空")
	}
	if err := ValidatePermissionCode(code); err != nil {
		msgs = append(msgs, err.(*ValidationError).Messages...)
	}
	typ = strings.TrimSpace(typ)
	if typ == "" {
		msgs = append(msgs, "权限类型不能为空")
	} else if !Contains(PermissionTypes, typ) {
		msgs = append(msgs, "权限类型无效: "+typ)
	}
	if len(msgs) > 0 {
		return NewValidationError(msgs...)
	}
	return nil
}

func ValidateRole(name, code string) error {
	var msgs []string
	if strings.TrimSpace(name) == "" {
		msgs = append(msgs, "角色名称不能为空")
	}
	code = strings.TrimSpace(code)
	if code == "" {
		msgs = append(msgs, "角色 code 不能为空")
	} else if !permissionCodeRe.MatchString(code) {
		msgs = append(msgs, "角色 code 格式无效")
	}
	if len(msgs) > 0 {
		return NewValidationError(msgs...)
	}
	return nil
}
