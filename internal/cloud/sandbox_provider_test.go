package cloud

import (
	"context"
	"net/http"
	"net/http/httptest"
	"omnix/internal/domain"
	"testing"
)

func TestSandboxProviderRegistry(t *testing.T) {
	reg := NewSandboxProviderRegistry()
	for _, name := range []string{"aliyun", "tencent", "aws"} {
		p, err := reg.Get(name)
		if err != nil {
			t.Fatalf("get %s: %v", name, err)
		}
		items, err := p.ListInstances(context.Background(), domain.CloudAccount{ID: 7, Provider: name}, "region-1")
		if err != nil {
			t.Fatalf("list %s: %v", name, err)
		}
		if len(items) != 2 {
			t.Fatalf("%s items=%d", name, len(items))
		}
		if items[0].ExternalID == "" || items[0].Region != "region-1" || items[0].Status == "" {
			t.Fatalf("bad item: %+v", items[0])
		}
		if items[0].ExternalID == items[1].ExternalID {
			t.Fatalf("duplicate external id: %+v", items)
		}
	}
}

func TestSandboxProviderUsesEndpointWhenConfigured(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mock/aliyun/instances" || r.URL.Query().Get("region") != "cn-test" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"external_id":"i-user-1","name":"my-vm","spec":"2c4g","public_ip":"1.2.3.4","private_ip":"10.0.0.9","region":"cn-test","status":"在用"}]}`))
	}))
	defer srv.Close()

	items, err := (SandboxProvider{name: "aliyun"}).ListInstances(context.Background(), domain.CloudAccount{ID: 7, Provider: "aliyun", Endpoint: srv.URL}, "cn-test")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ExternalID != "i-user-1" || items[0].Name != "my-vm" {
		t.Fatalf("items=%+v", items)
	}
}

func TestSandboxProviderFallsBackWithoutEndpoint(t *testing.T) {
	t.Setenv("OMNIX_CLOUD_MODE", "sandbox")
	items, err := (SandboxProvider{name: "aliyun"}).ListInstances(context.Background(), domain.CloudAccount{ID: 7, Provider: "aliyun"}, "cn-test")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ExternalID != "ali-7-cn-test-001" {
		t.Fatalf("items=%+v", items)
	}
}
