package app

import (
	"bytes"
	"crypto/subtle"
	"encoding/csv"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

type App struct {
	pages   map[string]*template.Template
	actions []Action
	syncer  *Syncer
}

var pageNames = []string{
	"login.html",
	"resources.html",
	"resource_form.html",
	"resource_detail.html",
	"import_result.html",
	"users.html",
	"tickets.html",
	"ticket_form.html",
	"ticket_detail.html",
}

var templateFuncs = template.FuncMap{
	"get":  func(m map[string]string, key string) string { return m[key] },
	"join": strings.Join,
	"roleLabel": func(role string) string {
		switch role {
		case "admin":
			return "管理员"
		case "ops":
			return "运维"
		case "requester":
			return "申请人"
		}
		return role
	},
	"actionLabel": func(action string) string {
		switch action {
		case "create":
			return "创建"
		case "update":
			return "修改"
		case "delete":
			return "删除"
		case "approve":
			return "审批通过"
		case "reject":
			return "驳回"
		case "start":
			return "开始处理"
		case "fulfill":
			return "完成"
		case "cancel":
			return "取消"
		}
		return action
	},
}

func parseTemplates() map[string]*template.Template {
	pages := make(map[string]*template.Template, len(pageNames))
	for _, page := range pageNames {
		pages[page] = template.Must(
			template.New("").Funcs(templateFuncs).ParseFiles(
				"templates/base.html", "templates/"+page,
			),
		)
	}
	return pages
}

func newApp(actions []Action, syncer *Syncer) http.Handler {
	app := &App{pages: parseTemplates(), actions: actions, syncer: syncer}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("GET /{$}", app.index)
	mux.HandleFunc("GET /login", app.loginForm)
	mux.HandleFunc("POST /login", app.login)
	mux.HandleFunc("GET /logout", app.logout)
	mux.HandleFunc("GET /resources", app.resourceList)
	mux.HandleFunc("GET /resources/new", app.resourceNew)
	mux.HandleFunc("POST /resources", app.resourceCreate)
	mux.HandleFunc("GET /resources/{id}", app.resourceDetail)
	mux.HandleFunc("GET /resources/{id}/edit", app.resourceEdit)
	mux.HandleFunc("POST /resources/{id}", app.resourceUpdate)
	mux.HandleFunc("POST /resources/{id}/delete", app.resourceDelete)
	mux.HandleFunc("POST /resources/{id}/release", app.resourceRelease)
	mux.HandleFunc("POST /resources/{id}/actions/{actionID}", app.resourceAction)
	mux.HandleFunc("POST /sync/aliyun-ecs", app.syncAliyunECS)
	mux.HandleFunc("GET /users", app.usersPage)
	mux.HandleFunc("POST /users", app.userCreate)
	mux.HandleFunc("GET /tickets", app.ticketList)
	mux.HandleFunc("GET /tickets/new", app.ticketNew)
	mux.HandleFunc("POST /tickets", app.ticketCreate)
	mux.HandleFunc("GET /tickets/{id}", app.ticketDetail)
	mux.HandleFunc("POST /tickets/{id}/approve", app.ticketApprove)
	mux.HandleFunc("POST /tickets/{id}/reject", app.ticketReject)
	mux.HandleFunc("POST /tickets/{id}/start", app.ticketStart)
	mux.HandleFunc("POST /tickets/{id}/fulfill", app.ticketFulfill)
	mux.HandleFunc("POST /tickets/{id}/cancel", app.ticketCancel)
	mux.HandleFunc("POST /action-callbacks/{id}", app.actionCallback)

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
	mux.HandleFunc("GET /api/export", app.exportCSV)
	mux.HandleFunc("GET /api/import/template", app.importTemplate)
	mux.HandleFunc("POST /api/import", app.apiImport)
	mux.HandleFunc("GET /import/template", app.importTemplate)
	mux.HandleFunc("POST /import", app.importUpload)
	mux.HandleFunc("GET /export", app.exportCSV)

	mux.HandleFunc("/", app.spaHandler())
	return csrfGuard(app.authGuard(mux))
}

func (a *App) spaHandler() http.HandlerFunc {
	dist := envOr("OMNIX_WEB_DIST", "web/dist")
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeAPIError(w, http.StatusNotFound, "not found")
			return
		}
		clean := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
		p := filepath.Join(dist, clean)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			http.ServeFile(w, r, p)
			return
		}
		http.ServeFile(w, r, filepath.Join(dist, "index.html"))
	}
}

