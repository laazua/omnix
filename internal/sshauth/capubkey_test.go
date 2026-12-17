package sshauth

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestReadSSHCAPublicKey(t *testing.T) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	pub := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	dir := t.TempDir()
	path := filepath.Join(dir, "ca.pub")
	if err := os.WriteFile(path, []byte(pub+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIX_SSH_CA_PUBKEY_FILE", path)
	got, err := ReadSSHCAPublicKey()
	if err != nil {
		t.Fatalf("ReadSSHCAPublicKey: %v", err)
	}
	if got.Path != path || got.PublicKey != pub || !strings.HasPrefix(got.Fingerprint, "SHA256:") {
		t.Fatalf("got=%+v", got)
	}

	t.Setenv("OMNIX_SSH_CA_PUBKEY_FILE", filepath.Join(dir, "missing.pub"))
	if _, err := ReadSSHCAPublicKey(); err == nil {
		t.Fatal("expected missing file error")
	}

	bad := filepath.Join(dir, "bad.pub")
	if err := os.WriteFile(bad, []byte("not-a-key"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIX_SSH_CA_PUBKEY_FILE", bad)
	if _, err := ReadSSHCAPublicKey(); err == nil {
		t.Fatal("expected invalid key error")
	}
}
