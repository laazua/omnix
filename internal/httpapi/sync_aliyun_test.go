package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"omnix/internal/cloud"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeProvider struct {
	name  string
	items []cloud.CloudInstance
	err   error
}

func (f fakeProvider) Provider() string { return f.name }
func (f fakeProvider) ListInstances(_ context.Context, _ domain.CloudAccount, _ string) ([]cloud.CloudInstance, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.items, nil
}

func TestMapECSStatusAndConfig(t *testing.T) {
	if got := cloud.MapECSStatus("Running"); got != "在用" {
		t.Fatalf("running=%s", got)
	}
	if got := cloud.MapECSStatus("Stopped"); got != "空闲" {
		t.Fatalf("stopped=%s", got)
	}
	if got := cloud.MapECSStatus("Starting"); got != "维护中" {
		t.Fatalf("starting=%s", got)
	}
}

func TestUpsertSyncedResourcePreservesManualFields(t *testing.T) {
	setupSyncTestDB(t)
	if err := store.CreateUser("admin", "adminpw", "admin"); err != nil {
		t.Fatal(err)
	}
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	accID, err := store.CreateCloudAccount("a1", "aliyun", "AK", "SK", "", []string{"cn-hz"}, true)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = store.CreateResource(map[string]string{
		"name": "vm1", "type": "云主机", "provider": "阿里云", "external_id": "i-1", "cloud_account_id": "1",
		"spec": "old", "ip": "1.1.1.1", "region": "cn-hz", "status": "在用",
		"owner": "张三", "department": "平台", "business_system": "核心", "cost_center": "CC1", "tags": `["prod"]`, "notes": "手工",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	action, err := store.UpsertSyncedResourceForAccount(accID, map[string]string{
		"name": "vm1-new", "type": "云主机", "provider": "阿里云", "external_id": "i-1",
		"spec": "ecs.g7", "ip": "2.2.2.2", "private_ip": "10.0.0.1", "region": "cn-sh", "status": "空闲",
		"owner": "待分配", "department": "未分配",
	}, "cloud-sync")
	if err != nil {
		t.Fatal(err)
	}
	if action != "updated" {
		t.Fatalf("action=%s", action)
	}
	r, err := store.FindResourceByAccountExternal(accID, "i-1")
	if err != nil || r == nil {
		t.Fatalf("r=%v err=%v", r, err)
	}
	if r.Name != "vm1-new" || r.Spec != "ecs.g7" || r.IP != "2.2.2.2" || r.Status != "空闲" {
		t.Fatalf("cloud fields not updated: %+v", r)
	}
	if r.Owner != "张三" || r.Department != "平台" || r.BusinessSystem != "核心" || r.CostCenter != "CC1" || r.Notes != "手工" || r.Tags != `["prod"]` {
		t.Fatalf("manual fields overwritten: %+v", r)
	}

	action2, err := store.UpsertSyncedResourceForAccount(accID, map[string]string{
		"name": "vm2", "type": "云主机", "provider": "阿里云", "external_id": "i-2",
		"spec": "ecs.g6", "region": "cn-hz", "status": "在用",
	}, "cloud-sync")
	if err != nil || action2 != "created" {
		t.Fatalf("action2=%s err=%v", action2, err)
	}
	r2, _ := store.FindResourceByAccountExternal(accID, "i-2")
	if r2 == nil || r2.Owner != "待分配" || r2.Department != "未分配" {
		t.Fatalf("r2=%+v", r2)
	}
}

func TestSyncCloudResourcesSummary(t *testing.T) {
	setupSyncTestDB(t)
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	_, err := store.CreateCloudAccount("a1", "aliyun", "AK", "SK", "", []string{"cn-hangzhou"}, true)
	if err != nil {
		t.Fatal(err)
	}
	reg := cloud.NewProviderRegistry(fakeProvider{name: "aliyun", items: []cloud.CloudInstance{
		{ExternalID: "i-10", Name: "a", Spec: "ecs.g7", PublicIP: "1.1.1.1", PrivateIP: "10.0.0.1", Region: "cn-hangzhou", Status: "在用"},
		{ExternalID: "i-11", Name: "", Spec: "ecs.g6", Region: "cn-hangzhou", Status: "空闲"},
		{ExternalID: "", Name: "bad", Status: "在用"},
	}})
	syncer := cloud.NewSyncerWithRegistry(reg)
	sum, err := syncer.Sync("manual")
	if err != nil {
		t.Fatal(err)
	}
	if sum.Total != 3 || sum.Created != 2 || sum.Failed != 1 {
		t.Fatalf("sum=%+v", sum)
	}
	r, _ := store.FindResourceByProviderExternal("阿里云", "i-11")
	if r == nil || r.Name != "i-11" || r.Status != "空闲" {
		t.Fatalf("r=%+v", r)
	}
}

func newSyncTestEnv(t *testing.T, syncer *cloud.Syncer) *testEnv {
	t.Helper()
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	sessionSecret = "test-secret"
	if err := store.InitDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
	for _, u := range [][3]string{{"admin", "adminpw", "admin"}, {"req", "reqpw", "requester"}} {
		if err := store.CreateUser(u[0], u[1], u[2]); err != nil {
			t.Fatalf("createUser %s: %v", u[0], err)
		}
	}
	server := httptest.NewServer(NewApp(nil, syncer))
	t.Cleanup(server.Close)
	return &testEnv{t: t, server: server, client: newClient(t)}
}

func TestSyncCloudHandler(t *testing.T) {
	env := newSyncTestEnv(t, cloud.NewSyncerWithRegistry(cloud.NewProviderRegistry()))
	env.mustLogin("admin", "adminpw")
	resp, body := env.postJSON("/api/sync/aliyun-ecs", map[string]any{})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "同步完成") {
		t.Fatalf("body=%s", body)
	}

	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	okSyncer := cloud.NewSyncerWithRegistry(cloud.NewProviderRegistry(fakeProvider{name: "aliyun", items: []cloud.CloudInstance{{ExternalID: "i-20", Name: "ok", Region: "cn", Status: "在用"}}}))
	env2 := newSyncTestEnv(t, okSyncer)
	env2.mustLogin("admin", "adminpw")
	_, _ = store.CreateCloudAccount("a1", "aliyun", "AK", "SK", "", []string{"cn-hz"}, true)
	resp2, body2 := env2.postJSON("/api/sync/aliyun-ecs", map[string]any{})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp2.StatusCode, body2)
	}
	if !strings.Contains(body2, "新增 1") {
		t.Fatalf("body=%s", body2)
	}

	env3 := newSyncTestEnv(t, okSyncer)
	env3.mustLogin("req", "reqpw")
	resp3, _ := env3.postJSON("/api/sync/aliyun-ecs", map[string]any{})
	if resp3.StatusCode != http.StatusForbidden {
		t.Fatalf("status=%d", resp3.StatusCode)
	}
}

