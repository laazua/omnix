package httpapi

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestLoadActionsValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "actions.json")
	os.WriteFile(path, []byte(`{"actions":[
		{"id":"a1","name":"打开控制台","resource_type":"云主机","provider":"阿里云","connector":"deeplink","url_template":"https://ecs.console.aliyun.com/{external_id}?region={region}"}
	]}`), 0o600)
	actions, err := LoadActions(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 1 || actions[0].ID != "a1" {
		t.Fatalf("unexpected actions: %+v", actions)
	}
}

func TestLoadActionsMissingFile(t *testing.T) {
	actions, err := LoadActions("/tmp/no-such-actions.json")
	if err != nil {
		t.Fatal(err)
	}
	if actions != nil {
		t.Fatalf("expected nil, got %+v", actions)
	}
}

func TestLoadActionsInvalid(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	cases := []struct {
		name string
		json string
		want string
	}{
		{"bad scheme", `{"actions":[{"id":"a","name":"n","resource_type":"云主机","connector":"deeplink","url_template":"javascript:alert(1)"}]}`, "协议不允许"},
		{"unknown placeholder", `{"actions":[{"id":"a","name":"n","resource_type":"云主机","connector":"deeplink","url_template":"https://203.0.113.10/{foo}"}]}`, "未知占位符"},
		{"missing id", `{"actions":[{"id":"","name":"n","resource_type":"云主机","connector":"deeplink","url_template":"https://203.0.113.10/{external_id}"}]}`, "缺少 id"},
		{"bad connector", `{"actions":[{"id":"a","name":"n","resource_type":"云主机","connector":"ftp","url_template":"https://203.0.113.10/{external_id}"}]}`, "不支持的 connector"},
		{"duplicate id", `{"actions":[{"id":"a","name":"n","resource_type":"云主机","connector":"deeplink","url_template":"https://203.0.113.10/1"},{"id":"a","name":"n2","resource_type":"云主机","connector":"deeplink","url_template":"https://203.0.113.10/2"}]}`, "id 重复"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "actions.json")
			os.WriteFile(path, []byte(tc.json), 0o600)
			_, err := LoadActions(path)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want contains %q", err, tc.want)
			}
		})
	}
}

func TestMatchActions(t *testing.T) {
	actions := []Action{
		{ID: "a1", Name: "阿里云ECS", ResourceType: "云主机", Provider: "阿里云", Connector: "deeplink", URLTemplate: "https://203.0.113.10/{external_id}"},
		{ID: "a2", Name: "通用", ResourceType: "云主机", Provider: "", Connector: "deeplink", URLTemplate: "https://203.0.113.11/{external_id}"},
		{ID: "a3", Name: "DNS", ResourceType: "域名", Provider: "阿里云", Connector: "deeplink", URLTemplate: "https://203.0.113.12/{external_id}"},
	}
	r := domain.Resource{Type: "云主机", Provider: "阿里云", ExternalID: "i-1"}
	got := matchActions(actions, r)
	if len(got) != 2 || got[0].ID != "a1" || got[1].ID != "a2" {
		t.Fatalf("unexpected: %+v", got)
	}
	none := matchActions(actions, domain.Resource{Type: "云主机", Provider: "腾讯云", ExternalID: "i-2"})
	if len(none) != 1 || none[0].ID != "a2" {
		t.Fatalf("unexpected: %+v", none)
	}
}

func TestRenderActionURL(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	a := Action{ID: "a1", Name: "n", ResourceType: "云主机", Connector: "deeplink", URLTemplate: "https://203.0.113.10/{external_id}?region={region}"}
	url, err := renderActionURL(a, domain.Resource{ExternalID: "i-123", Region: "cn-hangzhou"})
	if err != nil {
		t.Fatal(err)
	}
	want := "https://203.0.113.10/i-123?region=cn-hangzhou"
	if url != want {
		t.Fatalf("got %q want %q", url, want)
	}

	_, err = renderActionURL(a, domain.Resource{ExternalID: "", Region: "cn-hangzhou"})
	if err == nil || !strings.Contains(err.Error(), "external_id") {
		t.Fatalf("err=%v", err)
	}
}

