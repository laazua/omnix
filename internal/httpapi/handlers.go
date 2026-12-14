package httpapi

import (
	"bytes"
	"crypto/subtle"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"omnix/internal/cloud"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

type App struct {
	actions []Action
	syncer  *cloud.Syncer
}

func NewApp(actions []Action, syncer *cloud.Syncer) http.Handler {
	app := &App{actions: actions, syncer: syncer}
	mux := http.NewServeMux()
	// JSON API
	mux.HandleFunc("GET /api/me", app.apiMe)
	mux.HandleFunc("POST /api/login", app.apiLogin)
	mux.HandleFunc("POST /api/logout", app.apiLogout)
	mux.HandleFunc("GET /api/resources", app.apiResources)
	mux.HandleFunc("POST /api/resources", app.apiResourceCreate)
	mux.HandleFunc("GET /api/resources/{id}", app.apiResourceDetail)
	mux.HandleFunc("PUT /api/resources/{id}", app.apiResourceUpdate)
	mux.HandleFunc("DELETE /api/resources/{id}", app.apiResourceDelete)
	mux.HandleFunc("POST /api/resources/{id}/release", app.apiResourceRelease)
	mux.HandleFunc("POST /api/resources/{id}/actions/{actionID}", app.apiResourceAction)
	mux.HandleFunc("POST /api/sync/aliyun-ecs", app.apiSyncAliyun)
	mux.HandleFunc("POST /api/notifications/expiry/run", app.apiRunExpiryNotification)
	mux.HandleFunc("GET /api/tickets", app.apiTickets)
	mux.HandleFunc("POST /api/tickets", app.apiTicketCreate)
	mux.HandleFunc("GET /api/tickets/{id}", app.apiTicketDetail)
	mux.HandleFunc("POST /api/tickets/{id}/approve", app.apiTicketApprove)
	mux.HandleFunc("POST /api/tickets/{id}/reject", app.apiTicketReject)
	mux.HandleFunc("POST /api/tickets/{id}/start", app.apiTicketStart)
	mux.HandleFunc("POST /api/tickets/{id}/fulfill", app.apiTicketFulfill)
	mux.HandleFunc("POST /api/tickets/{id}/cancel", app.apiTicketCancel)
	mux.HandleFunc("GET /api/users", app.apiUsers)
	mux.HandleFunc("POST /api/users", app.apiUserCreate)
	mux.HandleFunc("PUT /api/users/{id}", app.apiUserUpdate)
	mux.HandleFunc("DELETE /api/users/{id}", app.apiUserDelete)
	mux.HandleFunc("GET /api/roles", app.apiRoles)
	mux.HandleFunc("POST /api/roles", app.apiRoleCreate)
	mux.HandleFunc("GET /api/roles/{id}", app.apiRoleDetail)
	mux.HandleFunc("PUT /api/roles/{id}", app.apiRoleUpdate)
	mux.HandleFunc("DELETE /api/roles/{id}", app.apiRoleDelete)
	mux.HandleFunc("GET /api/permissions", app.apiPermissions)
	mux.HandleFunc("POST /api/permissions", app.apiPermissionCreate)
	mux.HandleFunc("GET /api/permissions/{id}", app.apiPermissionDetail)
	mux.HandleFunc("PUT /api/permissions/{id}", app.apiPermissionUpdate)
	mux.HandleFunc("DELETE /api/permissions/{id}", app.apiPermissionDelete)
	mux.HandleFunc("GET /api/cloud-accounts", app.apiCloudAccounts)
	mux.HandleFunc("POST /api/cloud-accounts", app.apiCloudAccountCreate)
	mux.HandleFunc("GET /api/cloud-accounts/{id}", app.apiCloudAccountDetail)
	mux.HandleFunc("PUT /api/cloud-accounts/{id}", app.apiCloudAccountUpdate)
	mux.HandleFunc("DELETE /api/cloud-accounts/{id}", app.apiCloudAccountDelete)
	mux.HandleFunc("GET /api/export", app.exportCSV)
	mux.HandleFunc("GET /api/import/template", app.importTemplate)
	mux.HandleFunc("POST /api/import", app.apiImport)
	// 兼容下载/上传路径（E2E/外部调用）
	mux.HandleFunc("GET /import/template", app.importTemplate)
	mux.HandleFunc("POST /import", app.importUpload)
	mux.HandleFunc("GET /export", app.exportCSV)
	mux.HandleFunc("POST /action-callbacks/{id}", app.actionCallback)

	mux.HandleFunc("/", app.spaHandler())
	return csrfGuard(app.authGuard(mux))
}

func (a *App) spaHandler() http.HandlerFunc {
	dist := store.EnvOr("OMNIX_WEB_DIST", "web/dist")
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/action-callbacks/") {
			http.NotFound(w, r)
			return
		}
		clean := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
		p := filepath.Join(dist, clean)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			http.ServeFile(w, r, p)
			return
		}
		index := filepath.Join(dist, "index.html")
		if _, err := os.Stat(index); err != nil {
			http.Error(w, "前端未构建", http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, index)
	}
}

