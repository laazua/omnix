package app

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

type fakeECSClient struct {
	items []ECSInstance
	err   error
}

func (f fakeECSClient) DescribeInstances(region string) ([]ECSInstance, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.items, nil
}

func setupSyncTestDB(t *testing.T) {
	t.Helper()
	dbPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := initDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
}

func TestMapECSStatusAndConfig(t *testing.T) {
	if got := mapECSStatus("Running"); got != "在用" {
		t.Fatalf("running=%s", got)
	}
	if got := mapECSStatus("Stopped"); got != "空闲" {
		t.Fatalf("stopped=%s", got)
	}
	if got := mapECSStatus("Starting"); got != "维护中" {
		t.Fatalf("starting=%s", got)
	}
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_ID", "")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "")
	t.Setenv("ALIBABA_CLOUD_REGION_ID", "")
	_, err := aliyunConfigFromEnv()
	if err == nil || !strings.Contains(err.Error(), "ALIBABA_CLOUD_ACCESS_KEY_ID") {
		t.Fatalf("err=%v", err)
	}
}

func TestUpsertSyncedResourcePreservesManualFields(t *testing.T) {
	setupSyncTestDB(t)
	if err := createUser("admin", "adminpw", "admin"); err != nil {
		t.Fatal(err)
	}
	_, _, err := createResource(map[string]string{
		"name": "vm1", "type": "云主机", "provider": "阿里云", "external_id": "i-1",
		"spec": "old", "ip": "1.1.1.1", "region": "cn-hz", "status": "在用",
		"owner": "张三", "department": "平台", "business_system": "核心", "cost_center": "CC1", "tags": `["prod"]`, "notes": "手工",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	action, err := upsertSyncedResource(map[string]string{
		"name": "vm1-new", "type": "云主机", "provider": "阿里云", "external_id": "i-1",
		"spec": "ecs.g7", "ip": "2.2.2.2", "private_ip": "10.0.0.1", "region": "cn-sh", "status": "空闲",
		"owner": "待分配", "department": "未分配",
	}, "aliyun-sync")
	if err != nil {
		t.Fatal(err)
	}
	if action != "updated" {
		t.Fatalf("action=%s", action)
	}
	r, err := findResourceByProviderExternal("阿里云", "i-1")
	if err != nil || r == nil {
		t.Fatalf("r=%v err=%v", r, err)
	}
	if r.Name != "vm1-new" || r.Spec != "ecs.g7" || r.IP != "2.2.2.2" || r.Status != "空闲" {
		t.Fatalf("cloud fields not updated: %+v", r)
	}
	if r.Owner != "张三" || r.Department != "平台" || r.BusinessSystem != "核心" || r.CostCenter != "CC1" || r.Notes != "手工" || r.Tags != `["prod"]` {
		t.Fatalf("manual fields overwritten: %+v", r)
	}

	action2, err := upsertSyncedResource(map[string]string{
		"name": "vm2", "type": "云主机", "provider": "阿里云", "external_id": "i-2",
		"spec": "ecs.g6", "region": "cn-hz", "status": "在用",
	}, "aliyun-sync")
	if err != nil || action2 != "created" {
		t.Fatalf("action2=%s err=%v", action2, err)
	}
	r2, _ := findResourceByProviderExternal("阿里云", "i-2")
	if r2 == nil || r2.Owner != "待分配" || r2.Department != "未分配" {
		t.Fatalf("r2=%+v", r2)
	}

	_, _, err = createResource(map[string]string{"name": "taken", "type": "云主机", "status": "在用", "owner": "a", "department": "b"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	// 名称不再全局唯一：同名但 external_id 不同的云资源允许创建
	_, err = upsertSyncedResource(map[string]string{"name": "taken", "type": "云主机", "provider": "阿里云", "external_id": "i-3", "status": "在用"}, "aliyun-sync")
	if err != nil {
		t.Fatalf("unexpected err=%v", err)
	}
}

func TestSyncECSResourcesSummary(t *testing.T) {
	setupSyncTestDB(t)
	client := fakeECSClient{items: []ECSInstance{
		{InstanceID: "i-10", Name: "a", Spec: "ecs.g7", PublicIP: "1.1.1.1", PrivateIP: "10.0.0.1", Region: "cn-hangzhou", Status: "Running"},
		{InstanceID: "i-11", Name: "", Spec: "ecs.g6", Region: "cn-hangzhou", Status: "Stopped"},
		{InstanceID: "", Name: "bad", Status: "Running"},
	}}
	sum, err := syncECSResources(client, "cn-hangzhou")
	if err != nil {
		t.Fatal(err)
	}
	if sum.Total != 3 || sum.Created != 2 || sum.Failed != 1 {
		t.Fatalf("sum=%+v", sum)
	}
	r, _ := findResourceByProviderExternal("阿里云", "i-11")
	if r == nil || r.Name != "i-11" || r.Status != "空闲" {
		t.Fatalf("r=%+v", r)
	}
	sum2, err := syncECSResources(client, "cn-hangzhou")
	if err != nil {
		t.Fatal(err)
	}
	if sum2.Created != 0 || (sum2.Updated+sum2.Created+sum2.Failed) == 0 {
		t.Fatalf("sum2=%+v", sum2)
	}
}

func newSyncTestEnv(t *testing.T, syncer *Syncer) *testEnv {
	t.Helper()
	dbPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := initDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
	for _, u := range [][3]string{{"admin", "adminpw", "admin"}, {"req", "reqpw", "requester"}} {
		if err := createUser(u[0], u[1], u[2]); err != nil {
			t.Fatalf("createUser %s: %v", u[0], err)
		}
	}
	server := httptest.NewServer(newApp(nil, syncer))
	t.Cleanup(server.Close)
	return &testEnv{t: t, server: server, client: newClient(t)}
}

func TestSyncAliyunHandler(t *testing.T) {
	// missing config
	env := newSyncTestEnv(t, &Syncer{cfgErr: fmt.Errorf("缺少阿里云配置: ALIBABA_CLOUD_ACCESS_KEY_ID")})
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/sync/aliyun-ecs", map[string]any{})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "缺少阿里云配置") {
		t.Fatalf("body=%s", body)
	}

	// success
	okSyncer := &Syncer{client: fakeECSClient{items: []ECSInstance{{InstanceID: "i-20", Name: "ok", Region: "cn", Status: "Running"}}}, region: "cn"}
	env2 := newSyncTestEnv(t, okSyncer)
	env2.mustLogin("admin", "adminpw")
	resp2, body2 := env2.postJSON("/api/sync/aliyun-ecs", map[string]any{})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp2.StatusCode, body2)
	}
	if !strings.Contains(body2, "同步完成") || !strings.Contains(body2, "新增 1") {
		t.Fatalf("body=%s", body2)
	}

	// requester forbidden
	env3 := newSyncTestEnv(t, okSyncer)
	env3.mustLogin("req", "reqpw")
	resp3, _ := env3.postJSON("/api/sync/aliyun-ecs", map[string]any{})
	if resp3.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d", resp3.StatusCode)
	}
}

