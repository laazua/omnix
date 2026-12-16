package releaseexec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnix/internal/domain"
	"omnix/internal/store"
)

func TestSplitKeyAndCert_OpenSSHLine(t *testing.T) {
	key := "-----BEGIN OPENSSH PRIVATE KEY-----\nabc\n-----END OPENSSH PRIVATE KEY-----"
	cert := "ssh-ed25519-cert-v01@openssh.com AAAAC3NzaC1lZDI1NTE5LWNlcnQtdjAxAAA test"
	k, c := splitKeyAndCert(key + "\n" + cert)
	if k != key {
		t.Fatalf("key mismatch: %q", k)
	}
	if c != cert {
		t.Fatalf("cert mismatch: %q", c)
	}
}

func TestSplitKeyAndCert_NoCert(t *testing.T) {
	key := "-----BEGIN OPENSSH PRIVATE KEY-----\nabc\n-----END OPENSSH PRIVATE KEY-----"
	k, c := splitKeyAndCert(key)
	if k != key {
		t.Fatalf("key mismatch: %q", k)
	}
	if c != "" {
		t.Fatalf("expected empty cert: %q", c)
	}
}

func TestSafeNameAllowsCommonPlaybookPaths(t *testing.T) {
	valid := []string{"/srv/playbooks/deploy.yml", "./deploy.yml", "deploy.yml", "/opt/roles/app/site.yaml", "registry.example.com/app"}
	for _, v := range valid {
		if !safeName.MatchString(v) {
			t.Fatalf("should allow %q", v)
		}
	}
	invalid := []string{"", " bad", "a;rm -rf /", "$(x)", "a|b"}
	for _, v := range invalid {
		if v != "" && safeName.MatchString(v) {
			t.Fatalf("should reject %q", v)
		}
	}
}

func TestReleaseTaskResourceIDsPrefersResourceIDs(t *testing.T) {
	task := domain.ReleaseTask{ResourceID: 9, ResourceIDs: []int64{1, 2, 2, 0}}
	got := releaseTaskResourceIDs(task, map[string]any{"resource_id": float64(3)})
	if len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("%v", got)
	}
}

func TestReleaseTaskResourceIDsFallbackLegacy(t *testing.T) {
	task := domain.ReleaseTask{ResourceID: 9}
	got := releaseTaskResourceIDs(task, nil)
	if len(got) != 1 || got[0] != 9 {
		t.Fatalf("%v", got)
	}
}

func TestBuildAnsibleInventoryMultiHost(t *testing.T) {
	inv := buildAnsibleInventory([]ansibleTarget{{Host: "1.1.1.1"}, {Host: "2.2.2.2"}}, "root", 22, "ansible_password=secret")
	if !strings.Contains(inv, "[targets]\n") {
		t.Fatalf("missing header: %q", inv)
	}
	if !strings.Contains(inv, "1.1.1.1 ansible_user=root ansible_port=22 ansible_password=secret") {
		t.Fatalf("missing host1: %q", inv)
	}
	if !strings.Contains(inv, "2.2.2.2 ansible_user=root ansible_port=22 ansible_password=secret") {
		t.Fatalf("missing host2: %q", inv)
	}
}

