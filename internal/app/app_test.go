package app

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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
	dbPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := initDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
	for _, u := range [][3]string{
		{"admin", "adminpw", "admin"},
		{"ops", "opspw", "ops"},
		{"req", "reqpw", "requester"},
		{"req2", "req2pw", "requester"},
	} {
		if err := createUser(u[0], u[1], u[2]); err != nil {
			t.Fatalf("createUser %s: %v", u[0], err)
		}
	}
	server := httptest.NewServer(newApp(nil, nil))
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

func (e *testEnv) url(path string) string {
	return e.server.URL + path
}

// token 从任一页面取隐藏字段，模拟真实浏览器。
func (e *testEnv) token() string {
	e.t.Helper()
	if e.csrf != "" {
		return e.csrf
	}
	resp, body := e.get("/login")
	resp.Body.Close()
	match := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(body)
	if match == nil {
		e.t.Fatalf("csrf token not found in login page")
	}
	e.csrf = match[1]
	return e.csrf
}

func (e *testEnv) login(username, password string) *http.Response {
	e.t.Helper()
	resp, err := e.client.PostForm(e.url("/login"), url.Values{
		"username":   {username},
		"password":   {password},
		"csrf_token": {e.token()},
	})
	if err != nil {
		e.t.Fatalf("login: %v", err)
	}
	return resp
}

func (e *testEnv) get(path string) (*http.Response, string) {
	e.t.Helper()
	resp, err := e.client.Get(e.url(path))
	if err != nil {
		e.t.Fatalf("GET %s: %v", path, err)
	}
	return resp, readBody(e.t, resp)
}

func (e *testEnv) post(path string, values url.Values) (*http.Response, string) {
	e.t.Helper()
	values.Set("csrf_token", e.token())
	resp, err := e.client.PostForm(e.url(path), values)
	if err != nil {
		e.t.Fatalf("POST %s: %v", path, err)
	}
	return resp, readBody(e.t, resp)
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(b)
}

func (e *testEnv) makeResource(name, status string) int64 {
	e.t.Helper()
	id, err := createResource(map[string]string{
		"name":       name,
		"type":       "物理服务器",
		"status":     status,
		"owner":      "张三",
		"department": "基础设施",
		"spec":       "2C4G",
	}, "admin")
	if err != nil {
		e.t.Fatalf("createResource: %v", err)
	}
	return id
}

func resourceForm(name string, overrides map[string]string) url.Values {
	values := url.Values{
		"name":       {name},
		"type":       {"物理服务器"},
		"status":     {"在用"},
		"owner":      {"张三"},
		"department": {"基础设施"},
		"ip":         {"10.0.0.1"},
		"tags":       {"web;prod"},
	}
	for key, value := range overrides {
		values.Set(key, value)
	}
	return values
}

func ticketForm(resourceType, purpose string) url.Values {
	return url.Values{
		"resource_type": {resourceType},
		"spec":          {"2C4G"},
		"quantity":      {"1"},
		"department":    {"业务"},
		"purpose":       {purpose},
		"due_date":      {"2026-12-31"},
	}
}

func onlyTicketID(t *testing.T) int64 {
	t.Helper()
	tickets, err := listTickets("", "", "")
	if err != nil {
		t.Fatalf("listTickets: %v", err)
	}
	if len(tickets) == 0 {
		t.Fatal("expected a ticket")
	}
	return tickets[0].ID
}

func TestLoginRequiredRedirects(t *testing.T) {
	env := newTestEnv(t)
	client := newClient(t)
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	resp, err := client.Get(env.url("/resources"))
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
}

func TestLoginLogout(t *testing.T) {
	env := newTestEnv(t)
	resp := env.login("admin", "adminpw")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", resp.StatusCode)
	}
	if body := readBody(t, resp); !strings.Contains(body, "资源台账") {
		t.Fatalf("missing dashboard content: %s", body)
	}
	// 直接退出无需登录态
	resp, err := env.client.Get(env.url("/logout"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = env.client.Get(env.url("/resources"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected redirect followed to login page, status = %d", resp.StatusCode)
	}
}

func TestCreateAndDuplicateName(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")
	resp, body := env.post("/resources", resourceForm("srv1", nil))
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "srv1") {
		t.Fatalf("create failed: %d %s", resp.StatusCode, body)
	}
	resp, body = env.post("/resources", resourceForm("srv1", nil))
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "名称已存在") {
		t.Fatalf("duplicate not rejected: %d %s", resp.StatusCode, body)
	}
}

func TestMissingRequiredField(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")
	resp, body := env.post("/resources", url.Values{
		"name": {"x"}, "type": {"物理服务器"}, "status": {"在用"},
	})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "缺少必填字段") {
		t.Fatalf("validation failed: %d %s", resp.StatusCode, body)
	}
	rows, _ := listResources("", "", "", "")
	if len(rows) != 0 {
		t.Fatalf("expected no resources, got %d", len(rows))
	}
}

