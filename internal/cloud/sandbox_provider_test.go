package cloud

import (
	"context"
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