func TestLoadAnsibleTargetsMissingIP(t *testing.T) {
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
	id, _, err := store.CreateResource(map[string]string{"name": "host-a", "type": "云主机", "status": "在用", "owner": "ops", "department": "it", "env": "prod"}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	_, err = loadAnsibleTargets(domain.ReleaseTask{ResourceIDs: []int64{id}}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "没有可用 IP") || !strings.Contains(err.Error(), "host-a") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestResolveAnsiblePlaybookInline(t *testing.T) {
	dir := t.TempDir()
	p, err := resolveAnsiblePlaybook(map[string]any{"playbook_mode": "inline", "playbook_content": "- hosts: all\n  tasks: []\n"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if p != dir+"/playbook.yml" {
		t.Fatalf("path=%s", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "- hosts: all") || !strings.Contains(string(b), "tasks: []") {
		t.Fatalf("content=%q", string(b))
	}
}

func TestResolveAnsiblePlaybookPath(t *testing.T) {
	dir := t.TempDir()
	p, err := resolveAnsiblePlaybook(map[string]any{"playbook_mode": "path", "playbook": "/srv/deploy.yml"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if p != "/srv/deploy.yml" {
		t.Fatalf("path=%s", p)
	}
}

func TestResolveAnsiblePlaybookInlineEmpty(t *testing.T) {
	dir := t.TempDir()
	_, err := resolveAnsiblePlaybook(map[string]any{"playbook_mode": "inline", "playbook_content": ""}, dir)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestResolveAnsiblePlaybookFileMode(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OMNIX_PLAYBOOK_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "deploy.yml"), []byte("- hosts: all\n"), 0644); err != nil {
		t.Fatal(err)
	}
	p, err := resolveAnsiblePlaybook(map[string]any{"playbook_mode": "file", "playbook": "deploy.yml"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if p != filepath.Join(dir, "deploy.yml") && p != filepath.Clean(filepath.Join(dir, "deploy.yml")) {
		// compare abs
		abs, _ := filepath.Abs(filepath.Join(dir, "deploy.yml"))
		if p != abs {
			t.Fatalf("path=%s", p)
		}
	}
}

func TestResolveAnsiblePlaybookFileModeMissing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("OMNIX_PLAYBOOK_DIR", dir)
	_, err := resolveAnsiblePlaybook(map[string]any{"playbook_mode": "file", "playbook": "missing.yml"}, t.TempDir())
	if err == nil {
		t.Fatal("expected error")
	}
}

func setupExecTestDB(t *testing.T) {
	t.Helper()
	store.DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}
}

func TestRequestSSHCertificateSigned(t *testing.T) {
	setupExecTestDB(t)
	cred := &domain.ReleaseCredential{ID: 1, Name: "c1", Type: "ssh", AuthType: "ssh_ca_agent", Username: "root", Port: 22, Meta: `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`}
	task := domain.ReleaseTask{ID: 7, CreatedBy: "admin"}
	sink := &logSink{taskID: 7}
	// pre-create request will be done by function; simulate agent by submitting in background
	go func() {
		time.Sleep(1200 * time.Millisecond)
		// find pending request
		items, _ := store.PullPendingReleaseSignRequests(10)
		for _, it := range items {
			_, _ = store.SubmitReleaseSignResult(it.RequestID, "signed", "ssh-ed25519-cert-v01@openssh.com AAAACERT", "{}", "")
		}
	}()
	cert, err := requestSSHCertificate(task, cred, sink, "ssh-ed25519 AAAAPUB test")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cert, "cert-v01@openssh.com") {
		t.Fatalf("cert=%q", cert)
	}
}

func TestRequestSSHCertificateDenied(t *testing.T) {
	setupExecTestDB(t)
	cred := &domain.ReleaseCredential{ID: 1, Name: "c1", Type: "ssh", AuthType: "ssh_ca_agent", Username: "root", Port: 22, Meta: `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`}
	task := domain.ReleaseTask{ID: 8, CreatedBy: "admin"}
	sink := &logSink{taskID: 8}
	go func() {
		time.Sleep(1200 * time.Millisecond)
		items, _ := store.PullPendingReleaseSignRequests(10)
		for _, it := range items {
			_, _ = store.SubmitReleaseSignResult(it.RequestID, "denied", "", "{}", "nope")
		}
	}()
	_, err := requestSSHCertificate(task, cred, sink, "ssh-ed25519 AAAAPUB test")
	if err == nil || !strings.Contains(err.Error(), "签发失败") {
		t.Fatalf("err=%v", err)
	}
}

func TestRequestSSHCertificateInvalidCert(t *testing.T) {
	setupExecTestDB(t)
	cred := &domain.ReleaseCredential{ID: 1, Name: "c1", Type: "ssh", AuthType: "ssh_ca_agent", Username: "root", Port: 22, Meta: `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`}
	task := domain.ReleaseTask{ID: 9, CreatedBy: "admin"}
	sink := &logSink{taskID: 9}
	go func() {
		time.Sleep(1200 * time.Millisecond)
		items, _ := store.PullPendingReleaseSignRequests(10)
		for _, it := range items {
			_, _ = store.SubmitReleaseSignResult(it.RequestID, "signed", "not-a-cert", "{}", "")
		}
	}()
	_, err := requestSSHCertificate(task, cred, sink, "ssh-ed25519 AAAAPUB test")
	if err == nil || !strings.Contains(err.Error(), "格式无效") {
		t.Fatalf("err=%v", err)
	}
}

func TestRequestSSHCertificateTimeout(t *testing.T) {
	setupExecTestDB(t)
	t.Setenv("OMNIX_CA_SIGN_TIMEOUT_SECONDS", "1")
	cred := &domain.ReleaseCredential{ID: 1, Name: "c1", Type: "ssh", AuthType: "ssh_ca_agent", Username: "root", Port: 22, Meta: `{"ca_mode":"user","principals":["deploy"],"ttl_seconds":600}`}
	task := domain.ReleaseTask{ID: 10, CreatedBy: "admin"}
	sink := &logSink{taskID: 10}
	_, err := requestSSHCertificate(task, cred, sink, "ssh-ed25519 AAAAPUB test")
	if err == nil || !strings.Contains(err.Error(), "超时") {
		t.Fatalf("err=%v", err)
	}
}
