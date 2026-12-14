package cloud

import (
	"context"
	"net/http"
	"net/http/httptest"
	"omnix/internal/domain"
	"testing"
)

func TestListInstancesFromEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mock/aliyun/instances" || r.URL.Query().Get("region") != "cn-hz" {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"external_id":"i-1","name":"n1","spec":"2c4g","public_ip":"1.1.1.1","private_ip":"10.0.0.1","region":"cn-hz","status":"在用"}]}`))
	}))
	defer srv.Close()

	items, err := (AliyunProvider{}).ListInstances(context.Background(), domain.CloudAccount{Endpoint: srv.URL}, "cn-hz")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ExternalID != "i-1" || items[0].Status != "在用" {
		t.Fatalf("items=%+v", items)
	}
}
