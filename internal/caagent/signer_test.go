package caagent

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func testCA(t *testing.T) *Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "ca")
	if err := os.WriteFile(p, pem.EncodeToMemory(block), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSigner(p, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func testPubKey(t *testing.T) string {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return string(ssh.MarshalAuthorizedKey(signer.PublicKey()))
}

func TestSignUserCert(t *testing.T) {
	s := testCA(t)
	pub := testPubKey(t)
	res, err := s.Sign(SignRequest{RequestID: "r1", Mode: "user", PublicKey: pub, Principals: []string{"deploy"}, TTLSeconds: 600, KeyID: "k1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "signed" || res.Certificate == "" {
		t.Fatalf("res=%+v", res)
	}
	parsed, _, _, _, err := ssh.ParseAuthorizedKey([]byte(res.Certificate))
	if err != nil {
		t.Fatal(err)
	}
	cert, ok := parsed.(*ssh.Certificate)
	if !ok {
		t.Fatalf("not cert")
	}
	if cert.CertType != ssh.UserCert || cert.KeyId != "k1" || len(cert.ValidPrincipals) != 1 || cert.ValidPrincipals[0] != "deploy" {
		t.Fatalf("cert=%+v", cert)
	}
}

func TestSignHostCert(t *testing.T) {
	s := testCA(t)
	pub := testPubKey(t)
	res, err := s.Sign(SignRequest{RequestID: "r2", Mode: "host", PublicKey: pub, Principals: []string{"10.0.0.1"}, TTLSeconds: 600})
	if err != nil {
		t.Fatal(err)
	}
	parsed, _, _, _, _ := ssh.ParseAuthorizedKey([]byte(res.Certificate))
	cert := parsed.(*ssh.Certificate)
	if cert.CertType != ssh.HostCert {
		t.Fatalf("type=%v", cert.CertType)
	}
}

func TestSignRejectsBadInput(t *testing.T) {
	s := testCA(t)
	res, _ := s.Sign(SignRequest{RequestID: "r3", Mode: "bad", PublicKey: testPubKey(t), Principals: []string{"x"}, TTLSeconds: 60})
	if res.Status != "denied" {
		t.Fatalf("res=%+v", res)
	}
	res, _ = s.Sign(SignRequest{RequestID: "r4", Mode: "user", PublicKey: "bad", Principals: []string{"x"}, TTLSeconds: 60})
	if res.Status != "denied" {
		t.Fatalf("res=%+v", res)
	}
}
