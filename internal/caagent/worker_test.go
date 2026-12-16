package caagent

import (
	"testing"
)

func TestNewHTTPClientMTLS(t *testing.T) {
	dir := t.TempDir()
	rootCert := dir + "/root.crt"
	rootKey := dir + "/root.key"
	cliCert := dir + "/cli.crt"
	cliKey := dir + "/cli.key"
	if err := InitRootCA(rootCert, rootKey, PKICertOptions{CommonName: "root", Days: 1}); err != nil {
		t.Fatal(err)
	}
	if err := IssueClientCert(rootCert, rootKey, cliCert, cliKey, PKICertOptions{CommonName: "agent", Days: 1}); err != nil {
		t.Fatal(err)
	}
	c, err := newHTTPClient(Config{MTLSCertFile: cliCert, MTLSKeyFile: cliKey, MTLSCAFile: rootCert})
	if err != nil {
		t.Fatal(err)
	}
	if c == nil || c.Transport == nil {
		t.Fatal("nil client/transport")
	}
}

func TestNewHTTPClientMTLSBadPair(t *testing.T) {
	_, err := newHTTPClient(Config{MTLSCertFile: "nope.crt", MTLSKeyFile: "nope.key"})
	if err == nil {
		t.Fatal("expected error")
	}
}