func TestActionLogWriteAndList(t *testing.T) {
	_ = newTestEnv(t)
	id := makeResourceDirect(t, "r1")
	if err := store.AddActionLog(id, "alice", "a1", "打开控制台", "阿里云", "deeplink", "https://203.0.113.10/1", "success", ""); err != nil {
		t.Fatal(err)
	}
	if err := store.AddActionLog(id, "alice", "a1", "打开控制台", "阿里云", "deeplink", "", "failed", "缺少字段: external_id"); err != nil {
		t.Fatal(err)
	}
	logs, err := store.ListActionLogs(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 {
		t.Fatalf("len=%d", len(logs))
	}
	if logs[0].Status != "failed" || logs[0].Reason == "" || logs[0].Actor != "alice" {
		t.Fatalf("unexpected: %+v", logs[0])
	}
	if logs[1].Status != "success" || logs[1].TargetURL != "https://203.0.113.10/1" || logs[1].ActionID != "a1" {
		t.Fatalf("unexpected: %+v", logs[1])
	}
}

func makeResourceDirect(t *testing.T, name string) int64 {
	t.Helper()
	id, _, err := store.CreateResource(map[string]string{
		"name": name, "type": "云主机", "status": "在用", "owner": "o", "department": "d",
		"provider": "阿里云", "external_id": "i-1", "region": "cn-hangzhou",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestResourceActionSuccess(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	env := newTestEnvWithActions(t, []Action{
		{ID: "ecs", Name: "打开ECS", ResourceType: "云主机", Provider: "阿里云", Connector: "deeplink",
			URLTemplate: "https://203.0.113.10/{external_id}?region={region}"},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm1", "在用", "阿里云", "i-123", "cn-hz")

	resp, body := env.postJSON("/api/resources/"+itoa(rid)+"/actions/ecs", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "https://203.0.113.10/i-123?region=cn-hz") {
		t.Fatalf("body=%s", body)
	}
	logs, err := store.ListActionLogs(rid)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Status != "success" || logs[0].Actor != "admin" || logs[0].ActionName != "打开ECS" {
		t.Fatalf("logs=%+v", logs)
	}
}

func TestResourceActionMissingField(t *testing.T) {
	env := newTestEnvWithActions(t, []Action{
		{ID: "ecs", Name: "打开ECS", ResourceType: "云主机", Provider: "", Connector: "deeplink",
			URLTemplate: "https://203.0.113.10/{external_id}"},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm2", "在用", "阿里云", "", "") // no external_id

	resp, body := env.postJSON("/api/resources/"+itoa(rid)+"/actions/ecs", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "external_id") {
		t.Fatalf("body=%s", body)
	}
	logs, _ := store.ListActionLogs(rid)
	if len(logs) != 1 || logs[0].Status != "failed" || !strings.Contains(logs[0].Reason, "external_id") {
		t.Fatalf("logs=%+v", logs)
	}
}

func TestResourceActionIllegalTarget(t *testing.T) {
	// 非法 scheme 无法通过 loadActions 校验，这里直接构造坏 action 验证 handler 防线。
	env := newTestEnvWithActions(t, []Action{
		{ID: "bad", Name: "坏链接", ResourceType: "云主机", Provider: "", Connector: "deeplink",
			URLTemplate: "javascript:alert(1)"},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm3", "在用", "阿里云", "i-1", "cn")

	resp, body := env.postJSON("/api/resources/"+itoa(rid)+"/actions/bad", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if strings.Contains(body, "javascript:") || !strings.Contains(body, "协议") {
		t.Fatalf("body=%s", body)
	}
	logs, _ := store.ListActionLogs(rid)
	if len(logs) != 1 || logs[0].Status != "failed" || !strings.Contains(logs[0].Reason, "协议") {
		t.Fatalf("logs=%+v", logs)
	}
}

func TestResourceActionUnauthenticated(t *testing.T) {
	env := newTestEnvWithActions(t, []Action{
		{ID: "ecs", Name: "打开ECS", ResourceType: "云主机", Provider: "", Connector: "deeplink",
			URLTemplate: "https://203.0.113.10/{external_id}"},
	})
	rid := env.makeResourceWithProvider("vm4", "在用", "阿里云", "i-1", "cn")
	// 未登录调用 API -> 401
	client := newClient(t)
	req, _ := http.NewRequest(http.MethodPost, env.url("/api/resources/"+itoa(rid)+"/actions/ecs"), strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	logs, _ := store.ListActionLogs(rid)
	if len(logs) != 0 {
		t.Fatalf("expected no audit, got %+v", logs)
	}
}

func newTestEnvWithActions(t *testing.T, actions []Action) *testEnv {
	t.Helper()
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := store.InitDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
	for _, u := range [][3]string{
		{"admin", "adminpw", "admin"},
		{"ops", "opspw", "ops"},
		{"req", "reqpw", "requester"},
	} {
		if err := store.CreateUser(u[0], u[1], u[2]); err != nil {
			t.Fatalf("createUser %s: %v", u[0], err)
		}
	}
	server := httptest.NewServer(NewApp(actions, nil))
	t.Cleanup(server.Close)
	return &testEnv{t: t, server: server, client: newClient(t)}
}

func (e *testEnv) makeResourceWithProvider(name, status, provider, externalID, region string) int64 {
	e.t.Helper()
	id, _, err := store.CreateResource(map[string]string{
		"name": name, "type": "云主机", "status": status, "owner": "张三",
		"department": "基础设施", "provider": provider, "external_id": externalID, "region": region,
	}, "admin")
	if err != nil {
		e.t.Fatalf("createResource: %v", err)
	}
	return id
}

func (e *testEnv) postNoRedirect(path string, values url.Values) (*http.Response, string) {
	e.t.Helper()
	values.Set("csrf_token", e.token())
	client := &http.Client{Jar: e.client.Jar, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.PostForm(e.url(path), values)
	if err != nil {
		e.t.Fatalf("POST %s: %v", path, err)
	}
	return resp, readBody(e.t, resp)
}

func extractCSRF(body string) string {
	m := regexp.MustCompile(`name="csrf_token" value="([^"]+)"`).FindStringSubmatch(body)
	if m == nil {
		return ""
	}
	return m[1]
}

func envGet(client *http.Client, url string) (*http.Response, string) {
	resp, err := client.Get(url)
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(b)
}

func doPostNoRedirect(client *http.Client, target string, values url.Values) (*http.Response, string) {
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.PostForm(target, values)
	if err != nil {
		panic(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	return resp, string(b)
}

var _ = cookiejar.New

func TestResourceDetailShowsActionLogs(t *testing.T) {
	env := newTestEnvWithActions(t, []Action{
		{ID: "ecs", Name: "打开ECS", ResourceType: "云主机", Provider: "", Connector: "deeplink",
			URLTemplate: "https://203.0.113.10/{external_id}"},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm-log", "在用", "阿里云", "i-1", "cn")

	// 无记录
	_, body := env.get("/api/resources/" + itoa(rid))
	if !strings.Contains(body, `"actionLogs":[]`) && !strings.Contains(body, `"actionLogs":null`) {
		t.Fatalf("missing empty state: %s", body)
	}

	// 有记录（成功 + 失败）
	if err := store.AddActionLog(rid, "admin", "ecs", "打开ECS", "阿里云", "deeplink", "https://203.0.113.10/i-1", "success", ""); err != nil {
		t.Fatal(err)
	}
	if err := store.AddActionLog(rid, "admin", "ecs", "打开ECS", "阿里云", "deeplink", "", "failed", "缺少字段: external_id"); err != nil {
		t.Fatal(err)
	}
	_, body = env.get("/api/resources/" + itoa(rid))
	for _, want := range []string{"打开ECS", "success", "failed", "https://203.0.113.10/i-1", "缺少字段: external_id"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in body: %s", want, body)
		}
	}
}

func TestLoadActionsWebhook(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	dir := t.TempDir()
	path := filepath.Join(dir, "actions.json")
	os.WriteFile(path, []byte(`{"actions":[
		{"id":"w1","name":"触发部署","resource_type":"云主机","provider":"","connector":"webhook","method":"POST","url_template":"https://203.0.113.10/hook","headers":{"X-Token":"t"},"body_template":"{\"name\":\"{name}\"}"},
		{"id":"d1","name":"打开控制台","resource_type":"云主机","provider":"","connector":"deeplink","url_template":"https://203.0.113.10/{external_id}"}
	]}`), 0o600)
	actions, err := LoadActions(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(actions) != 2 || actions[0].Connector != "webhook" || actions[1].Connector != "deeplink" {
		t.Fatalf("unexpected: %+v", actions)
	}
}

func TestLoadActionsWebhookInvalid(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	cases := []struct{ name, json, want string }{
		{"bad method", `{"actions":[{"id":"w","name":"n","resource_type":"云主机","connector":"webhook","method":"FTP","url_template":"https://203.0.113.10/hook"}]}`, "不支持的 method"},
		{"bad url", `{"actions":[{"id":"w","name":"n","resource_type":"云主机","connector":"webhook","url_template":"ftp://x/hook"}]}`, "协议不允许"},
		{"unknown placeholder", `{"actions":[{"id":"w","name":"n","resource_type":"云主机","connector":"webhook","url_template":"https://203.0.113.10/hook","body_template":"{nope}"}]}`, "未知占位符"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "actions.json")
			os.WriteFile(path, []byte(tc.json), 0o600)
			_, err := LoadActions(path)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want %q", err, tc.want)
			}
		})
	}
}

func TestRenderWebhook(t *testing.T) {
	a := Action{ID: "w1", Name: "n", ResourceType: "云主机", Connector: "webhook", Method: "post", URLTemplate: "https://203.0.113.10/hook/{id}", Headers: map[string]string{"X-Name": "{name}"}, BodyTemplate: "{\"res\":\"{name}\"}"}
	method, target, headers, body, err := renderWebhook(a, domain.Resource{ID: 7, Name: "vm1"})
	if err != nil {
		t.Fatal(err)
	}
	if method != "POST" || target != "https://203.0.113.10/hook/7" || headers["X-Name"] != "vm1" || body != "{\"res\":\"vm1\"}" {
		t.Fatalf("got method=%s target=%s headers=%v body=%s", method, target, headers, body)
	}

	_, _, _, _, err = renderWebhook(Action{ID: "w2", Name: "n", ResourceType: "云主机", Connector: "webhook", URLTemplate: "https://ci.example.com/{external_id}"}, domain.Resource{Name: "vm1"})
	if err == nil || !strings.Contains(err.Error(), "external_id") {
		t.Fatalf("err=%v", err)
	}
}

func TestExecuteWebhook(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	// success
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || r.Header.Get("X-Token") != "sek" || string(b) != `{"name":"vm1"}` {
			w.WriteHeader(400)
			w.Write([]byte("bad"))
			return
		}
		w.WriteHeader(201)
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	a := Action{ID: "w1", Name: "n", ResourceType: "云主机", Connector: "webhook", Method: "POST",
		URLTemplate: srv.URL + "/hook/{id}", Headers: map[string]string{"X-Token": "sek"}, BodyTemplate: `{"name":"{name}"}`}
	target, ok, summary := executeWebhook(a, domain.Resource{ID: 9, Name: "vm1"})
	if !ok || target != srv.URL+"/hook/9" || !strings.Contains(summary, "HTTP 201") || !strings.Contains(summary, "ok") {
		t.Fatalf("ok=%v target=%q summary=%q", ok, target, summary)
	}

	// non-2xx
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte("boom"))
	}))
	defer bad.Close()
	_, ok2, summary2 := executeWebhook(Action{ID: "w2", Name: "n", ResourceType: "云主机", Connector: "webhook", URLTemplate: bad.URL + "/x"}, domain.Resource{})
	if ok2 || !strings.Contains(summary2, "HTTP 500") || !strings.Contains(summary2, "boom") {
		t.Fatalf("ok=%v summary=%q", ok2, summary2)
	}

	// request failure
	_, ok3, summary3 := executeWebhook(Action{ID: "w3", Name: "n", ResourceType: "云主机", Connector: "webhook", URLTemplate: "http://127.0.0.1:1/x"}, domain.Resource{})
	if ok3 || summary3 == "" {
		t.Fatalf("ok=%v summary=%q", ok3, summary3)
	}
}

func TestWebhookActionSuccess(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer hook.Close()

	env := newTestEnvWithActions(t, []Action{
		{ID: "deploy", Name: "触发部署", ResourceType: "云主机", Provider: "", Connector: "webhook",
			Method: "POST", URLTemplate: hook.URL + "/deploy/{name}", BodyTemplate: `{"name":"{name}"}`},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm1", "在用", "阿里云", "i-1", "cn")

	resp, body := env.postJSON("/api/resources/"+itoa(rid)+"/actions/deploy", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "触发部署") || !strings.Contains(body, "已触发") {
		t.Fatalf("body=%s", body)
	}
	var logs []domain.ActionLog
	for i := 0; i < 20; i++ {
		logs, _ = store.ListActionLogs(rid)
		if len(logs) == 1 && logs[0].Status != "running" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(logs) != 1 || logs[0].Status != "success" || logs[0].Connector != "webhook" {
		t.Fatalf("logs=%+v", logs)
	}
	if !strings.Contains(logs[0].Reason, "HTTP 200") {
		t.Fatalf("reason=%s", logs[0].Reason)
	}
}

func TestWebhookActionFailure(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte("boom"))
	}))
	defer hook.Close()

	env := newTestEnvWithActions(t, []Action{
		{ID: "deploy", Name: "触发部署", ResourceType: "云主机", Provider: "", Connector: "webhook",
			URLTemplate: hook.URL + "/deploy"},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm2", "在用", "阿里云", "i-2", "cn")

	resp, body := env.postJSON("/api/resources/"+itoa(rid)+"/actions/deploy", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	if !strings.Contains(body, "已触发") {
		t.Fatalf("body=%s", body)
	}
	var logs []domain.ActionLog
	for i := 0; i < 20; i++ {
		logs, _ = store.ListActionLogs(rid)
		if len(logs) == 1 && logs[0].Status != "running" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(logs) != 1 || logs[0].Status != "failed" {
		t.Fatalf("logs=%+v", logs)
	}
	if !strings.Contains(logs[0].Reason, "HTTP 500") || !strings.Contains(logs[0].Reason, "boom") {
		t.Fatalf("reason=%s", logs[0].Reason)
	}
}

func TestWebhookActionIllegalTarget(t *testing.T) {
	env := newTestEnvWithActions(t, []Action{
		{ID: "bad", Name: "坏Webhook", ResourceType: "云主机", Provider: "", Connector: "webhook",
			URLTemplate: "ftp://bad/hook"},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm3", "在用", "阿里云", "i-3", "cn")

	resp, body := env.postJSON("/api/resources/"+itoa(rid)+"/actions/bad", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	if !strings.Contains(body, "协议不允许") {
		t.Fatalf("body=%s", body)
	}
	logs, _ := store.ListActionLogs(rid)
	if len(logs) != 1 || logs[0].Status != "failed" {
		t.Fatalf("logs=%+v", logs)
	}
}

func TestWebhookActionUnauthenticated(t *testing.T) {
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	}))
	defer hook.Close()
	env := newTestEnvWithActions(t, []Action{
		{ID: "deploy", Name: "触发部署", ResourceType: "云主机", Provider: "", Connector: "webhook",
			URLTemplate: hook.URL + "/deploy"},
	})
	rid := env.makeResourceWithProvider("vm4", "在用", "阿里云", "i-4", "cn")

	client := newClient(t)
	req, _ := http.NewRequest(http.MethodPost, env.url("/api/resources/"+itoa(rid)+"/actions/deploy"), strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	resp2, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized && resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d", resp2.StatusCode)
	}
	logs, _ := store.ListActionLogs(rid)
	if len(logs) != 0 {
		t.Fatalf("logs=%+v", logs)
	}
}

func TestWebhookCallback(t *testing.T) {
	setupSyncTestDB(t)
	id, token, err := store.InsertActionLog(1, "admin", "deploy", "触发部署", "阿里云", "webhook", "http://example.com", "running", "执行中", "tok123")
	if err != nil || id == 0 || token != "tok123" {
		t.Fatalf("id=%d token=%q err=%v", id, token, err)
	}
	// build a server just for routing
	srv := httptest.NewServer(NewApp(nil, nil))
	defer srv.Close()

	// bad token
	resp, err := http.PostForm(srv.URL+"/action-callbacks/"+itoa(id), url.Values{"token": {"bad"}, "status": {"success"}, "reason": {"ok"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d", resp.StatusCode)
	}

	// bad status
	resp2, err := http.PostForm(srv.URL+"/action-callbacks/"+itoa(id), url.Values{"token": {"tok123"}, "status": {"oops"}, "reason": {"x"}})
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d", resp2.StatusCode)
	}

	// ok
	resp3, err := http.PostForm(srv.URL+"/action-callbacks/"+itoa(id), url.Values{"token": {"tok123"}, "status": {"success"}, "reason": {"done"}})
	if err != nil {
		t.Fatal(err)
	}
	resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", resp3.StatusCode)
	}
	logRow, err := store.GetActionLog(id)
	if err != nil || logRow == nil {
		t.Fatalf("row=%v err=%v", logRow, err)
	}
	if logRow.Status != "success" || logRow.Reason != "done" || logRow.UpdatedAt == "" {
		t.Fatalf("row=%+v", logRow)
	}
}

func TestActionCallbackVisibleInDetail(t *testing.T) {
	env := newTestEnvWithActions(t, nil)
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm-cb", "在用", "阿里云", "i-cb", "cn")
	id, _, err := store.InsertActionLog(rid, "admin", "w1", "测试动作", "阿里云", "webhook", "", "running", "执行中", "tok999")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateActionLogStatus(id, "success", "回写完成"); err != nil {
		t.Fatal(err)
	}
	resp, body := env.get("/api/resources/" + itoa(rid))
	resp.Body.Close()
	if !strings.Contains(body, "回写完成") || !strings.Contains(body, "updated_at") {
		t.Fatalf("body=%s", body)
	}
}

func TestValidateTargetURLBlocksInternalTargets(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "")
	bad := []string{
		"http://127.0.0.1:8080/hook",
		"http://169.254.169.254/latest/meta-data",
		"http://10.0.0.5/api",
		"ftp://example.com/x",
	}
	for _, u := range bad {
		if err := validateTargetURL(u); err == nil {
			t.Fatalf("expected reject: %s", u)
		}
	}
	if err := validateTargetURL("https://8.8.8.8/hook"); err != nil {
		t.Fatalf("public ip should pass: %v", err)
	}
}

func TestExecuteWebhookDoesNotFollowRedirect(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("ok"))
	}))
	defer target.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusFound)
	}))
	defer srv.Close()

	a := Action{ID: "a1", Name: "n", ResourceType: "云主机", Connector: "webhook", URLTemplate: srv.URL + "/hook", Method: "POST"}
	_, ok, summary := executeWebhook(a, domain.Resource{Name: "vm1", Type: "云主机", Provider: "阿里云", ExternalID: "i-1", Region: "cn"})
	if ok {
		t.Fatalf("redirect should not be treated as success: %s", summary)
	}
}

func TestResourceActionRejectsInternalTargetAndLogsFailure(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "")
	env := newTestEnvWithActions(t, []Action{
		{ID: "bad", Name: "bad", ResourceType: "云主机", Provider: "", Connector: "webhook", Method: "POST", URLTemplate: "http://127.0.0.1:8080/{external_id}"},
	})
	env.login("admin", "adminpw")
	rid := env.makeResourceWithProvider("vm2", "在用", "阿里云", "i-2", "cn-hz")

	resp, body := env.postJSON("/api/resources/"+itoa(rid)+"/actions/bad", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	logs, err := store.ListActionLogs(rid)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) == 0 || logs[0].Status != "failed" {
		t.Fatalf("logs=%+v", logs)
	}
}
