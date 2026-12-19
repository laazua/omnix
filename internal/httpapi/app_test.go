package httpapi

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

type testEnv struct {
	t      *testing.T
	server *httptest.Server
	client *http.Client
	csrf   string
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	resetLoginLimiter()
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := store.InitDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
	for _, u := range [][3]string{
		{"admin", "adminpw", "admin"},
		{"ops", "opspw", "ops"},
		{"req", "reqpw", "requester"},
		{"req2", "req2pw", "requester"},
	} {
		if err := store.CreateUser(u[0], u[1], u[2]); err != nil {
			t.Fatalf("createUser %s: %v", u[0], err)
		}
	}
	server := httptest.NewServer(NewApp(nil, nil))
	t.Cleanup(server.Close)
	return &testEnv{t: t, server: server, client: newClient(t)}
}

func newClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	return &http.Client{Jar: jar}
}

func (e *testEnv) url(path string) string { return e.server.URL + path }

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(b)
}

func (e *testEnv) doJSON(method, path string, body any) (*http.Response, string) {
	e.t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, e.url(path), r)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if e.csrf != "" && method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("X-CSRF-Token", e.csrf)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("do %s %s: %v", method, path, err)
	}
	return resp, readBody(e.t, resp)
}

func (e *testEnv) get(path string) (*http.Response, string) {
	return e.doJSON(http.MethodGet, path, nil)
}
func (e *testEnv) postJSON(path string, body any) (*http.Response, string) {
	return e.doJSON(http.MethodPost, path, body)
}
func (e *testEnv) putJSON(path string, body any) (*http.Response, string) {
	return e.doJSON(http.MethodPut, path, body)
}
func (e *testEnv) del(path string) (*http.Response, string) {
	return e.doJSON(http.MethodDelete, path, nil)
}

func (e *testEnv) bootstrapCSRF() {
	e.t.Helper()
	if e.csrf != "" {
		return
	}
	r, body := e.get("/api/me")
	r.Body.Close()
	var m map[string]any
	_ = json.Unmarshal([]byte(body), &m)
	if v, ok := m["csrf"].(string); ok {
		e.csrf = v
	}
}

func (e *testEnv) login(username, password string) *http.Response {
	e.t.Helper()
	e.bootstrapCSRF()
	resp, _ := e.postJSON("/api/login", map[string]string{"username": username, "password": password})
	if resp.StatusCode == http.StatusOK {
		// refresh csrf
		r2, body := e.get("/api/me")
		r2.Body.Close()
		var m map[string]any
		_ = json.Unmarshal([]byte(body), &m)
		if v, ok := m["csrf"].(string); ok {
			e.csrf = v
		}
	}
	return resp
}

func (e *testEnv) mustLogin(username, password string) {
	e.t.Helper()
	resp := e.login(username, password)
	if resp.StatusCode != http.StatusOK {
		e.t.Fatalf("login %s status=%d", username, resp.StatusCode)
	}
}

func (e *testEnv) token() string { return e.csrf }