func TestAliyunSyncIntervalZeroDisables(t *testing.T) {
	t.Setenv("OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES", "0")
	if d := aliyunSyncInterval(); d != 0 {
		t.Fatalf("d=%v", d)
	}
	// should not panic / should no-op
	startAliyunSyncScheduler(&Syncer{client: fakeECSClient{}}, 0)
}

func TestSyncerRecordsLastStatus(t *testing.T) {
	setupSyncTestDB(t)
	s := &Syncer{client: fakeECSClient{items: []ECSInstance{{InstanceID: "i-30", Name: "ok", Region: "cn", Status: "Running"}}}, region: "cn"}
	_, ok := s.LastStatus()
	if ok {
		t.Fatalf("expected no status")
	}
	_, err := s.Sync("manual")
	if err != nil {
		t.Fatal(err)
	}
	st, ok := s.LastStatus()
	if !ok || !st.OK || st.Source != "manual" || !strings.Contains(st.Message, "新增 1") || st.At.IsZero() {
		t.Fatalf("st=%+v ok=%v", st, ok)
	}

	// failure
	s2 := &Syncer{client: fakeECSClient{err: fmt.Errorf("boom")}, region: "cn"}
	_, _ = s2.Sync("scheduled")
	st2, ok2 := s2.LastStatus()
	if !ok2 || st2.OK || st2.Source != "scheduled" || !strings.Contains(st2.Message, "boom") {
		t.Fatalf("st2=%+v ok2=%v", st2, ok2)
	}

	// config error
	s3 := &Syncer{cfgErr: fmt.Errorf("缺少阿里云配置: X")}
	_, _ = s3.Sync("manual")
	st3, _ := s3.LastStatus()
	if st3.OK || !strings.Contains(st3.Message, "缺少阿里云配置") {
		t.Fatalf("st3=%+v", st3)
	}
}

func TestResourceListShowsSyncStatus(t *testing.T) {
	// no status
	env := newSyncTestEnv(t, &Syncer{client: fakeECSClient{}, region: "cn"})
	env.mustLogin("admin", "adminpw")
	resp, body := env.get("/api/resources")
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d", resp.StatusCode)
	}
	if !strings.Contains(body, `"hasSyncStatus":false`) {
		t.Fatalf("body=%s", body)
	}

	// with status
	okSyncer := &Syncer{client: fakeECSClient{items: []ECSInstance{{InstanceID: "i-40", Name: "vm", Region: "cn", Status: "Running"}}}, region: "cn"}
	env2 := newSyncTestEnv(t, okSyncer)
	env2.mustLogin("admin", "adminpw")
	resp2, body2 := env2.postJSON("/api/sync/aliyun-ecs", map[string]any{})
	if resp2.StatusCode != 200 {
		t.Fatalf("status=%d body=%s", resp2.StatusCode, body2)
	}
	if !strings.Contains(body2, "同步完成") {
		t.Fatalf("body=%s", body2)
	}
	resp3, body3 := env2.get("/api/resources")
	if resp3.StatusCode != 200 {
		t.Fatalf("status=%d", resp3.StatusCode)
	}
	if !strings.Contains(body3, `"hasSyncStatus":true`) || !strings.Contains(body3, "同步完成") {
		t.Fatalf("body=%s", body3)
	}
}