func TestSearchAndCombinationFilter(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")
	env.post("/resources", resourceForm("web01", map[string]string{
		"type": "云主机", "department": "业务", "owner": "李四",
	}))
	env.post("/resources", resourceForm("db01", map[string]string{
		"type": "数据库", "department": "基础设施", "owner": "王五", "tags": "db",
	}))

	_, body := env.get("/resources?q=web")
	if !strings.Contains(body, "web01") || strings.Contains(body, "db01") {
		t.Fatalf("q filter wrong: %s", body)
	}
	_, body = env.get("/resources?type=" + url.QueryEscape("数据库") +
		"&department=" + url.QueryEscape("基础设施"))
	if !strings.Contains(body, "db01") || strings.Contains(body, "web01") {
		t.Fatalf("combination filter wrong: %s", body)
	}
	_, body = env.get("/resources?q=" + url.QueryEscape("不存在"))
	if !strings.Contains(body, "没有符合条件的资源") {
		t.Fatalf("empty state missing: %s", body)
	}
}

func TestTemplateColumns(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")
	_, body := env.get("/import/template")
	raw := []byte(body)
	if !bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("missing UTF-8 BOM")
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})))
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(records[0], ",") != strings.Join(Columns, ",") {
		t.Fatalf("header = %v", records[0])
	}
}

func uploadCSV(t *testing.T, env *testEnv, content string) (*http.Response, string) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if err := writer.WriteField("csrf_token", env.token()); err != nil {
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
	resp, err := env.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp, readBody(t, resp)
}

func TestImportValidAndAtomic(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")

	resp, body := uploadCSV(t, env, "name,type,provider,external_id,spec,ip,private_ip,region,status,owner,department,business_system,cost_center,tags,notes\nsrv-a,物理服务器,,,,,,,在用,张三,基础设施,,,,web,\n")
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "成功导入 1 条") {
		t.Fatalf("import failed: %d %s", resp.StatusCode, body)
	}

	resp, body = uploadCSV(t, env, "name,type,provider,external_id,spec,ip,private_ip,region,status,owner,department,business_system,cost_center,tags,notes\nsrv-b,物理服务器,,,,,,,在用,张三,基础设施,,,,,\nsrv-a,物理服务器,,,,,,,在用,张三,基础设施,,,,,\n")
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "名称已存在") {
		t.Fatalf("atomic import not rejected: %d %s", resp.StatusCode, body)
	}
	rows, _ := listResources("", "", "", "")
	if len(rows) != 1 || rows[0].Name != "srv-a" {
		t.Fatalf("unexpected resources: %+v", rows)
	}
}

func TestExportFiltered(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")
	env.post("/resources", resourceForm("web01", map[string]string{"type": "云主机"}))
	env.post("/resources", resourceForm("db01", map[string]string{"type": "数据库"}))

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
	env.login("admin", "adminpw")
	env.post("/resources", resourceForm("srv1", nil))
	rows, _ := listResources("", "", "", "")
	id := rows[0].ID

	env.post("/resources/"+itoa(id), resourceForm("srv1", map[string]string{"owner": "李四"}))
	logs, _ := listLogs(id)
	var update *Log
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

	env.post("/resources/"+itoa(id)+"/delete", url.Values{})
	if resource, _ := getResource(id); resource != nil {
		t.Fatal("resource not deleted")
	}
	logs, _ = listLogs(id)
	count := 0
	for _, log := range logs {
		if log.Action == "delete" {
			count++
		}
	}
	if count != 1 || len(logs) < 3 {
		t.Fatalf("delete log wrong: %+v", logs)
	}
	resp, _ := env.get("/resources/" + itoa(id))
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

func TestOpsCannotManageUsers(t *testing.T) {
	env := newTestEnv(t)
	env.login("ops", "opspw")
	resp, _ := env.get("/users")
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
}

func TestAdminCanCreateUser(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")
	resp, _ := env.post("/users", url.Values{
		"username": {"alice"}, "password": {"secret1"}, "role": {"ops"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create user status = %d", resp.StatusCode)
	}
	user, err := getUser("alice")
	if err != nil || user == nil || user.Role != "ops" {
		t.Fatalf("user not created: %+v %v", user, err)
	}
}

func TestRequesterCannotModifyResources(t *testing.T) {
	env := newTestEnv(t)
	env.login("req", "reqpw")
	if resp, _ := env.get("/resources"); resp.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d", resp.StatusCode)
	}
	if resp, _ := env.get("/resources/new"); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("new status = %d, want 403", resp.StatusCode)
	}
	resp, _ := env.post("/resources", url.Values{"name": {"x"}})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("create status = %d, want 403", resp.StatusCode)
	}
}