func (e *testEnv) post(path string, values url.Values) (*http.Response, string) {
	e.t.Helper()
	// 兼容旧测试：表单 POST（保留用于少量未迁移用例）
	req, err := http.NewRequest(http.MethodPost, e.url(path), strings.NewReader(values.Encode()))
	if err != nil {
		e.t.Fatalf("POST %s: %v", path, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if e.csrf != "" {
		req.Header.Set("X-CSRF-Token", e.csrf)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("POST %s: %v", path, err)
	}
	return resp, readBody(e.t, resp)
}

func resourcePayload(name string, override map[string]any) map[string]any {
	m := map[string]any{
		"name": name, "type": "物理服务器", "provider": "", "external_id": "",
		"spec": "", "ip": "", "private_ip": "", "region": "",
		"status": "空闲", "owner": "张三", "department": "基础设施",
		"business_system": "", "cost_center": "", "tags": "", "notes": "",
	}
	for k, v := range override {
		m[k] = v
	}
	return m
}

func ticketPayload(resourceType, purpose string) map[string]any {
	return map[string]any{
		"type": "申请", "resource_type": resourceType, "spec": "2C4G", "quantity": 1,
		"department": "业务", "purpose": purpose, "due_date": "2026-12-31",
	}
}

func (e *testEnv) makeResource(name, status string) int64 {
	e.t.Helper()
	e.mustLogin("admin", "adminpw")
	resp, body := e.postJSON("/api/resources", resourcePayload(name, map[string]any{"status": status}))
	if resp.StatusCode != http.StatusCreated {
		e.t.Fatalf("create resource: %d %s", resp.StatusCode, body)
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(body), &m)
	id, _ := m["id"].(float64)
	return int64(id)
}

func onlyTicketID(t *testing.T) int64 {
	t.Helper()
	tickets, err := store.ListTickets("", "", "")
	if err != nil || len(tickets) != 1 {
		t.Fatalf("tickets: %v %+v", err, tickets)
	}
	return tickets[0].ID
}

func uploadCSV(t *testing.T, env *testEnv, content string) (*http.Response, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if err := writer.WriteField("csrf_token", env.csrf); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("file", "upload.csv")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	writer.Close()
	req, err := http.NewRequest(http.MethodPost, env.url("/import"), &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if env.csrf != "" {
		req.Header.Set("X-CSRF-Token", env.csrf)
	}
	resp, err := env.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp, readBody(t, resp)
}

func TestLoginRequiredRedirects(t *testing.T) {
	env := newTestEnv(t)
	client := newClient(t)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, _ := http.NewRequest(http.MethodGet, env.url("/resources"), nil)
	req.Header.Set("Accept", "text/html")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "/login" {
		t.Fatalf("location = %q, want /login", got)
	}
	// 非浏览器/API 未登录返回 401
	resp2, err := client.Get(env.url("/api/resources"))
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("api status = %d, want 401", resp2.StatusCode)
	}
}

func TestLoginLogout(t *testing.T) {
	env := newTestEnv(t)
	resp := env.login("admin", "adminpw")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", resp.StatusCode)
	}
	resp2, body := env.get("/api/me")
	if resp2.StatusCode != http.StatusOK || !strings.Contains(body, "admin") {
		t.Fatalf("me: %d %s", resp2.StatusCode, body)
	}
	resp3, _ := env.postJSON("/api/logout", map[string]any{})
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("logout status = %d", resp3.StatusCode)
	}
	resp4, _ := env.get("/api/me")
	if resp4.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized after logout, got %d", resp4.StatusCode)
	}
}

func TestCreateAndDuplicateName(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/resources", resourcePayload("srv1", nil))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create failed: %d %s", resp.StatusCode, body)
	}
	resp, body = env.postJSON("/api/resources", resourcePayload("srv1", nil))
	if resp.StatusCode != http.StatusCreated || !strings.Contains(body, "名称与已有资源重复") {
		t.Fatalf("duplicate name should warn but save: %d %s", resp.StatusCode, body)
	}
	rows, _ := store.ListResources("", "", "", "", "all", "")
	if len(rows) != 2 {
		t.Fatalf("expected 2 resources, got %d", len(rows))
	}
}

func TestMissingRequiredField(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/resources", map[string]any{"name": "x", "type": "物理服务器", "status": "在用"})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "缺少必填字段") {
		t.Fatalf("validation failed: %d %s", resp.StatusCode, body)
	}
	rows, _ := store.ListResources("", "", "", "", "all", "")
	if len(rows) != 0 {
		t.Fatalf("expected no resources, got %d", len(rows))
	}
}

func TestSearchAndCombinationFilter(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	env.postJSON("/api/resources", resourcePayload("web01", map[string]any{"type": "云主机", "department": "业务", "owner": "李四"}))
	env.postJSON("/api/resources", resourcePayload("db01", map[string]any{"type": "数据库", "department": "基础设施", "owner": "王五", "tags": "db"}))

	_, body := env.get("/api/resources?q=web")
	if !strings.Contains(body, "web01") || strings.Contains(body, "db01") {
		t.Fatalf("q filter wrong: %s", body)
	}
	_, body = env.get("/api/resources?type=" + url.QueryEscape("数据库") + "&department=" + url.QueryEscape("基础设施"))
	if !strings.Contains(body, "db01") || strings.Contains(body, "web01") {
		t.Fatalf("combination filter wrong: %s", body)
	}
	_, body = env.get("/api/resources?q=" + url.QueryEscape("不存在"))
	if !strings.Contains(body, "\"resources\":[]") {
		t.Fatalf("empty state missing: %s", body)
	}
}

