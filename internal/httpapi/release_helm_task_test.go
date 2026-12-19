package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestReleaseTaskHelmCreateAndDetail(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "test-release-key-123456")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	resp, body := env.postJSON("/api/release/credentials", map[string]any{
		"name": "k8s", "type": "kubernetes", "secret": "apiVersion: v1\nkind: Config\n",
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create cred status=%d body=%s", resp.StatusCode, body)
	}
	var credRes map[string]any
	if err := json.Unmarshal([]byte(body), &credRes); err != nil {
		t.Fatal(err)
	}
	credID := int64(credRes["id"].(float64))

	resp, body = env.postJSON("/api/release/tasks", map[string]any{
		"name": "helm-deploy", "type": "helm", "credential_id": credID,
		"config": map[string]any{"release_name": "myapp", "chart": "oci://registry.example.com/charts/app", "chart_version": "1.0.0", "namespace": "prod"},
	})
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("create task status=%d body=%s", resp.StatusCode, body)
	}
	var createRes map[string]any
	if err := json.Unmarshal([]byte(body), &createRes); err != nil {
		t.Fatal(err)
	}
	id := int64(createRes["id"].(float64))

	resp, body = env.get("/api/release/tasks/" + itoa64(id))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("detail status=%d body=%s", resp.StatusCode, body)
	}
	var detail map[string]any
	if err := json.Unmarshal([]byte(body), &detail); err != nil {
		t.Fatal(err)
	}
	if detail["type"] != "helm" {
		t.Fatalf("type=%v", detail["type"])
	}
	cfgStr, _ := detail["config"].(string)
	var cfg map[string]any
	if err := json.Unmarshal([]byte(cfgStr), &cfg); err != nil {
		t.Fatalf("config=%v err=%v", detail["config"], err)
	}
	if cfg["release_name"] != "myapp" || cfg["chart_version"] != "1.0.0" || cfg["namespace"] != "prod" {
		t.Fatalf("config=%v", cfg)
	}
}