func TestApplicationSubmitAndValidation(t *testing.T) {
	env := newTestEnv(t)
	env.login("req", "reqpw")
	resp, body := env.post("/tickets", ticketForm("云主机", "跑测试"))
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "待审批") {
		t.Fatalf("submit failed: %d %s", resp.StatusCode, body)
	}
	tickets, _ := listTickets("", "", "")
	if len(tickets) != 1 || tickets[0].Requester != "req" || tickets[0].Status != "待审批" {
		t.Fatalf("unexpected ticket: %+v", tickets)
	}

	resp, body = env.post("/tickets", url.Values{"resource_type": {"云主机"}})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(body, "缺少用途") {
		t.Fatalf("validation failed: %d %s", resp.StatusCode, body)
	}
	if tickets, _ := listTickets("", "", ""); len(tickets) != 1 {
		t.Fatalf("unexpected tickets: %d", len(tickets))
	}
}

func TestRequesterOnlySeesOwnTickets(t *testing.T) {
	env := newTestEnv(t)
	env.login("req", "reqpw")
	env.post("/tickets", ticketForm("云主机", "跑测试"))
	env.login("req2", "req2pw")
	env.post("/tickets", ticketForm("数据库", "另一个任务"))
	env.login("req", "reqpw")
	_, body := env.get("/tickets")
	if !strings.Contains(body, "云主机") || strings.Contains(body, "数据库") {
		t.Fatalf("ticket visibility wrong: %s", body)
	}
}

