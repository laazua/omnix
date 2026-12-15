package store

import (
	"encoding/base64"
	"testing"
)

func setupDiag(t *testing.T) {
	t.Helper()
	setupStoreTestDB(t)
	t.Setenv("OMNIX_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
}

func TestDiagnosisConnectionCRUD(t *testing.T) {
	setupDiag(t)
	id, err := CreateDiagnosisConnection("h1", "ssh", "1.2.3.4", 22, "root", "", "secret-key", nil)
	if err != nil {
		t.Fatal(err)
	}
	list, err := ListDiagnosisConnections()
	if err != nil || len(list) != 1 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	if list[0].Name != "h1" || !list[0].HasSecret {
		t.Fatalf("got=%+v", list[0])
	}
	sec, err := GetDiagnosisConnectionSecret(id)
	if err != nil || sec != "secret-key" {
		t.Fatalf("sec=%q err=%v", sec, err)
	}
	if err := UpdateDiagnosisConnection(id, "h1b", "ssh", "1.2.3.4", 22, "root", "", "", nil); err != nil {
		t.Fatal(err)
	}
	c, err := GetDiagnosisConnection(id)
	if err != nil || c == nil || c.Name != "h1b" || !c.HasSecret {
		t.Fatalf("c=%+v err=%v", c, err)
	}
	if err := DeleteDiagnosisConnection(id); err != nil {
		t.Fatal(err)
	}
	list, _ = ListDiagnosisConnections()
	if len(list) != 0 {
		t.Fatalf("len=%d", len(list))
	}
}

func TestDiagnosisModelConfig(t *testing.T) {
	setupDiag(t)
	if err := SaveDiagnosisModelConfig("https://api.example.com/v1", "gpt-test", "k1"); err != nil {
		t.Fatal(err)
	}
	cfg, err := GetDiagnosisModelConfig()
	if err != nil || cfg.BaseURL == "" || !cfg.HasAPIKey {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
	base, model, key, err := GetDiagnosisModelConfigSecret()
	if err != nil || base == "" || model != "gpt-test" || key != "k1" {
		t.Fatalf("base=%q model=%q key=%q err=%v", base, model, key, err)
	}
}

func TestDiagnosisRunLifecycle(t *testing.T) {
	setupDiag(t)
	id, err := CreateDiagnosisConnection("k1", "k8s", "", 0, "", "ctx", "kubeconfig", nil)
	if err != nil {
		t.Fatal(err)
	}
	rid, err := CreateDiagnosisRun(id, nil, "admin", "pod crash")
	if err != nil {
		t.Fatal(err)
	}
	if err := FinishDiagnosisRun(rid, `{"items":[]}`, "ok", "gpt-test", "success", ""); err != nil {
		t.Fatal(err)
	}
	r, err := GetDiagnosisRun(rid)
	if err != nil || r == nil || r.Status != "success" || r.Report != "ok" {
		t.Fatalf("r=%+v err=%v", r, err)
	}
	list, err := ListDiagnosisRuns(10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list=%v err=%v", list, err)
	}
}