func TestImportValidAndAtomic(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	// 旧列头（缺少新增生命周期列）也可导入
	resp, body := uploadCSV(t, env, "name,type,provider,external_id,spec,ip,private_ip,region,status,owner,department,business_system,cost_center,tags,notes\nsrv-a,物理服务器,,,,,,,在用,张三,基础设施,,,,web,\n")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "\"count\":1") {
		t.Fatalf("import failed: %d %s", resp.StatusCode, body)
	}

	// 名称重复不再阻断，但会返回 warning；云身份冲突才阻断
	resp, body = uploadCSV(t, env, "name,type,provider,external_id,cloud_account_id,spec,ip,private_ip,region,status,owner,department,business_system,cost_center,purchased_on,expires_on,billing_cycle,cost_amount,currency,released_at,tags,notes\nsrv-b,物理服务器,阿里云,i-1,,,,,cn-hangzhou,在用,张三,基础设施,,,2026-01-01,2027-01-01,年付,1200,CNY,,web,\nsrv-a,物理服务器,,,,,,,,在用,张三,基础设施,,,,,,,,,,\n")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "名称与已有资源重复") {
		t.Fatalf("name dup should warn not fail: %d %s", resp.StatusCode, body)
	}
	rows, _ := store.ListResources("", "", "", "", "all", "")
	if len(rows) != 3 {
		t.Fatalf("unexpected resources: %+v", rows)
	}

	// external_id 身份冲突：整批拒绝
	resp, body = uploadCSV(t, env, "name,type,provider,external_id,cloud_account_id,spec,ip,private_ip,region,status,owner,department,business_system,cost_center,purchased_on,expires_on,billing_cycle,cost_amount,currency,released_at,tags,notes\nsrv-c,云主机,阿里云,i-1,,,,,cn-hangzhou,在用,李四,基础设施,,,,,,,,,,\n")
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "云资源已存在") {
		t.Fatalf("identity conflict not rejected: %d %s", resp.StatusCode, body)
	}
	rows, _ = store.ListResources("", "", "", "", "all", "")
	if len(rows) != 3 {
		t.Fatalf("atomicity broken: %+v", rows)
	}
}

func TestExportRequiresAuth(t *testing.T) {
	env := newTestEnv(t)
	resp, body := env.get("/api/export")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauth status=%d body=%s", resp.StatusCode, body)
	}
	// no-perm user
	env.mustLogin("admin", "adminpw")
	resp, body = env.postJSON("/api/roles", map[string]any{"name": "空角色", "code": "empty", "permission_ids": []any{}})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create role status=%d body=%s", resp.StatusCode, body)
	}
	var roleRes map[string]any
	if err := json.Unmarshal([]byte(body), &roleRes); err != nil {
		t.Fatalf("json: %v", err)
	}
	roleObj, _ := roleRes["role"].(map[string]any)
	if roleObj == nil {
		roleObj = roleRes
	}
	rid := int64(roleObj["id"].(float64))
	resp, body = env.postJSON("/api/users", map[string]any{"username": "nolist", "password": "Str0ng!Pass1", "role_ids": []any{rid}})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create user status=%d body=%s", resp.StatusCode, body)
	}
	env.mustLogin("nolist", "Str0ng!Pass1")
	resp, body = env.get("/api/export")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("no-perm status=%d body=%s", resp.StatusCode, body)
	}
	env.mustLogin("admin", "adminpw")
	resp, body = env.get("/api/export")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin status=%d body=%s", resp.StatusCode, body)
	}
}

func TestExportFiltered(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	env.postJSON("/api/resources", resourcePayload("web01", map[string]any{"type": "云主机"}))
	env.postJSON("/api/resources", resourcePayload("db01", map[string]any{"type": "数据库"}))

	_, body := env.get("/export?type=" + url.QueryEscape("数据库"))
	raw := []byte(body)
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[1][0] != "db01" {
		t.Fatalf("export rows: %v", records)
	}
}