func TestNonAdminCannotApprove(t *testing.T) {
	env := newTestEnv(t)
	env.login("req", "reqpw")
	env.post("/tickets", ticketForm("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.login("ops", "opspw")
	resp, _ := env.post("/tickets/"+itoa(id)+"/approve", url.Values{})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
}

func TestApproveStartFulfillFlow(t *testing.T) {
	env := newTestEnv(t)
	resourceID := env.makeResource("idle-1", "空闲")

	env.login("req", "reqpw")
	env.post("/tickets", ticketForm("云主机", "跑测试"))
	id := onlyTicketID(t)

	env.login("admin", "adminpw")
	if resp, _ := env.post("/tickets/"+itoa(id)+"/approve", url.Values{}); resp.StatusCode != http.StatusOK {
		t.Fatalf("approve status = %d", resp.StatusCode)
	}
	if ticket, _ := getTicket(id); ticket.Status != "待处理" {
		t.Fatalf("status = %s", ticket.Status)
	}

	env.login("ops", "opspw")
	if resp, _ := env.post("/tickets/"+itoa(id)+"/start", url.Values{}); resp.StatusCode != http.StatusOK {
		t.Fatalf("start status = %d", resp.StatusCode)
	}
	if ticket, _ := getTicket(id); ticket.Status != "处理中" {
		t.Fatalf("status = %s", ticket.Status)
	}
	if resp, _ := env.post("/tickets/"+itoa(id)+"/fulfill", url.Values{
		"resource_id": {itoa(resourceID)},
	}); resp.StatusCode != http.StatusOK {
		t.Fatalf("fulfill status = %d", resp.StatusCode)
	}
	ticket, _ := getTicket(id)
	if ticket.Status != "已完成" || !ticket.ResourceID.Valid || ticket.ResourceID.Int64 != resourceID {
		t.Fatalf("unexpected ticket: %+v", ticket)
	}
	if resource, _ := getResource(resourceID); resource.Status != "在用" {
		t.Fatalf("resource status = %s", resource.Status)
	}
	logs, _ := listTicketLogs(id)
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

	env.login("req", "reqpw")
	env.post("/tickets", ticketForm("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.login("admin", "adminpw")
	env.post("/tickets/"+itoa(id)+"/approve", url.Values{})
	env.login("ops", "opspw")
	env.post("/tickets/"+itoa(id)+"/start", url.Values{})

	resp, body := env.post("/tickets/"+itoa(id)+"/fulfill", url.Values{
		"resource_id": {itoa(resourceID)},
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "只能分配空闲资源") {
		t.Fatalf("expected rejection: %d %s", resp.StatusCode, body)
	}
	if ticket, _ := getTicket(id); ticket.Status != "处理中" {
		t.Fatalf("status = %s", ticket.Status)
	}
	if resource, _ := getResource(resourceID); resource.Status != "在用" {
		t.Fatalf("resource status = %s", resource.Status)
	}
}

func TestFulfillRejectsInvalidResourceID(t *testing.T) {
	env := newTestEnv(t)
	env.login("req", "reqpw")
	env.post("/tickets", ticketForm("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.login("admin", "adminpw")
	env.post("/tickets/"+itoa(id)+"/approve", url.Values{})
	env.login("ops", "opspw")
	env.post("/tickets/"+itoa(id)+"/start", url.Values{})

	resp, body := env.post("/tickets/"+itoa(id)+"/fulfill", url.Values{
		"resource_id": {"abc"},
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "资源编号无效") {
		t.Fatalf("expected invalid id error: %d %s", resp.StatusCode, body)
	}
	if ticket, _ := getTicket(id); ticket.Status != "处理中" {
		t.Fatalf("status = %s", ticket.Status)
	}
}

func TestReleaseTicketFlow(t *testing.T) {
	env := newTestEnv(t)
	resourceID := env.makeResource("used-1", "在用")

	env.login("req", "reqpw")
	if resp, _ := env.post("/resources/"+itoa(resourceID)+"/release", url.Values{}); resp.StatusCode != http.StatusOK {
		t.Fatalf("release status = %d", resp.StatusCode)
	}
	id := onlyTicketID(t)
	ticket, _ := getTicket(id)
	if ticket.Type != "回收" || ticket.Status != "待处理" {
		t.Fatalf("unexpected ticket: %+v", ticket)
	}

	env.login("ops", "opspw")
	env.post("/tickets/"+itoa(id)+"/start", url.Values{})
	env.post("/tickets/"+itoa(id)+"/fulfill", url.Values{})
	if ticket, _ := getTicket(id); ticket.Status != "已完成" {
		t.Fatalf("status = %s", ticket.Status)
	}
	if resource, _ := getResource(resourceID); resource.Status != "空闲" {
		t.Fatalf("resource status = %s", resource.Status)
	}
}

func TestReleaseRejectsIdleResource(t *testing.T) {
	env := newTestEnv(t)
	resourceID := env.makeResource("idle-2", "空闲")
	env.login("req", "reqpw")
	resp, body := env.post("/resources/"+itoa(resourceID)+"/release", url.Values{})
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "只有在用资源可回收") {
		t.Fatalf("expected rejection: %d %s", resp.StatusCode, body)
	}
	if tickets, _ := listTickets("", "", ""); len(tickets) != 0 {
		t.Fatalf("unexpected tickets: %d", len(tickets))
	}
}

func TestRequesterCannotCancelOthers(t *testing.T) {
	env := newTestEnv(t)
	env.login("req", "reqpw")
	env.post("/tickets", ticketForm("云主机", "跑测试"))
	id := onlyTicketID(t)
	env.login("req2", "req2pw")
	resp, _ := env.post("/tickets/"+itoa(id)+"/cancel", url.Values{})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
}

func TestRequesterCanCancelOwn(t *testing.T) {
	env := newTestEnv(t)
	env.login("req", "reqpw")
	env.post("/tickets", ticketForm("云主机", "跑测试"))
	id := onlyTicketID(t)
	if resp, _ := env.post("/tickets/"+itoa(id)+"/cancel", url.Values{}); resp.StatusCode != http.StatusOK {
		t.Fatalf("cancel status = %d", resp.StatusCode)
	}
	if ticket, _ := getTicket(id); ticket.Status != "已取消" {
		t.Fatalf("status = %s", ticket.Status)
	}
	logs, _ := listTicketLogs(id)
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
	if _, err := conn.Exec(
		"INSERT INTO user (username, password_hash, role) VALUES ('a', 'x', 'admin')",
	); err != nil {
		t.Fatal(err)
	}
	conn.Close()

	dbPath = path
	if err := initDB(); err != nil {
		t.Fatal(err)
	}
	if err := createUser("r", "secret", "requester"); err != nil {
		t.Fatalf("create requester after migration: %v", err)
	}
	if user, _ := getUser("r"); user == nil || user.Role != "requester" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if user, _ := getUser("a"); user == nil || user.Role != "admin" {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestCSRFMissingTokenRejected(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")

	resp, err := env.client.PostForm(env.url("/resources"), resourceForm("no-token", nil))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	rows, _ := listResources("", "", "", "")
	if len(rows) != 0 {
		t.Fatalf("resource created despite CSRF rejection: %d", len(rows))
	}
}

func TestCSRFWrongTokenRejected(t *testing.T) {
	env := newTestEnv(t)
	env.login("admin", "adminpw")

	values := resourceForm("bad-token", nil)
	values.Set("csrf_token", strings.Repeat("0", 64))
	resp, err := env.client.PostForm(env.url("/resources"), values)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	if _, body := env.get("/resources"); strings.Contains(body, "bad-token") {
		t.Fatal("resource created despite invalid CSRF token")
	}
}

func TestCSRFTokenIsPerVisitor(t *testing.T) {
	env := newTestEnv(t)
	other := newClient(t)

	respA, _ := env.get("/login")
	respA.Body.Close()
	respB, err := other.Get(env.url("/login"))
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