func (a *App) authGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, "/assets/") || path == "/favicon.ico" || strings.HasPrefix(path, "/action-callbacks/") || strings.HasPrefix(path, "/api/") || path == "/login" {
			next.ServeHTTP(w, r)
			return
		}
		if currentUser(r) == nil {
			if strings.Contains(r.Header.Get("Accept"), "text/html") {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			http.Error(w, "未登录", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func currentUser(r *http.Request) *domain.User {
	username, ok := parseSession(r)
	if !ok {
		return nil
	}
	user, err := store.GetUser(username)
	if err != nil {
		return nil
	}
	return user
}

func (a *App) internalError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func (a *App) actionCallback(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "无效回调", http.StatusBadRequest)
		return
	}
	token := r.FormValue("token")
	status := r.FormValue("status")
	reason := r.FormValue("reason")
	if status != "success" && status != "failed" {
		http.Error(w, "无效状态", http.StatusBadRequest)
		return
	}
	logRow, err := store.GetActionLog(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	if logRow == nil || logRow.CallbackToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(logRow.CallbackToken)) != 1 {
		http.Error(w, "回调校验失败", http.StatusForbidden)
		return
	}
	if err := store.UpdateActionLogStatus(id, status, reason); err != nil {
		a.internalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (a *App) importTemplate(w http.ResponseWriter, r *http.Request) {
	if u := currentUser(r); u == nil || !userHas(u, "resource.manage") {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Write(domain.Columns)
	writer.Write([]string{
		"srv-example", "物理服务器", "IDC", "", "", "2C4G", "10.0.0.1", "",
		"北京", "在用", "张三", "基础设施", "订单系统", "CC-01",
		"2026-01-01", "2027-01-01", "年付", "12000", "CNY", "",
		"web;prod", "示例行，导入前可删除",
	})
	writer.Flush()
	csvDownload(w, buf.String(), "resource-template.csv")
}

func (a *App) importUpload(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if user == nil || !userHas(user, "resource.manage") {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil || header == nil || header.Filename == "" {
		http.Error(w, "请选择 CSV 文件", http.StatusBadRequest)
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(file)
	if err != nil {
		a.internalError(w, err)
		return
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(raw) {
		http.Error(w, "文件无法解析，请使用 UTF-8 编码的 CSV", http.StatusBadRequest)
		return
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		http.Error(w, "文件无法解析，请使用 UTF-8 编码的 CSV", http.StatusBadRequest)
		return
	}
	if len(records) < 2 {
		http.Error(w, "文件中没有数据行", http.StatusBadRequest)
		return
	}
	headerRow := records[0]
	rows := make([]map[string]string, 0, len(records)-1)
	for _, record := range records[1:] {
		row := make(map[string]string, len(headerRow))
		for i, name := range headerRow {
			if i < len(record) {
				row[name] = record[i]
			}
		}
		rows = append(rows, row)
	}
	count, warnings, err := store.ImportCSV(rows, user.Username)
	if err != nil {
		var validation *domain.ImportValidationError
		if errors.As(err, &validation) {
			var msgs []string
			for _, row := range validation.Rows {
				msgs = append(msgs, fmt.Sprintf("第%d行 %s: %s", row.Line, row.Name, strings.Join(row.Errors, "；")))
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(strings.Join(msgs, "\n")))
			return
		}
		http.Error(w, "导入失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": count, "warnings": warnings})
}

func (a *App) exportCSV(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	holding := query.Get("holding")
	if holding == "" {
		holding = "current"
	}
	rows, err := store.ListResources(
		query.Get("q"), query.Get("type"), query.Get("status"), query.Get("department"),
		holding, query.Get("expiring"),
	)
	if err != nil {
		a.internalError(w, err)
		return
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Write(domain.Columns)
	for _, row := range rows {
		record := make([]string, 0, len(domain.Columns))
		for _, col := range domain.Columns {
			record = append(record, store.ResourceColumn(row, col))
		}
		writer.Write(record)
	}
	writer.Flush()
	csvDownload(w, buf.String(), "resources.csv")
}

func csvDownload(w http.ResponseWriter, text, filename string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Write([]byte("\ufeff" + text))
}
