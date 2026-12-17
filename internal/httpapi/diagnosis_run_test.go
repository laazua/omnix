package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"omnix/internal/store"
)

func TestDiagnosisRunValidation(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	// missing symptom
	resp, body := env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": 1, "symptom": ""})
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// missing connection
	resp, body = env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": 999, "symptom": "pod crash"})
	if resp.StatusCode != 400 {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
}

func TestDiagnosisRunResourceTargeting(t *testing.T) {
	resetLoginLimiter()
	t.Setenv("OMNIX_ENCRYPTION_KEY", "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	env := newTestEnv(t)
	env.mustLogin("admin", "adminpw")

	var prompt string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		prompt = string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"诊断报告"}}]}`))
	}))
	defer fake.Close()
	if err := store.SaveDiagnosisModelConfig(fake.URL, "m1", "k1"); err != nil {
		t.Fatal(err)
	}

	credID, err := store.CreateReleaseCredential("ssh-cred", "ssh", "private_key", "deploy", 1, "key-secret", "{}")
	if err != nil {
		t.Fatal(err)
	}
	mk := func(name, ip, privateIP string) int64 {
		id, _, err := store.CreateResource(map[string]string{"name": name, "type": "云主机", "status": "在用", "owner": "o", "department": "d", "ip": ip, "private_ip": privateIP}, "admin")
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	r1 := mk("node-a", "127.0.0.1", "")
	r2 := mk("node-b", "", "127.0.0.1")

	// create connection referencing resources, no manual host
	resp, body := env.postJSON("/api/diagnosis/connections", map[string]any{"name": "multi", "type": "ssh", "credential_id": credID, "resource_ids": []int64{r1, r2}})
	if resp.StatusCode != 200 {
		t.Fatalf("create conn status=%d body=%s", resp.StatusCode, body)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}

	// multi resources without target -> rejected before model call
	prompt = ""
	resp, body = env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": created.ID, "symptom": "cpu high"})
	if resp.StatusCode != 400 || !strings.Contains(body, "请选择目标主机") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	if prompt != "" {
		t.Fatalf("model should not be called on validation failure: %s", prompt)
	}

	// target not belonging to connection -> rejected
	resp, body = env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": created.ID, "resource_id": 999999, "symptom": "cpu high"})
	if resp.StatusCode != 400 || !strings.Contains(body, "目标资源不属于该连接") {
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}

	// choose r2 (private ip), fake model receives resource context, no secret
	resp, body = env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": created.ID, "resource_id": r2, "symptom": "cpu high"})
	if resp.StatusCode != 200 {
		t.Fatalf("run status=%d body=%s", resp.StatusCode, body)
	}
	if !strings.Contains(prompt, "目标资源：node-b (127.0.0.1)") {
		t.Fatalf("prompt missing resource context: %s", prompt)
	}
	if strings.Contains(prompt, "key-secret") {
		t.Fatalf("prompt leaked secret: %s", prompt)
	}
	var run struct {
		ID         int64  `json:"id"`
		ResourceID *int64 `json:"resource_id"`
	}
	if err := json.Unmarshal([]byte(body), &run); err != nil {
		t.Fatal(err)
	}
	if run.ResourceID == nil || *run.ResourceID != r2 {
		t.Fatalf("run resource_id=%v body=%s", run.ResourceID, body)
	}

	// single resource auto-selected and recorded
	resp, body = env.postJSON("/api/diagnosis/connections", map[string]any{"name": "single", "type": "ssh", "credential_id": credID, "resource_ids": []int64{r1}})
	if resp.StatusCode != 200 {
		t.Fatalf("create single status=%d body=%s", resp.StatusCode, body)
	}
	created.ID = 0
	if err := json.Unmarshal([]byte(body), &created); err != nil {
		t.Fatal(err)
	}
	prompt = ""
	resp, body = env.postJSON("/api/diagnosis/runs", map[string]any{"connection_id": created.ID, "symptom": "disk full"})
	if resp.StatusCode != 200 {
		t.Fatalf("single run status=%d body=%s", resp.StatusCode, body)
	}
	run.ResourceID = nil
	if err := json.Unmarshal([]byte(body), &run); err != nil || run.ResourceID == nil || *run.ResourceID != r1 {
		t.Fatalf("single run body=%s err=%v", body, err)
	}
	if !strings.Contains(prompt, "目标资源：node-a (127.0.0.1)") {
		t.Fatalf("single prompt missing resource context: %s", prompt)
	}
}
