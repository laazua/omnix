package releaseexec

import "testing"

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
