package caagent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPKIChain(t *testing.T) {
	dir := t.TempDir()
	rootCert := filepath.Join(dir, "root.crt")
	rootKey := filepath.Join(dir, "root.key")
	intCert := filepath.Join(dir, "int.crt")
	intKey := filepath.Join(dir, "int.key")
	cliCert := filepath.Join(dir, "cli.crt")
	cliKey := filepath.Join(dir, "cli.key")

	if err := InitRootCA(rootCert, rootKey, PKICertOptions{CommonName: "root", Days: 30}); err != nil {
		t.Fatal(err)
	}
	if err := IssueIntermediateCA(rootCert, rootKey, intCert, intKey, PKICertOptions{CommonName: "int", Days: 30}); err != nil {
		t.Fatal(err)
	}
	if err := IssueClientCert(intCert, intKey, cliCert, cliKey, PKICertOptions{CommonName: "agent-1", Days: 7}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertChain(intCert, cliCert); err != nil {
		t.Fatal(err)
	}
	// key permissions
	info, err := os.Stat(rootKey)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("perm=%v", info.Mode().Perm())
	}
}

func TestPKIVerifyFailsWrongCA(t *testing.T) {
	dir := t.TempDir()
	rootA := filepath.Join(dir, "a.crt")
	rootAKey := filepath.Join(dir, "a.key")
	rootB := filepath.Join(dir, "b.crt")
	rootBKey := filepath.Join(dir, "b.key")
	cliCert := filepath.Join(dir, "cli.crt")
	cliKey := filepath.Join(dir, "cli.key")
	if err := InitRootCA(rootA, rootAKey, PKICertOptions{CommonName: "a", Days: 30}); err != nil {
		t.Fatal(err)
	}
	if err := InitRootCA(rootB, rootBKey, PKICertOptions{CommonName: "b", Days: 30}); err != nil {
		t.Fatal(err)
	}
	if err := IssueClientCert(rootA, rootAKey, cliCert, cliKey, PKICertOptions{CommonName: "agent", Days: 7}); err != nil {
		t.Fatal(err)
	}
	if err := VerifyCertChain(rootB, cliCert); err == nil {
		t.Fatal("expected verify error")
	}
}

func TestPKIIssueClientRequiresCN(t *testing.T) {
	dir := t.TempDir()
	rootCert := filepath.Join(dir, "root.crt")
	rootKey := filepath.Join(dir, "root.key")
	if err := InitRootCA(rootCert, rootKey, PKICertOptions{CommonName: "root", Days: 30}); err != nil {
		t.Fatal(err)
	}
	err := IssueClientCert(rootCert, rootKey, filepath.Join(dir, "c.crt"), filepath.Join(dir, "c.key"), PKICertOptions{Days: 1})
	if err == nil {
		t.Fatal("expected error")
	}
}

func FuzzVerifyCertChain(f *testing.F) {
	dir := f.TempDir()
	rootCert := filepath.Join(dir, "root.crt")
	rootKey := filepath.Join(dir, "root.key")
	cliCert := filepath.Join(dir, "cli.crt")
	cliKey := filepath.Join(dir, "cli.key")
	if err := InitRootCA(rootCert, rootKey, PKICertOptions{CommonName: "root", Days: 30}); err != nil {
		f.Fatal(err)
	}
	if err := IssueClientCert(rootCert, rootKey, cliCert, cliKey, PKICertOptions{CommonName: "agent", Days: 7}); err != nil {
		f.Fatal(err)
	}
	good, _ := os.ReadFile(cliCert)
	f.Add(good)
	f.Add([]byte("not a cert"))
	f.Add([]byte(""))
	f.Fuzz(func(t *testing.T, b []byte) {
		p := filepath.Join(t.TempDir(), "c.crt")
		_ = os.WriteFile(p, b, 0644)
		_ = VerifyCertChain(rootCert, p)
	})
}
