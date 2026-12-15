package httpapi

import (
	"database/sql"
	"errors"
	"net/http"
	"omnix/internal/domain"
	"omnix/internal/store"
)

func userHas(u *domain.User, code string) bool {
	if u == nil {
		return false
	}
	return domain.Contains(u.Permissions, code)
}

func userHasAny(u *domain.User, codes ...string) bool {
	for _, c := range codes {
		if userHas(u, c) {
			return true
		}
	}
	return false
}

// apiRequirePermission 要求用户至少具备给定权限码之一。
func apiRequirePermission(w http.ResponseWriter, r *http.Request, codes ...string) *domain.User {
	u := apiRequireLogin(w, r)
	if u == nil {
		return nil
	}
	if len(codes) > 0 && !userHasAny(u, codes...) {
		writeAPIError(w, http.StatusForbidden, "无权限")
		return nil
	}
	return u
}

func permissionToMap(p domain.Permission) map[string]any {
	return map[string]any{
		"id": p.ID, "code": p.Code, "name": p.Name, "type": p.Type,
		"parent_id": p.ParentIDValue(), "sort": p.Sort,
	}
}

func (a *App) apiPermissions(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.permissions") == nil {
		return
	}
	list, err := store.ListPermissions()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(list))
	for _, p := range list {
		items = append(items, permissionToMap(p))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiPermissionCreate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.permissions") == nil {
		return
	}
	var in struct {
		Code     string `json:"code"`
		Name     string `json:"name"`
		Type     string `json:"type"`
		ParentID *int64 `json:"parent_id"`
		Sort     int    `json:"sort"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	var parent sql.NullInt64
	if in.ParentID != nil {
		parent = sql.NullInt64{Int64: *in.ParentID, Valid: true}
	}
	id, err := store.CreatePermission(in.Code, in.Name, in.Type, parent, in.Sort)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *App) apiPermissionDetail(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.permissions") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	p, err := store.GetPermission(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if p == nil {
		writeAPIError(w, http.StatusNotFound, "权限不存在")
		return
	}
	writeJSON(w, http.StatusOK, permissionToMap(*p))
}

func (a *App) apiPermissionUpdate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.permissions") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	existing, err := store.GetPermission(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if existing == nil {
		writeAPIError(w, http.StatusNotFound, "权限不存在")
		return
	}
	var in struct {
		Code     string `json:"code"`
		Name     string `json:"name"`
		Type     string `json:"type"`
		ParentID *int64 `json:"parent_id"`
		Sort     int    `json:"sort"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if in.Code != "" && in.Code != existing.Code {
		writeAPIError(w, http.StatusBadRequest, "权限 code 创建后不可修改")
		return
	}
	var parent sql.NullInt64
	if in.ParentID != nil {
		parent = sql.NullInt64{Int64: *in.ParentID, Valid: true}
	}
	if err := store.UpdatePermission(id, in.Name, in.Type, parent, in.Sort); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiPermissionDelete(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.permissions") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	p, err := store.GetPermission(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if p == nil {
		writeAPIError(w, http.StatusNotFound, "权限不存在")
		return
	}
	if p.Code == "system.permissions" {
		writeAPIError(w, http.StatusBadRequest, "系统管理权限不可删除")
		return
	}
	if err := store.DeletePermission(id); err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiRoles(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.roles") == nil {
		return
	}
	roles, err := store.ListRoles()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(roles))
	for _, role := range roles {
		ids, err := store.GetRolePermissionIDs(role.ID)
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		items = append(items, map[string]any{
			"id": role.ID, "name": role.Name, "code": role.Code,
			"description": role.Description, "permission_ids": ids,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiRoleCreate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "system.roles")
	if u == nil {
		return
	}
	var in struct {
		Name          string  `json:"name"`
		Code          string  `json:"code"`
		Description   string  `json:"description"`
		PermissionIDs []int64 `json:"permission_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	targetPerms, err := store.PermissionCodesByIDs(in.PermissionIDs)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if miss := missingPermissions(targetPerms, u.Permissions); len(miss) > 0 {
		writeAPIError(w, http.StatusForbidden, "不能授予超出自身权限范围的权限")
		return
	}
	id, err := store.CreateRole(in.Name, in.Code, in.Description)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := store.SetRolePermissions(id, in.PermissionIDs); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *App) apiRoleDetail(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.roles") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	role, err := store.GetRole(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if role == nil {
		writeAPIError(w, http.StatusNotFound, "角色不存在")
		return
	}
	ids, err := store.GetRolePermissionIDs(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": role.ID, "name": role.Name, "code": role.Code,
		"description": role.Description, "permission_ids": ids,
	})
}

func (a *App) apiRoleUpdate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "system.roles")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	role, err := store.GetRole(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if role == nil {
		writeAPIError(w, http.StatusNotFound, "角色不存在")
		return
	}
	var in struct {
		Code          string  `json:"code"`
		Name          string  `json:"name"`
		Description   string  `json:"description"`
		PermissionIDs []int64 `json:"permission_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if in.Code != "" && in.Code != role.Code {
		writeAPIError(w, http.StatusBadRequest, "角色 code 创建后不可修改")
		return
	}
	targetPerms, err := store.PermissionCodesByIDs(in.PermissionIDs)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if miss := missingPermissions(targetPerms, u.Permissions); len(miss) > 0 {
		writeAPIError(w, http.StatusForbidden, "不能授予超出自身权限范围的权限")
		return
	}
	grants, err := store.RoleGrantsPermission(id, "system.permissions")
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if grants {
		sysPerm, err := store.GetPermissionByCode("system.permissions")
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if sysPerm != nil && !containsID(in.PermissionIDs, sysPerm.ID) {
			n, err := store.CountUsersWithPermissionExceptRole("system.permissions", id)
			if err != nil {
				a.internalAPIError(w, err)
				return
			}
			if n == 0 {
				writeAPIError(w, http.StatusBadRequest, "必须保留至少一个可管理权限的用户")
				return
			}
		}
	}
	if err := store.UpdateRole(id, in.Name, in.Description); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := store.SetRolePermissions(id, in.PermissionIDs); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiRoleDelete(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.roles") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	role, err := store.GetRole(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if role == nil {
		writeAPIError(w, http.StatusNotFound, "角色不存在")
		return
	}
	grants, err := store.RoleGrantsPermission(id, "system.permissions")
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if grants {
		n, err := store.CountUsersWithPermissionExceptRole("system.permissions", id)
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if n == 0 {
			writeAPIError(w, http.StatusBadRequest, "必须保留至少一个可管理权限的用户")
			return
		}
	}
	if err := store.DeleteRole(id); err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiUserUpdate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "system.users")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	target, err := store.GetUserByID(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if target == nil {
		writeAPIError(w, http.StatusNotFound, "用户不存在")
		return
	}
	var in struct {
		Password string  `json:"password"`
		RoleIDs  []int64 `json:"role_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	targetPerms, err := store.PermissionCodesByRoleIDs(in.RoleIDs)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if miss := missingPermissions(targetPerms, u.Permissions); len(miss) > 0 {
		writeAPIError(w, http.StatusForbidden, "不能分配超出自身权限范围的角色")
		return
	}
	newHas := false
	for _, rid := range in.RoleIDs {
		ok, err := store.RoleGrantsPermission(rid, "system.permissions")
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if ok {
			newHas = true
			break
		}
	}
	if targetHas, err := store.UserHasPermission(id, "system.permissions"); err != nil {
		a.internalAPIError(w, err)
		return
	} else if targetHas && !newHas {
		n, err := store.CountUsersWithPermission("system.permissions")
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if n <= 1 {
			writeAPIError(w, http.StatusBadRequest, "必须保留至少一个可管理权限的用户")
			return
		}
	}
	if err := store.UpdateUser(id, in.Password, in.RoleIDs); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiUserDelete(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "system.users")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	target, err := store.GetUserByID(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if target == nil {
		writeAPIError(w, http.StatusNotFound, "用户不存在")
		return
	}
	if u.ID == id {
		writeAPIError(w, http.StatusBadRequest, "不能删除当前登录用户")
		return
	}
	if targetHas, err := store.UserHasPermission(id, "system.permissions"); err != nil {
		a.internalAPIError(w, err)
		return
	} else if targetHas {
		n, err := store.CountUsersWithPermission("system.permissions")
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if n <= 1 {
			writeAPIError(w, http.StatusBadRequest, "必须保留至少一个可管理权限的用户")
			return
		}
	}
	if err := store.DeleteUser(id); err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			writeAPIError(w, http.StatusBadRequest, err.Error())
			return
		}
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func containsID(ids []int64, target int64) bool {
	for _, id := range ids {
		if id == target {
			return true
		}
	}
	return false
}
