package httpapi

import (
	"net/http"
	"omnix/internal/domain"
	"omnix/internal/releaseexec"
	"omnix/internal/store"
	"os"
	"strings"
)

func (a *App) apiReleaseCredentials(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.credentials") == nil {
		return
	}
	items, err := store.ListReleaseCredentials()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if items == nil {
		items = []domain.ReleaseCredential{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiReleaseCredentialCreate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.credentials") == nil {
		return
	}
	var in struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		AuthType string `json:"auth_type"`
		Username string `json:"username"`
		Port     int    `json:"port"`
		Secret   string `json:"secret"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	id, err := store.CreateReleaseCredential(in.Name, in.Type, in.AuthType, in.Username, in.Port, in.Secret, "{}")
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *App) apiReleaseCredentialUpdate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.credentials") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	var in struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		AuthType string `json:"auth_type"`
		Username string `json:"username"`
		Port     int    `json:"port"`
		Secret   string `json:"secret"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := store.UpdateReleaseCredential(id, in.Name, in.Type, in.AuthType, in.Username, in.Port, in.Secret, "{}"); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiReleaseCredentialDelete(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.credentials") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	if err := store.DeleteReleaseCredential(id); err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiReleaseTasks(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	items, err := store.ListReleaseTasks()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if items == nil {
		items = []domain.ReleaseTask{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiReleaseTaskCreate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "release.tasks")
	if u == nil {
		return
	}
	var in struct {
		Name         string         `json:"name"`
		Type         string         `json:"type"`
		CredentialID int64          `json:"credential_id"`
		ResourceID   int64          `json:"resource_id"`
		ResourceIDs  []int64        `json:"resource_ids"`
		Config       map[string]any `json:"config"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if in.CredentialID > 0 && !userHasAny(u, "system.credentials") {
		writeAPIError(w, http.StatusForbidden, "引用发布凭据需要 system.credentials 权限")
		return
	}
	if in.Config == nil {
		in.Config = map[string]any{}
	}
	id, err := store.CreateReleaseTask(in.Name, in.Type, in.CredentialID, in.ResourceID, in.ResourceIDs, in.Config, u.Username)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (a *App) apiReleaseTaskDetail(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	t, err := store.GetReleaseTask(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if t == nil {
		writeAPIError(w, http.StatusNotFound, "任务不存在")
		return
	}
	runs, err := store.ListReleaseTaskRuns(id, 0)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if runs == nil {
		runs = []domain.ReleaseTaskRun{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": t.ID, "name": t.Name, "type": t.Type, "status": t.Status,
		"credential_id": t.CredentialID, "resource_id": t.ResourceID, "resource_ids": t.ResourceIDs, "config": t.Config,
		"log_text": t.LogText, "created_by": t.CreatedBy, "started_at": t.StartedAt,
		"finished_at": t.FinishedAt, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt,
		"runs": runs,
	})
}

func (a *App) apiReleaseTaskDelete(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	if err := store.DeleteReleaseTask(id); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiReleaseTaskUpdate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "release.tasks")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	var in struct {
		Name         string         `json:"name"`
		Type         string         `json:"type"`
		CredentialID int64          `json:"credential_id"`
		ResourceID   int64          `json:"resource_id"`
		ResourceIDs  []int64        `json:"resource_ids"`
		Config       map[string]any `json:"config"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if in.CredentialID > 0 && !userHasAny(u, "system.credentials") {
		writeAPIError(w, http.StatusForbidden, "引用发布凭据需要 system.credentials 权限")
		return
	}
	if in.Config == nil {
		in.Config = map[string]any{}
	}
	if err := store.UpdateReleaseTask(id, in.Name, in.Type, in.CredentialID, in.ResourceID, in.ResourceIDs, in.Config); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiReleaseSettings(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"keep_runs": store.ReleaseKeepRuns()})
}

func (a *App) apiReleaseSettingsUpdate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	var in struct {
		KeepRuns int `json:"keep_runs"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := store.SetReleaseKeepRuns(in.KeepRuns); err != nil {
		writeStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "keep_runs": store.ReleaseKeepRuns()})
}

func (a *App) apiReleaseTaskRun(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "release.tasks")
	if u == nil {
		return
	}
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	t, err := store.GetReleaseTask(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if t == nil {
		writeAPIError(w, http.StatusNotFound, "任务不存在")
		return
	}
	if t.CredentialID > 0 && !userHasAny(u, "system.credentials") {
		writeAPIError(w, http.StatusForbidden, "执行引用发布凭据的任务需要 system.credentials 权限")
		return
	}
	// basic validation before async run
	if strings.TrimSpace(t.Name) == "" {
		writeAPIError(w, http.StatusBadRequest, "任务无效")
		return
	}
	go releaseexec.Run(id)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "任务已开始执行"})
}

func writeStoreErr(w http.ResponseWriter, err error) {
	if ve, ok := err.(*domain.ValidationError); ok {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": strings.Join(ve.Messages, "；"), "errors": ve.Messages})
		return
	}
	writeAPIError(w, http.StatusBadRequest, err.Error())
}

func (a *App) apiReleasePlaybooks(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	items, err := releaseexec.ListPlaybooks()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiReleasePlaybookGet(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	name := r.PathValue("name")
	content, err := releaseexec.ReadPlaybook(name)
	if err != nil {
		if os.IsNotExist(err) {
			writeAPIError(w, http.StatusNotFound, "playbook 不存在")
			return
		}
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"name": name, "content": content})
}

func (a *App) apiReleasePlaybookSave(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "release.tasks") == nil {
		return
	}
	name := r.PathValue("name")
	var in struct {
		Content string `json:"content"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := releaseexec.SavePlaybook(name, in.Content); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": name})
}
