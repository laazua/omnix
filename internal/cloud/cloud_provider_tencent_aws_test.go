package cloud

import (
	"context"
	"os"
	"testing"

	"omnix/internal/store"

	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	cvm "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/cvm/v20170312"
)

func TestTencentStatusMapping(t *testing.T) {
	if MapTencentStatus("RUNNING") != "在用" || MapTencentStatus("STOPPED") != "空闲" || MapTencentStatus("PENDING") != "维护中" {
		t.Fatal("bad mapping")
	}
}

func TestNormalizeTencentInstance(t *testing.T) {
	name := "vm1"
	id := "ins-1"
	typ := "S5.MEDIUM4"
	pub := "1.2.3.4"
	pri := "10.0.0.1"
	st := "RUNNING"
	created := "2026-01-01T00:00:00Z"
	inst := &cvm.Instance{
		InstanceName:       &name,
		InstanceId:         &id,
		InstanceType:       &typ,
		PublicIpAddresses:  []*string{&pub},
		PrivateIpAddresses: []*string{&pri},
		InstanceState:      &st,
		CreatedTime:        &created,
	}
	got := NormalizeTencentInstance(inst, "ap-guangzhou")
	if got.ExternalID != "ins-1" || got.Name != "vm1" || got.PublicIP != "1.2.3.4" || got.PrivateIP != "10.0.0.1" || got.Status != "在用" || got.Region != "ap-guangzhou" {
		t.Fatalf("%+v", got)
	}
	// nil-safe
	_ = NormalizeTencentInstance(nil, "r")
	// empty name fallback
	inst2 := &cvm.Instance{InstanceId: common.StringPtr("ins-2")}
	got2 := NormalizeTencentInstance(inst2, "r")
	if got2.Name != "ins-2" {
		t.Fatalf("%+v", got2)
	}
}

func setupSyncTestDB(t *testing.T) {
	t.Helper()
	store.DBPath = t.TempDir() + "/test.db"
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestTencentProviderUsesInjectedDescribe(t *testing.T) {
	setupSyncTestDB(t)
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	id, err := store.CreateCloudAccount("t1", "tencent", "sid", "skey", "", []string{"ap-guangzhou"}, true)
	if err != nil {
		t.Fatal(err)
	}
	acc, _ := store.GetCloudAccount(id)
	p := TencentProvider{describe: func(secretID, secretKey, region string) ([]CloudInstance, error) {
		if secretID != "sid" || secretKey != "skey" || region != "ap-guangzhou" {
			t.Fatalf("bad args %s %s %s", secretID, secretKey, region)
		}
		return []CloudInstance{{ExternalID: "ins-1", Name: "n1", Region: region, Status: "在用"}}, nil
	}}
	items, err := p.ListInstances(context.Background(), *acc, "ap-guangzhou")
	if err != nil || len(items) != 1 || items[0].ExternalID != "ins-1" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
}

func TestAWSStatusMapping(t *testing.T) {
	if MapAWSStatus("running") != "在用" || MapAWSStatus("stopped") != "空闲" || MapAWSStatus("pending") != "维护中" {
		t.Fatal("bad mapping")
	}
}

func TestAWSProviderUsesInjectedDescribe(t *testing.T) {
	setupSyncTestDB(t)
	os.Setenv("OMNIX_ENCRYPTION_KEY", "k1")
	defer os.Unsetenv("OMNIX_ENCRYPTION_KEY")
	id, err := store.CreateCloudAccount("a1", "aws", "akid", "secret", "", []string{"us-east-1"}, true)
	if err != nil {
		t.Fatal(err)
	}
	acc, _ := store.GetCloudAccount(id)
	p := AWSProvider{describe: func(ctx context.Context, accessKeyID, secret, region string) ([]CloudInstance, error) {
		if accessKeyID != "akid" || secret != "secret" || region != "us-east-1" {
			t.Fatalf("bad args")
		}
		return []CloudInstance{{ExternalID: "i-1", Name: "n1", Region: region, Status: "在用"}}, nil
	}}
	items, err := p.ListInstances(context.Background(), *acc, "us-east-1")
	if err != nil || len(items) != 1 || items[0].ExternalID != "i-1" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
}

func TestDefaultRegistryHasAllProviders(t *testing.T) {
	reg := DefaultProviderRegistry()
	for _, name := range []string{"aliyun", "tencent", "aws"} {
		if _, err := reg.Get(name); err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
	}
}