func TestLogsRecordedAndSurviveDelete(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	env.postJSON("/api/resources", resourcePayload("srv1", nil))
	rows, _ := store.ListResources("", "", "", "", "all", "")
	id := rows[0].ID

	env.putJSON("/api/resources/"+itoa(id), resourcePayload("srv1", map[string]any{"owner": "李四"}))
	logs, _ := store.ListLogs(id)
	var update *domain.Log
	for i := range logs {
		if logs[i].Action == "update" {
			update = &logs[i]
		}
	}
	if update == nil {
		t.Fatal("missing update log")
	}
	change, _ := update.Changes["owner"].(map[string]any)
	if change["from"] != "张三" || change["to"] != "李四" {
		t.Fatalf("unexpected change: %+v", change)
	}

	env.del("/api/resources/" + itoa(id))
	if resource, _ := store.GetResource(id); resource != nil {
		t.Fatal("resource not deleted")
	}
	logs, _ = store.ListLogs(id)
	count := 0
	for _, log := range logs {
		if log.Action == "delete" {
			count++
		}
	}
	if count != 1 || len(logs) < 3 {
		t.Fatalf("delete log wrong: %+v", logs)
	}
	resp, _ := env.get("/api/resources/" + itoa(id))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

func TestOpsCannotManageUsers(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("ops", "opspw")
	resp, _ := env.get("/api/users")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
}

func TestAdminCanCreateUser(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	resp, _ := env.postJSON("/api/users", map[string]any{"username": "alice", "password": "Str0ng!Pass1", "role": "ops"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create user status = %d", resp.StatusCode)
	}
	user, err := store.GetUser("alice")
	if err != nil || user == nil || user.Role != "ops" {
		t.Fatalf("user not created: %+v %v", user, err)
	}
}

func TestRequesterCannotModifyResources(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	if resp, _ := env.get("/api/resources"); resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d", resp.StatusCode)
	}
	resp, _ := env.postJSON("/api/resources", resourcePayload("x", nil))
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("create status = %d, want 403", resp.StatusCode)
	}
}

func TestApplicationSubmitAndValidation(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	resp, body := env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("submit failed: %d %s", resp.StatusCode, body)
	}
	tickets, _ := store.ListTickets("", "", "")
	if len(tickets) != 1 || tickets[0].Requester != "req" || tickets[0].Status != "待审批" {
		t.Fatalf("unexpected ticket: %+v", tickets)
	}

	resp, body = env.postJSON("/api/tickets", map[string]any{"type": "申请", "resource_type": "云主机"})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "缺少用途") {
		t.Fatalf("validation failed: %d %s", resp.StatusCode, body)
	}
	if tickets, _ := store.ListTickets("", "", ""); len(tickets) != 1 {
		t.Fatalf("unexpected tickets: %d", len(tickets))
	}
}

func TestRequesterOnlySeesOwnTickets(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	env.mustLogin("req2", "req2pw")
	env.postJSON("/api/tickets", ticketPayload("数据库", "另一个任务"))
	env.mustLogin("req", "reqpw")
	_, body := env.get("/api/tickets")
	if !strings.Contains(body, "云主机") || strings.Contains(body, "数据库") {
		t.Fatalf("ticket visibility wrong: %s", body)
	}
}

func TestNonAdminCannotApprove(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.mustLogin("ops", "opspw")
	resp, _ := env.postJSON("/api/tickets/"+itoa(id)+"/approve", map[string]any{})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
}