func TestSyncCloudSelectedAccount(t *testing.T) {
	setupSyncTestDB(t)
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	acc1, err := store.CreateCloudAccount("a1", "aliyun", "AK1", "SK1", "", []string{"cn-hz"}, true)
	if err != nil {
		t.Fatal(err)
	}
	acc2, err := store.CreateCloudAccount("a2", "aliyun", "AK2", "SK2", "", []string{"cn-sh"}, true)
	if err != nil {
		t.Fatal(err)
	}
	reg := cloud.NewProviderRegistry(fakeProvider{name: "aliyun", items: []cloud.CloudInstance{
		{ExternalID: "i-a1", Name: "one", Region: "cn-hz", Status: "在用"},
	}})
	syncer := cloud.NewSyncerWithRegistry(reg)

	sum, err := syncer.SyncAccount("manual", acc1)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Created != 1 {
		t.Fatalf("sum=%+v", sum)
	}
	if r, _ := store.FindResourceByAccountExternal(acc1, "i-a1"); r == nil {
		t.Fatal("acc1 resource missing")
	}
	// acc2 不应被同步出记录（同一 fake provider 会返回同一条实例，但我们只同步 acc1）
	if r, _ := store.FindResourceByAccountExternal(acc2, "i-a1"); r != nil {
		t.Fatalf("acc2 should not be synced: %+v", r)
	}

	_, err = syncer.SyncAccount("manual", 99999)
	if err == nil || !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("err=%v", err)
	}

	if _, err := store.UpdateCloudAccount(acc2, "a2", "aliyun", "AK2", "", "", []string{"cn-sh"}, false); err != nil {
		t.Fatal(err)
	}
	_, err = syncer.SyncAccount("manual", acc2)
	if err == nil || !strings.Contains(err.Error(), "停用") {
		t.Fatalf("err=%v", err)
	}
}

func TestSyncCloudHandlerSelectedAccount(t *testing.T) {
	env := newSyncTestEnv(t, cloud.NewSyncerWithRegistry(cloud.NewProviderRegistry(fakeProvider{name: "aliyun", items: []cloud.CloudInstance{{ExternalID: "i-sel", Name: "sel", Region: "cn", Status: "在用"}}})))
	env.mustLogin("admin", "adminpw")
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	accID, err := store.CreateCloudAccount("a1", "aliyun", "AK", "SK", "", []string{"cn-hz"}, true)
	if err != nil {
		t.Fatal(err)
	}
	resp, body := env.postJSON("/api/sync/aliyun-ecs", map[string]any{"cloud_account_id": accID})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(body, "新增 1") {
		t.Fatalf("body=%s", body)
	}

	resp2, body2 := env.postJSON("/api/sync/aliyun-ecs", map[string]any{"cloud_account_id": 99999})
	if resp2.StatusCode != http.StatusBadRequest || !strings.Contains(body2, "不存在") {
		t.Fatalf("status=%d body=%s", resp2.StatusCode, body2)
	}
}
