package store

import (
	"encoding/base64"
	"strings"
	"testing"
)

func setupDiag(t *testing.T) {
	t.Helper()
	setupStoreTestDB(t)
	t.Setenv("OMNIX_ENCRYPTION_KEY", base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
}

func TestDiagnosisConnectionCRUD(t *testing.T) {
	setupDiag(t)
	rid := mustResource(t, "host-1", "1.2.3.4", "", "")
	id, err := CreateDiagnosisConnection("h1", "ssh", "", 0, "", "", "secret-key", 0, []int64{rid})
	if err != nil {
		t.Fatal(err)
	}
	list, err := ListDiagnosisConnections()
	if err != nil || len(list) != 1 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	if list[0].Name != "h1" || !list[0].HasSecret || len(list[0].ResourceIDs) != 1 {
		t.Fatalf("got=%+v", list[0])
	}
	sec, err := GetDiagnosisConnectionSecret(id)
	if err != nil || sec != "secret-key" {
		t.Fatalf("sec=%q err=%v", sec, err)
	}
	if err := UpdateDiagnosisConnection(id, "h1b", "ssh", "", 0, "", "", "", 0, []int64{rid}); err != nil {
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
	r1 := mustResource(t, "h1", "10.0.0.1", "", "")
	id, err := CreateDiagnosisConnection("h1", "ssh", "", 0, "", "", "", credID, []int64{r1})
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
	auth, err := ResolveDiagnosisConnectionAuth(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if auth.Host != "10.0.0.1" || auth.Port != 22 || auth.Username != "root" || auth.Secret != "pw123" {
		t.Fatalf("resolved %+v", auth)
	}

	// ssh_ca_agent is supported; CA meta is carried into resolved auth
	caID, err := CreateReleaseCredential("ca", "ssh", "ssh_ca_agent", "root", 22, "", `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`)
	if err != nil {
		t.Fatal(err)
	}
	r2 := mustResource(t, "h2", "10.0.0.2", "", "")
	caConnID, err := CreateDiagnosisConnection("ca", "ssh", "", 0, "", "", "", caID, []int64{r2})
	if err != nil {
		t.Fatal(err)
	}
	caConn, _ := GetDiagnosisConnection(caConnID)
	caAuth, err := ResolveDiagnosisConnectionAuth(caConn, nil)
	if err != nil || caAuth.AuthType != "ssh_ca_agent" || caAuth.CredentialID != caID || !strings.Contains(caAuth.CredentialMeta, `"ca_mode":"user"`) {
		t.Fatalf("caAuth=%+v err=%v", caAuth, err)
	}
	// ssh_cert is supported at binding level
	certID, err := CreateReleaseCredential("cert", "ssh", "ssh_cert", "root", 22, "key+cert", "{}")
	if err != nil {
		t.Fatal(err)
	}
	r3 := mustResource(t, "h3", "10.0.0.3", "", "")
	if _, err := CreateDiagnosisConnection("cert", "ssh", "", 0, "", "", "", certID, []int64{r3}); err != nil {
		t.Fatal(err)
	}
	// type mismatch is rejected
	k8sID, err := CreateReleaseCredential("k8s", "kubernetes", "", "", 0, "apiVersion: v1", "{}")
	if err != nil {
		t.Fatal(err)
	}
	r4 := mustResource(t, "h4", "10.0.0.4", "", "")
	if _, err := CreateDiagnosisConnection("bad", "ssh", "", 0, "", "", "", k8sID, []int64{r4}); err == nil {
		t.Fatal("expected type mismatch error")
	}
}

func mustResource(t *testing.T, name, ip, privateIP, releasedAt string) int64 {
	t.Helper()
	data := map[string]string{"name": name, "type": "云主机", "status": "在用", "owner": "o", "department": "d", "ip": ip, "private_ip": privateIP}
	id, _, err := CreateResource(data, "admin")
	if err != nil {
		t.Fatalf("create resource err=%v", err)
	}
	if releasedAt != "" {
		if _, _, err := UpdateResource(id, map[string]string{"name": name, "type": "云主机", "status": "已回收", "owner": "o", "department": "d", "ip": ip, "private_ip": privateIP, "released_at": releasedAt}, "admin"); err != nil {
			t.Fatalf("release resource err=%v", err)
		}
	}
	return id
}

func TestDiagnosisResourceTargeting(t *testing.T) {
	setupDiag(t)
	credID, err := CreateReleaseCredential("ssh-cred", "ssh", "private_key", "deploy", 2222, "key", "{}")
	if err != nil {
		t.Fatal(err)
	}
	r1 := mustResource(t, "host-1", "10.0.0.11", "", "")
	r2 := mustResource(t, "host-2", "", "10.0.0.12", "")
	r3 := mustResource(t, "host-nop", "", "", "")
	r4 := mustResource(t, "host-rel", "10.0.0.14", "", "2026-12-01")

	// create with resources: host can be empty
	id, err := CreateDiagnosisConnection("multi", "ssh", "", 0, "", "", "", credID, []int64{r1, r2})
	if err != nil {
		t.Fatal(err)
	}
	c, err := GetDiagnosisConnection(id)
	if err != nil || c == nil || len(c.ResourceIDs) != 2 {
		t.Fatalf("c=%+v err=%v", c, err)
	}

	// multi without target -> error
	if _, err := ResolveDiagnosisConnectionAuth(c, nil); err == nil {
		t.Fatal("expected select target error")
	}
	// target not in connection -> error
	other := r3
	if _, err := ResolveDiagnosisConnectionAuth(c, &other); err == nil {
		t.Fatal("expected not belong error")
	}
	// target r1 uses ip, credential port/username
	auth, err := ResolveDiagnosisConnectionAuth(c, &r1)
	if err != nil || auth.Host != "10.0.0.11" || auth.Port != 2222 || auth.Username != "deploy" || auth.Resource == nil || auth.Resource.ID != r1 {
		t.Fatalf("auth=%+v err=%v", auth, err)
	}
	// target r2 falls back to private ip
	auth, err = ResolveDiagnosisConnectionAuth(c, &r2)
	if err != nil || auth.Host != "10.0.0.12" {
		t.Fatalf("auth=%+v err=%v", auth, err)
	}

	// single resource auto selected
	one, err := CreateDiagnosisConnection("one", "ssh", "", 0, "", "", "", credID, []int64{r1})
	if err != nil {
		t.Fatal(err)
	}
	oc, _ := GetDiagnosisConnection(one)
	auth, err = ResolveDiagnosisConnectionAuth(oc, nil)
	if err != nil || auth.Resource == nil || auth.Resource.ID != r1 {
		t.Fatalf("auth=%+v err=%v", auth, err)
	}

	// missing ip resource
	noip, err := CreateDiagnosisConnection("noip", "ssh", "", 0, "", "", "", credID, []int64{r3})
	if err != nil {
		t.Fatal(err)
	}
	nc, _ := GetDiagnosisConnection(noip)
	if _, err := ResolveDiagnosisConnectionAuth(nc, nil); err == nil {
		t.Fatal("expected missing ip error")
	}

	// released resource
	rel, err := CreateDiagnosisConnection("rel", "ssh", "", 0, "", "", "", credID, []int64{r4})
	if err != nil {
		t.Fatal(err)
	}
	rc, _ := GetDiagnosisConnection(rel)
	if _, err := ResolveDiagnosisConnectionAuth(rc, nil); err == nil {
		t.Fatal("expected released error")
	}

	// unknown resource on create
	if _, err := CreateDiagnosisConnection("ghost", "ssh", "", 0, "", "", "", credID, []int64{999999}); err == nil {
		t.Fatal("expected resource not found error")
	}

	// k8s resource is context only, never blocks
	kcred, err := CreateReleaseCredential("k8s-cred", "kubernetes", "", "", 0, "apiVersion: v1", "{}")
	if err != nil {
		t.Fatal(err)
	}
	kid, err := CreateDiagnosisConnection("k8s", "k8s", "", 0, "", "ctx", "", kcred, []int64{r4})
	if err != nil {
		t.Fatal(err)
	}
	kc, _ := GetDiagnosisConnection(kid)
	ka, err := ResolveDiagnosisConnectionAuth(kc, nil)
	if err != nil || ka.Secret != "apiVersion: v1" || ka.KubeContext != "ctx" || ka.Resource == nil || ka.Resource.ID != r4 {
		t.Fatalf("ka=%+v err=%v", ka, err)
	}
}