func TestApproveStartFulfillFlow(t *testing.T) {
	env := newTestEnv(t)
	resourceID := env.makeResource("idle-1", "空闲")

	env.mustLogin("req", "reqpw")
	env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	id := onlyTicketID(t)

	env.mustLogin("admin", "adminpw")
	if resp, _ := env.postJSON("/api/tickets/"+itoa(id)+"/approve", map[string]any{}); resp.StatusCode != http.StatusOK {
		t.Fatalf("approve status = %d", resp.StatusCode)
	}
	if ticket, _ := store.GetTicket(id); ticket.Status != "待处理" {
		t.Fatalf("status = %s", ticket.Status)
	}

	env.mustLogin("ops", "opspw")
	if resp, _ := env.postJSON("/api/tickets/"+itoa(id)+"/start", map[string]any{}); resp.StatusCode != http.StatusOK {
		t.Fatalf("start status = %d", resp.StatusCode)
	}
	if ticket, _ := store.GetTicket(id); ticket.Status != "处理中" {
		t.Fatalf("status = %s", ticket.Status)
	}
	if resp, _ := env.postJSON("/api/tickets/"+itoa(id)+"/fulfill", map[string]any{"resource_id": resourceID}); resp.StatusCode != http.StatusOK {
		t.Fatalf("fulfill status = %d", resp.StatusCode)
	}
	ticket, _ := store.GetTicket(id)
	if ticket.Status != "已完成" || !ticket.ResourceID.Valid || ticket.ResourceID.Int64 != resourceID {
		t.Fatalf("unexpected ticket: %+v", ticket)
	}
	if resource, _ := store.GetResource(resourceID); resource.Status != "在用" {
		t.Fatalf("resource status = %s", resource.Status)
	}
	logs, _ := store.ListTicketLogs(id)
	actions := map[string]bool{}
	for _, log := range logs {
		actions[log.Action] = true
	}
	for _, action := range []string{"create", "approve", "start", "fulfill"} {
		if !actions[action] {
			t.Fatalf("missing log %s: %+v", action, actions)
		}
	}
}

func TestFulfillRejectsNonIdleResource(t *testing.T) {
	env := newTestEnv(t)
	resourceID := env.makeResource("busy-1", "在用")

	env.mustLogin("req", "reqpw")
	env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.mustLogin("admin", "adminpw")
	env.postJSON("/api/tickets/"+itoa(id)+"/approve", map[string]any{})
	env.mustLogin("ops", "opspw")
	env.postJSON("/api/tickets/"+itoa(id)+"/start", map[string]any{})

	resp, body := env.postJSON("/api/tickets/"+itoa(id)+"/fulfill", map[string]any{"resource_id": resourceID})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "只能分配空闲资源") {
		t.Fatalf("expected rejection: %d %s", resp.StatusCode, body)
	}
	if ticket, _ := store.GetTicket(id); ticket.Status != "处理中" {
		t.Fatalf("status = %s", ticket.Status)
	}
	if resource, _ := store.GetResource(resourceID); resource.Status != "在用" {
		t.Fatalf("resource status = %s", resource.Status)
	}
}

func TestFulfillRejectsInvalidResourceID(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.mustLogin("admin", "adminpw")
	env.postJSON("/api/tickets/"+itoa(id)+"/approve", map[string]any{})
	env.mustLogin("ops", "opspw")
	env.postJSON("/api/tickets/"+itoa(id)+"/start", map[string]any{})

	resp, body := env.postJSON("/api/tickets/"+itoa(id)+"/fulfill", map[string]any{"resource_id": "abc"})
	if resp.StatusCode != http.StatusBadRequest || (!strings.Contains(body, "无效资源ID") && !strings.Contains(body, "请求格式错误") && !strings.Contains(body, "资源不存在") && !strings.Contains(body, "请选择空闲资源")) {
		t.Fatalf("expected invalid id error: %d %s", resp.StatusCode, body)
	}
	if ticket, _ := store.GetTicket(id); ticket.Status != "处理中" {
		t.Fatalf("status = %s", ticket.Status)
	}
}

func TestReleaseTicketFlow(t *testing.T) {
	env := newTestEnv(t)
	resourceID := env.makeResource("used-1", "在用")

	env.mustLogin("req", "reqpw")
	resp, body := env.postJSON("/api/resources/"+itoa(resourceID)+"/release", map[string]any{})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("release status = %d %s", resp.StatusCode, body)
	}
	id := onlyTicketID(t)
	ticket, _ := store.GetTicket(id)
	if ticket.Type != "回收" || ticket.Status != "待处理" {
		t.Fatalf("unexpected ticket: %+v", ticket)
	}

	env.mustLogin("ops", "opspw")
	env.postJSON("/api/tickets/"+itoa(id)+"/start", map[string]any{})
	env.postJSON("/api/tickets/"+itoa(id)+"/fulfill", map[string]any{})
	if ticket, _ := store.GetTicket(id); ticket.Status != "已完成" {
		t.Fatalf("status = %s", ticket.Status)
	}
	if resource, _ := store.GetResource(resourceID); resource.Status != "空闲" {
		t.Fatalf("resource status = %s", resource.Status)
	}
}