func (a *App) authGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasPrefix(path, "/static/") || strings.HasPrefix(path, "/assets/") || path == "/login" || path == "/favicon.ico" || strings.HasPrefix(path, "/action-callbacks/") || strings.HasPrefix(path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if currentUser(r) == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func currentUser(r *http.Request) *User {
	username, ok := parseSession(r)
	if !ok {
		return nil
	}
	user, err := getUser(username)
	if err != nil {
		return nil
	}
	return user
}

func isStaff(user *User) bool {
	return user != nil && (user.Role == "admin" || user.Role == "ops")
}

func requireAdmin(w http.ResponseWriter, user *User) bool {
	if user == nil || user.Role != "admin" {
		http.Error(w, "权限不足", http.StatusForbidden)
		return false
	}
	return true
}

func (a *App) render(w http.ResponseWriter, r *http.Request, page string, data map[string]any, status int) {
	// 浏览器导航请求优先返回 SPA（若已构建）；Go 测试/非浏览器请求保留模板渲染。
	if strings.Contains(r.Header.Get("Accept"), "text/html") {
		if dist := envOr("OMNIX_WEB_DIST", "web/dist"); dist != "" {
			if _, err := os.Stat(filepath.Join(dist, "index.html")); err == nil {
				http.ServeFile(w, r, filepath.Join(dist, "index.html"))
				return
			}
		}
	}
	if data == nil {
		data = map[string]any{}
	}
	data["CSRF"] = csrfFromContext(r)
	var buf bytes.Buffer
	if err := a.pages[page].ExecuteTemplate(&buf, "base", data); err != nil {
		http.Error(w, "模板渲染失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func (a *App) renderOK(w http.ResponseWriter, r *http.Request, page string, data map[string]any) {
	a.render(w, r, page, data, http.StatusOK)
}

func (a *App) internalError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/resources", http.StatusSeeOther)
}

// ---- 认证 ----

func (a *App) loginForm(w http.ResponseWriter, r *http.Request) {
	if currentUser(r) != nil {
		http.Redirect(w, r, "/resources", http.StatusSeeOther)
		return
	}
	a.renderOK(w, r, "login.html", map[string]any{"User": nil, "Error": nil})
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	user, err := getUser(username)
	if err != nil {
		a.internalError(w, err)
		return
	}
	if user == nil || !verifyPassword(password, user.PasswordHash) {
		a.render(w, r, "login.html", map[string]any{
			"User": nil, "Error": "用户名或密码错误",
		}, http.StatusUnauthorized)
		return
	}
	setSession(w, user.Username)
	http.Redirect(w, r, "/resources", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	clearSession(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// ---- 资源 ----

func (a *App) resourceList(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	q := query.Get("q")
	rtype := query.Get("type")
	status := query.Get("status")
	department := query.Get("department")
	rows, err := listResources(q, rtype, status, department)
	if err != nil {
		a.internalError(w, err)
		return
	}
	departments, err := listDepartments()
	if err != nil {
		a.internalError(w, err)
		return
	}
	data := map[string]any{
		"User":        currentUser(r),
		"Rows":        rows,
		"Q":           q,
		"Type":        rtype,
		"Status":      status,
		"Department":  department,
		"Types":       Types,
		"Statuses":    Statuses,
		"Departments": departments,
		"Flash":       query.Get("flash"),
		"Error":       query.Get("error"),
	}
	if a.syncer != nil {
		if st, ok := a.syncer.LastStatus(); ok {
			data["SyncStatus"] = st
			data["HasSyncStatus"] = true
		}
	}
	a.renderOK(w, r, "resources.html", data)
}

func (a *App) resourceNew(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	a.renderOK(w, r, "resource_form.html", map[string]any{
		"User":     user,
		"Resource": map[string]string{},
		"Editing":  false,
		"Errors":   nil,
		"Types":    Types,
		"Statuses": Statuses,
		"Action":   "/resources",
	})
}

func formResource(r *http.Request) map[string]string {
	data := make(map[string]string, len(Columns))
	for _, col := range Columns {
		data[col] = r.FormValue(col)
	}
	return data
}

func (a *App) resourceCreate(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	data := formResource(r)
	id, err := createResource(data, user.Username)
	if err != nil {
		var validation *ValidationError
		if errors.As(err, &validation) {
			a.render(w, r, "resource_form.html", map[string]any{
				"User": user, "Resource": data, "Editing": false, "Errors": validation.Messages,
				"Types": Types, "Statuses": Statuses, "Action": "/resources",
			}, http.StatusBadRequest)
			return
		}
		a.internalError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/resources/%d?flash=%s", id, url.QueryEscape("已创建")),
		http.StatusSeeOther)
}

func (a *App) resourceDetail(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	resource, err := getResource(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	if resource == nil {
		http.Error(w, "资源不存在", http.StatusNotFound)
		return
	}
	logs, err := listLogs(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	actionLogs, err := listActionLogs(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	a.renderOK(w, r, "resource_detail.html", map[string]any{
		"User":       currentUser(r),
		"Resource":   resource,
		"Logs":       logs,
		"ActionLogs": actionLogs,
		"Actions":    matchActions(a.actions, *resource),
		"Flash":      r.URL.Query().Get("flash"),
		"Error":      r.URL.Query().Get("error"),
	})
}

func (a *App) resourceEdit(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	resource, err := getResource(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	if resource == nil {
		http.Error(w, "资源不存在", http.StatusNotFound)
		return
	}
	data := make(map[string]string, len(Columns))
	for _, col := range Columns {
		data[col] = resourceColumn(*resource, col)
	}
	a.renderOK(w, r, "resource_form.html", map[string]any{
		"User": user, "Resource": data, "Editing": true, "Errors": nil,
		"Types": Types, "Statuses": Statuses,
		"Action": fmt.Sprintf("/resources/%d", id),
	})
}

func (a *App) resourceUpdate(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	data := formResource(r)
	changes, err := updateResource(id, data, user.Username)
	if err != nil {
		var validation *ValidationError
		if errors.As(err, &validation) {
			a.render(w, r, "resource_form.html", map[string]any{
				"User": user, "Resource": data, "Editing": true, "Errors": validation.Messages,
				"Types": Types, "Statuses": Statuses,
				"Action": fmt.Sprintf("/resources/%d", id),
			}, http.StatusBadRequest)
			return
		}
		a.internalError(w, err)
		return
	}
	if changes == nil {
		http.Error(w, "资源不存在", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/resources/%d?flash=%s", id, url.QueryEscape("已保存")),
		http.StatusSeeOther)
}

func (a *App) resourceDelete(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := deleteResource(id, user.Username); err != nil {
		a.internalError(w, err)
		return
	}
	http.Redirect(w, r, "/resources?flash="+url.QueryEscape("已删除"), http.StatusSeeOther)
}

// ---- CSV ----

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
	logRow, err := getActionLog(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	if logRow == nil || logRow.CallbackToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(logRow.CallbackToken)) != 1 {
		http.Error(w, "回调校验失败", http.StatusForbidden)
		return
	}
	if err := updateActionLogStatus(id, status, reason); err != nil {
		a.internalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (a *App) syncAliyunECS(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if user == nil || user.Role == "requester" {
		http.Error(w, "无权限", http.StatusForbidden)
		return
	}
	if a.syncer == nil {
		http.Redirect(w, r, "/resources?error="+url.QueryEscape("同步未配置"), http.StatusSeeOther)
		return
	}
	sum, err := a.syncer.Sync("manual")
	if err != nil {
		http.Redirect(w, r, "/resources?error="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/resources?flash="+url.QueryEscape(sum.Message()), http.StatusSeeOther)
}

func (a *App) importTemplate(w http.ResponseWriter, r *http.Request) {
	if !isStaff(currentUser(r)) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Write(Columns)
	writer.Write([]string{
		"srv-example", "物理服务器", "IDC", "", "2C4G", "10.0.0.1", "",
		"北京", "在用", "张三", "基础设施", "订单系统", "CC-01", "web;prod",
		"示例行，导入前可删除",
	})
	writer.Flush()
	csvDownload(w, buf.String(), "resource-template.csv")
}

func (a *App) importUpload(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil || header == nil || header.Filename == "" {
		a.render(w, r, "import_result.html", map[string]any{
			"User": user, "Count": 0, "ImportErrors": []string{"请选择 CSV 文件"},
		}, http.StatusBadRequest)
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
		a.render(w, r, "import_result.html", map[string]any{
			"User": user, "Count": 0,
			"ImportErrors": []string{"文件无法解析，请使用 UTF-8 编码的 CSV"},
		}, http.StatusBadRequest)
		return
	}
	reader := csv.NewReader(bytes.NewReader(raw))
	// 与 Python DictReader 一致：字段数多于或少于表头时仍尽量解析。
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		a.render(w, r, "import_result.html", map[string]any{
			"User": user, "Count": 0,
			"ImportErrors": []string{"文件无法解析，请使用 UTF-8 编码的 CSV"},
		}, http.StatusBadRequest)
		return
	}
	if len(records) < 2 {
		a.render(w, r, "import_result.html", map[string]any{
			"User": user, "Count": 0, "ImportErrors": []string{"文件中没有数据行"},
		}, http.StatusBadRequest)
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
	count, err := importCSV(rows, user.Username)
	if err != nil {
		var validation *ImportValidationError
		if errors.As(err, &validation) {
			a.render(w, r, "import_result.html", map[string]any{
				"User": user, "Count": 0, "ImportRows": validation.Rows,
			}, http.StatusBadRequest)
			return
		}
		a.internalError(w, err)
		return
	}
	a.renderOK(w, r, "import_result.html", map[string]any{
		"User": user, "Count": count,
	})
}

func (a *App) exportCSV(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	rows, err := listResources(
		query.Get("q"), query.Get("type"), query.Get("status"), query.Get("department"),
	)
	if err != nil {
		a.internalError(w, err)
		return
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Write(Columns)
	for _, row := range rows {
		record := make([]string, 0, len(Columns))
		for _, col := range Columns {
			record = append(record, resourceColumn(row, col))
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

// ---- 用户管理 ----

func (a *App) usersPage(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !requireAdmin(w, user) {
		return
	}
	users, err := listUsers()
	if err != nil {
		a.internalError(w, err)
		return
	}
	a.renderOK(w, r, "users.html", map[string]any{"User": user, "Users": users})
}

func (a *App) userCreate(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !requireAdmin(w, user) {
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	role := r.FormValue("role")
	if role == "" {
		role = "ops"
	}
	if !contains(Roles, role) || username == "" || len(password) < 6 {
		users, _ := listUsers()
		a.render(w, r, "users.html", map[string]any{
			"User": user, "Users": users,
			"Error": "用户名不能为空，密码至少 6 位，角色只能是 admin / ops / requester",
		}, http.StatusBadRequest)
		return
	}
	if err := createUser(username, password, role); err != nil {
		users, _ := listUsers()
		a.render(w, r, "users.html", map[string]any{
			"User": user, "Users": users, "Error": "创建失败: " + err.Error(),
		}, http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/users", http.StatusSeeOther)
}

// ---- 工单 ----

func (a *App) ticketList(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	status := r.URL.Query().Get("status")
	ttype := r.URL.Query().Get("type")
	requester := ""
	if user.Role == "requester" {
		requester = user.Username
	}
	tickets, err := listTickets(requester, status, ttype)
	if err != nil {
		a.internalError(w, err)
		return
	}
	a.renderOK(w, r, "tickets.html", map[string]any{
		"User": user, "Tickets": tickets, "Status": status, "Type": ttype,
		"Statuses": TicketStatuses, "Types": TicketTypes,
		"Flash": r.URL.Query().Get("flash"),
	})
}

func (a *App) ticketNew(w http.ResponseWriter, r *http.Request) {
	a.renderOK(w, r, "ticket_form.html", map[string]any{
		"User": currentUser(r), "Errors": nil,
		"Data": map[string]string{"quantity": "1"}, "Types": Types,
	})
}

func (a *App) ticketCreate(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	keys := []string{"department", "resource_type", "spec", "quantity", "purpose", "due_date"}
	data := make(map[string]string, len(keys))
	for _, key := range keys {
		data[key] = r.FormValue(key)
	}
	id, err := createApplication(data, user.Username)
	if err != nil {
		var validation *ValidationError
		if errors.As(err, &validation) {
			a.render(w, r, "ticket_form.html", map[string]any{
				"User": user, "Errors": validation.Messages, "Data": data, "Types": Types,
			}, http.StatusBadRequest)
			return
		}
		a.internalError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/tickets/%d?flash=%s", id, url.QueryEscape("已提交")),
		http.StatusSeeOther)
}

func (a *App) ticketDetail(w http.ResponseWriter, r *http.Request) {
	user, ticket, ok := a.ticketForUser(w, r)
	if !ok {
		return
	}
	var idleResources []Resource
	if ticket.Type == "申请" && ticket.Status == "处理中" && isStaff(user) {
		var err error
		idleResources, err = listResources("", "", "空闲", "")
		if err != nil {
			a.internalError(w, err)
			return
		}
	}
	logs, err := listTicketLogs(ticket.ID)
	if err != nil {
		a.internalError(w, err)
		return
	}
	a.renderOK(w, r, "ticket_detail.html", map[string]any{
		"User": user, "Ticket": ticket, "Logs": logs,
		"IdleResources": idleResources,
		"Flash":         r.URL.Query().Get("flash"),
		"Error":         r.URL.Query().Get("error"),
	})
}

func (a *App) ticketForUser(w http.ResponseWriter, r *http.Request) (*User, *Ticket, bool) {
	user := currentUser(r)
	id, ok := pathID(w, r)
	if !ok {
		return nil, nil, false
	}
	ticket, err := getTicket(id)
	if err != nil {
		a.internalError(w, err)
		return nil, nil, false
	}
	if ticket == nil {
		http.Error(w, "工单不存在", http.StatusNotFound)
		return nil, nil, false
	}
	if user.Role == "requester" && ticket.Requester != user.Username {
		http.Error(w, "权限不足", http.StatusForbidden)
		return nil, nil, false
	}
	return user, ticket, true
}

func backToTicket(w http.ResponseWriter, r *http.Request, id int64, message string, isError bool) {
	key := "flash"
	if isError {
		key = "error"
	}
	http.Redirect(w, r,
		fmt.Sprintf("/tickets/%d?%s=%s", id, key, url.QueryEscape(message)),
		http.StatusSeeOther)
}

func (a *App) ticketApprove(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !requireAdmin(w, user) {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := approveTicket(id, user.Username); err != nil {
		a.ticketError(w, r, id, err)
		return
	}
	backToTicket(w, r, id, "已通过审批", false)
}

func (a *App) ticketReject(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !requireAdmin(w, user) {
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := rejectTicket(id, user.Username, r.FormValue("reason")); err != nil {
		a.ticketError(w, r, id, err)
		return
	}
	backToTicket(w, r, id, "已驳回", false)
}

func (a *App) ticketStart(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := startTicket(id, user.Username); err != nil {
		a.ticketError(w, r, id, err)
		return
	}
	backToTicket(w, r, id, "已开始处理", false)
}

func (a *App) ticketFulfill(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if !isStaff(user) {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var resourceID *int64
	if raw := r.FormValue("resource_id"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			backToTicket(w, r, id, "资源编号无效", true)
			return
		}
		resourceID = &parsed
	}
	if err := fulfillTicket(id, user.Username, resourceID); err != nil {
		a.ticketError(w, r, id, err)
		return
	}
	backToTicket(w, r, id, "工单已完成", false)
}

func (a *App) ticketCancel(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ticket, err := getTicket(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	if ticket == nil {
		http.Error(w, "工单不存在", http.StatusNotFound)
		return
	}
	if user.Role != "admin" && ticket.Requester != user.Username {
		http.Error(w, "权限不足", http.StatusForbidden)
		return
	}
	if err := cancelTicket(id, user.Username); err != nil {
		a.ticketError(w, r, id, err)
		return
	}
	backToTicket(w, r, id, "已取消", false)
}

// ticketError 处理工单操作错误；返回 true 表示已写入响应。
func (a *App) ticketError(w http.ResponseWriter, r *http.Request, id int64, err error) bool {
	var validation *ValidationError
	if errors.As(err, &validation) {
		backToTicket(w, r, id, strings.Join(validation.Messages, "；"), true)
		return true
	}
	a.internalError(w, err)
	return false
}

func (a *App) resourceRelease(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ticketID, err := createRelease(id, user.Username)
	if err != nil {
		var validation *ValidationError
		if errors.As(err, &validation) {
			http.Redirect(w, r, fmt.Sprintf(
				"/resources/%d?error=%s", id, url.QueryEscape(strings.Join(validation.Messages, "；")),
			), http.StatusSeeOther)
			return
		}
		a.internalError(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/tickets/%d?flash=%s", ticketID,
		url.QueryEscape("回收工单已创建")), http.StatusSeeOther)
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "无效的编号", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func (a *App) resourceAction(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	resource, err := getResource(id)
	if err != nil {
		a.internalError(w, err)
		return
	}
	if resource == nil {
		http.Error(w, "资源不存在", http.StatusNotFound)
		return
	}
	actionID := r.PathValue("actionID")
	var action *Action
	for i := range a.actions {
		if a.actions[i].ID == actionID {
			action = &a.actions[i]
			break
		}
	}
	if action == nil || len(matchActions([]Action{*action}, *resource)) == 0 {
		http.Error(w, "操作不可用", http.StatusBadRequest)
		return
	}
	switch action.Connector {
	case "deeplink":
		target, err := renderActionURL(*action, *resource)
		if err != nil {
			_ = addActionLog(resource.ID, user.Username, action.ID, action.Name, resource.Provider, action.Connector, "", "failed", err.Error())
			http.Redirect(w, r, fmt.Sprintf("/resources/%d?error=%s", resource.ID, url.QueryEscape(err.Error())), http.StatusSeeOther)
			return
		}
		if err := addActionLog(resource.ID, user.Username, action.ID, action.Name, resource.Provider, action.Connector, target, "success", ""); err != nil {
			a.internalError(w, err)
			return
		}
		http.Redirect(w, r, target, http.StatusSeeOther)
	case "webhook":
		target, _, _, _, err := renderWebhook(*action, *resource)
		if err != nil {
			_ = addActionLog(resource.ID, user.Username, action.ID, action.Name, resource.Provider, action.Connector, target, "failed", err.Error())
			http.Redirect(w, r, fmt.Sprintf("/resources/%d?error=%s", resource.ID, url.QueryEscape(err.Error())), http.StatusSeeOther)
			return
		}
		token, err := randomToken()
		if err != nil {
			a.internalError(w, err)
			return
		}
		logID, _, err := insertActionLog(resource.ID, user.Username, action.ID, action.Name, resource.Provider, action.Connector, target, "running", "执行中", token)
		if err != nil {
			a.internalError(w, err)
			return
		}
		go runWebhookAction(logID, *action, *resource)
		http.Redirect(w, r, fmt.Sprintf("/resources/%d?flash=%s", resource.ID, url.QueryEscape(action.Name+": 已触发（执行中）")), http.StatusSeeOther)
	default:
		http.Error(w, "不支持的操作类型", http.StatusBadRequest)
	}
}
