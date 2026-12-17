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
	id, err := CreateDiagnosisConnection("h1", "ssh", "1.2.3.4", 22, "root", "", "secret-key", 0, nil)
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
	if err := UpdateDiagnosisConnection(id, "h1b", "ssh", "1.2.3.4", 22, "root", "", "", 0, nil); err != nil {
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
	id, err := CreateDiagnosisConnection("k1", "k8s", "", 0, "", "ctx", "kubeconfig", 0, nil)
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

func TestDiagnosisConnectionWithCredential(t *testing.T) {
	setupDiag(t)
	// create release credential
	credID, err := CreateReleaseCredential("ssh-cred", "ssh", "password", "root", 22, "pw123", "{}")
	if err != nil {
		t.Fatal(err)
	}
	id, err := CreateDiagnosisConnection("h1", "ssh", "10.0.0.1", 0, "", "", "", credID, nil)
	if err != nil {
		t.Fatal(err)
	}
	c, err := GetDiagnosisConnection(id)
	if err != nil || c == nil {
		t.Fatalf("c=%+v err=%v", c, err)
	}
	if c.CredentialID != credID || !c.HasSecret {
		t.Fatalf("c=%+v", c)
	}
	host, port, user, secret, _, err := ResolveDiagnosisConnectionAuth(c)
	if err != nil {
		t.Fatal(err)
	}
	if host != "10.0.0.1" || port != 22 || user != "root" || secret != "pw123" {
		t.Fatalf("resolved host=%s port=%d user=%s secret=%q", host, port, user, secret)
	}

	// unsupported type
	badID, err := CreateReleaseCredential("ca", "ssh", "ssh_ca_agent", "root", 22, "", `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = CreateDiagnosisConnection("bad", "ssh", "10.0.0.2", 22, "", "", "", badID, nil)
	if err == nil {
		t.Fatal("expected error")
	}
}
