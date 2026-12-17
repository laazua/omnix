package sshauth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func makeTestCert(t *testing.T, pub ssh.PublicKey) string {
	t.Helper()
	_, caPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	caSigner, err := ssh.NewSignerFromKey(caPriv)
	if err != nil {
		t.Fatal(err)
	}
	cert := &ssh.Certificate{
		Key:             pub,
		CertType:        ssh.UserCert,
		ValidPrincipals: []string{"root"},
		ValidAfter:      uint64(time.Now().Add(-time.Minute).Unix()),
		ValidBefore:     uint64(time.Now().Add(time.Hour).Unix()),
		Serial:          1,
	}
	if err := cert.SignCert(rand.Reader, caSigner); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(cert)))
}

func TestSplitKeyAndCert(t *testing.T) {
	key := "-----BEGIN OPENSSH PRIVATE KEY-----\nabc\n-----END OPENSSH PRIVATE KEY-----"
	certBlock := "-----BEGIN CERTIFICATE-----\nZm9v\n-----END CERTIFICATE-----"
	k, c := SplitKeyAndCert(key + "\n" + certBlock)
	if k != key || c != certBlock {
		t.Fatalf("pem split k=%q c=%q", k, c)
	}
	certLine := "ssh-ed25519-cert-v01@openssh.com AAAAC3NzaC1lZDI1NTE5LWNlcnQtdjAxAAA test"
	k, c = SplitKeyAndCert(key + "\n" + certLine)
	if k != key || c != certLine {
		t.Fatalf("line split k=%q c=%q", k, c)
	}
	k, c = SplitKeyAndCert(key)
	if k != key || c != "" {
		t.Fatalf("no-cert split k=%q c=%q", k, c)
	}
}

func TestParseCertSigner(t *testing.T) {
	keyPEM, pubLine, err := GenerateEphemeralKey()
	if err != nil {
		t.Fatal(err)
	}
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(pubLine))
	if err != nil {
		t.Fatal(err)
	}
	certLine := makeTestCert(t, pub)
	signer, err := ParseCertSigner(keyPEM, certLine)
	if err != nil {
		t.Fatal(err)
	}
	if signer.PublicKey().Type() != ssh.CertAlgoED25519v01 {
		t.Fatalf("signer type=%s", signer.PublicKey().Type())
	}
	if _, err := ParseCertSigner(keyPEM, ""); err == nil {
		t.Fatal("expected missing cert error")
	}
	if _, err := ParseCertSigner(keyPEM, "not-a-cert"); err == nil {
		t.Fatal("expected invalid cert error")
	}
}

func TestRequestCertificateInvalidMeta(t *testing.T) {
	_, err := RequestCertificate(context.Background(), SignRequest{CredentialID: 1, MetaJSON: `{"ca_mode":"bad"}`, RequestedBy: "admin"}, "ssh-ed25519 AAAAPUB")
	if err == nil || !strings.Contains(err.Error(), "CA模式无效") {
		t.Fatalf("err=%v", err)
	}
}
