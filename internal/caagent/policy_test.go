package caagent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSignPolicyAllowDeny(t *testing.T) {
	p := &SignPolicy{AllowedModes: []string{"user"}, AllowedPrincipals: []string{"deploy", "ops-*"}, MaxTTLSeconds: 600}
	if err := p.Allow(SignRequest{Mode: "user", Principals: []string{"deploy"}, TTLSeconds: 300}, ""); err != nil {
		t.Fatal(err)
	}
	if err := p.Allow(SignRequest{Mode: "user", Principals: []string{"ops-1"}, TTLSeconds: 300}, ""); err != nil {
		t.Fatal(err)
	}
	if err := p.Allow(SignRequest{Mode: "host", Principals: []string{"deploy"}, TTLSeconds: 300}, ""); err == nil {
		t.Fatal("expected deny")
	}
	if err := p.Allow(SignRequest{Mode: "user", Principals: []string{"root"}, TTLSeconds: 300}, ""); err == nil {
		t.Fatal("expected deny")
	}
	if err := p.Allow(SignRequest{Mode: "user", Principals: []string{"deploy"}, TTLSeconds: 3600}, ""); err == nil {
		t.Fatal("expected deny")
	}
}

func TestLoadSignPolicyInvalid(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "p.json")
	if err := os.WriteFile(p, []byte(`{"allowed_modes":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSignPolicy(p); err == nil {
		t.Fatal("expected error")
	}
	if _, err := LoadSignPolicy(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadSignPolicyOK(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "p.json")
	if err := os.WriteFile(p, []byte(`{"allowed_modes":["user","host"],"allowed_principals":["*"],"max_ttl_seconds":600}`), 0644); err != nil {
		t.Fatal(err)
	}
	pol, err := LoadSignPolicy(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := pol.Allow(SignRequest{Mode: "host", Principals: []string{"any"}, TTLSeconds: 60}, ""); err != nil {
		t.Fatal(err)
	}
}

func TestPolicyAndSignerIntegration(t *testing.T) {
	p := &SignPolicy{AllowedModes: []string{"user"}, AllowedPrincipals: []string{"deploy"}, MaxTTLSeconds: 600}
	s := testCA(t)
	pub := testPubKey(t)
	req := SignRequest{RequestID: "r1", Mode: "user", PublicKey: pub, Principals: []string{"deploy"}, TTLSeconds: 300}
	if err := p.Allow(req, ""); err != nil {
		t.Fatal(err)
	}
	res, err := s.Sign(req)
	if err != nil || res.Status != "signed" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	bad := SignRequest{RequestID: "r2", Mode: "user", PublicKey: pub, Principals: []string{"root"}, TTLSeconds: 300}
	if err := p.Allow(bad, ""); err == nil {
		t.Fatal("expected deny")
	}
}