func TestReleaseRejectsIdleResource(t *testing.T) {
	env := newTestEnv(t)
	resourceID := env.makeResource("idle-2", "空闲")
	env.mustLogin("req", "reqpw")
	resp, body := env.postJSON("/api/resources/"+itoa(resourceID)+"/release", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "只有在用资源可回收") {
		t.Fatalf("expected rejection: %d %s", resp.StatusCode, body)
	}
	if tickets, _ := store.ListTickets("", "", ""); len(tickets) != 0 {
		t.Fatalf("unexpected tickets: %d", len(tickets))
	}
}

func TestRequesterCannotCancelOthers(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.mustLogin("req2", "req2pw")
	resp, _ := env.postJSON("/api/tickets/"+itoa(id)+"/cancel", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 400/403", resp.StatusCode)
	}
}

func TestRequesterCanCancelOwn(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("req", "reqpw")
	env.postJSON("/api/tickets", ticketPayload("云主机", "跑测试"))
	id := onlyTicketID(t)
	if resp, _ := env.postJSON("/api/tickets/"+itoa(id)+"/cancel", map[string]any{}); resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel status = %d", resp.StatusCode)
	}
	if ticket, _ := store.GetTicket(id); ticket.Status != "已取消" {
		t.Fatalf("status = %s", ticket.Status)
	}
	logs, _ := store.ListTicketLogs(id)
	found := false
	for _, log := range logs {
		if log.Action == "cancel" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing cancel log")
	}
}

func TestUserRoleMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = conn.Exec(`CREATE TABLE user (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL CHECK (role IN ('admin', 'ops')))`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec("INSERT INTO user (username, password_hash, role) VALUES ('a', 'x', 'admin')"); err != nil {
		t.Fatal(err)
	}
	conn.Close()

	store.DBPath = path
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateUser("r", "secret", "requester"); err != nil {
		t.Fatalf("create requester after migration: %v", err)
	}
	if user, _ := store.GetUser("r"); user == nil || user.Role != "requester" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if user, _ := store.GetUser("a"); user == nil || user.Role != "admin" {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

func TestCSRFMissingTokenRejected(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	req, _ := http.NewRequest(http.MethodPost, env.url("/api/resources"), bytes.NewReader([]byte(`{"name":"x"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := env.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	rows, _ := store.ListResources("", "", "", "", "all", "")
	if len(rows) != 0 {
		t.Fatalf("resource created despite CSRF rejection: %d", len(rows))
	}
}

func TestCSRFWrongTokenRejected(t *testing.T) {
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")
	body, _ := json.Marshal(resourcePayload("bad-token", nil))
	req, _ := http.NewRequest(http.MethodPost, env.url("/api/resources"), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", strings.Repeat("0", 64))
	resp, err := env.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	if rows, _ := store.ListResources("", "", "", "", "all", ""); len(rows) != 0 {
		t.Fatal("resource created despite invalid CSRF token")
	}
}

func TestCSRFTokenIsPerVisitor(t *testing.T) {
	env := newTestEnv(t)
	clientA := newClient(t)
	clientB := newClient(t)
	respA, err := clientA.Get(env.url("/api/me"))
	if err != nil {
		t.Fatal(err)
	}
	respA.Body.Close()
	respB, err := clientB.Get(env.url("/api/me"))
	if err != nil {
		t.Fatal(err)
	}
	respB.Body.Close()
	cookieA := csrfCookieValue(t, respA)
	cookieB := csrfCookieValue(t, respB)
	if cookieA == "" || cookieB == "" {
		t.Fatal("missing csrf cookie")
	}
	if cookieA == cookieB {
		t.Fatal("csrf seed reused across visitors")
	}
	if csrfToken(cookieA) == csrfToken(cookieB) {
		t.Fatal("csrf token derived from seed is identical")
	}
}

func csrfCookieValue(t *testing.T, resp *http.Response) string {
	t.Helper()
	for _, cookie := range resp.Cookies() {
		if cookie.Name == csrfCookie {
			return cookie.Value
		}
	}
	return ""
}
