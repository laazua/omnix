package diagnosis

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"os/exec"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"omnix/internal/sshauth"
)

func TestBuildPrompt(t *testing.T) {
	msgs := BuildPrompt("pod crash", []EvidenceItem{{Name: "pods", Cmd: "kubectl get pods", Output: "CrashLoopBackOff"}}, "")
	if len(msgs) != 2 || !strings.Contains(msgs[1].Content, "pod crash") {
		t.Fatalf("msgs=%v", msgs)
	}
}

func TestBuildPromptWithResourceContext(t *testing.T) {
	msgs := BuildPrompt("pod crash", nil, "node-1 (10.0.0.1)")
	if !strings.Contains(msgs[1].Content, "目标资源：node-1 (10.0.0.1)") {
		t.Fatalf("msgs=%v", msgs)
	}
	msgs = BuildPrompt("pod crash", nil, "")
	if strings.Contains(msgs[1].Content, "目标资源：") {
		t.Fatalf("unexpected resource context: %v", msgs)
	}
}

func TestCollectK8sMissingConfig(t *testing.T) {
	items := CollectK8s(context.Background(), K8sConfig{})
	if len(items) != 1 || items[0].Error == "" {
		t.Fatalf("items=%v", items)
	}
}

func TestCollectK8sRunsWhitelistedCommands(t *testing.T) {
	old := execCommandContext
	defer func() { execCommandContext = old }()
	var seen []string
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		seen = append(seen, name+" "+strings.Join(args, " "))
		return exec.CommandContext(ctx, "sh", "-c", "echo ok")
	}
	items := CollectK8s(context.Background(), K8sConfig{Kubeconfig: "apiVersion: v1\nkind: Config\n"})
	if len(items) == 0 || len(seen) == 0 {
		t.Fatalf("items=%v seen=%v", items, seen)
	}
	for _, s := range seen {
		if strings.Contains(s, "delete") || strings.Contains(s, "apply") {
			t.Fatalf("unexpected command: %s", s)
		}
	}
}

func TestTruncateOutput(t *testing.T) {
	s := truncateOutput(strings.Repeat("a", 20), 10)
	if !strings.Contains(s, "truncated") {
		t.Fatalf("s=%q", s)
	}
}

func testSSHKeyAndCert(t *testing.T) (string, string) {
	t.Helper()
	keyPEM, pubLine, err := sshauth.GenerateEphemeralKey()
	if err != nil {
		t.Fatal(err)
	}
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(pubLine))
	if err != nil {
		t.Fatal(err)
	}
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
	return keyPEM, strings.TrimSpace(string(ssh.MarshalAuthorizedKey(cert)))
}

func TestSSHAuthMethods(t *testing.T) {
	if _, err := sshAuthMethods("password", "pw"); err != nil {
		t.Fatal(err)
	}
	if auths, err := sshAuthMethods("password", ""); err == nil || len(auths) != 0 {
		t.Fatalf("expected empty password error, auths=%v err=%v", auths, err)
	}
	keyPEM, certLine := testSSHKeyAndCert(t)
	if _, err := sshAuthMethods("private_key", keyPEM); err != nil {
		t.Fatal(err)
	}
	for _, authType := range []string{"ssh_cert", "ssh_ca_agent"} {
		auths, err := sshAuthMethods(authType, keyPEM+"\n"+certLine)
		if err != nil || len(auths) != 1 {
			t.Fatalf("%s auths=%v err=%v", authType, auths, err)
		}
	}
	if _, err := sshAuthMethods("ssh_cert", keyPEM); err == nil {
		t.Fatal("expected missing cert error")
	}
	if _, err := sshAuthMethods("private_key", "not-a-key"); err == nil {
		t.Fatal("expected invalid key error")
	}
	if _, err := sshAuthMethods("", ""); err == nil {
		t.Fatal("expected empty legacy secret error")
	}
	// legacy connection secret auto-detection keeps working for key and password
	if auths, err := sshAuthMethods("", keyPEM); err != nil || len(auths) != 1 {
		t.Fatalf("legacy key auths=%v err=%v", auths, err)
	}
	if auths, err := sshAuthMethods("", "pw"); err != nil || len(auths) != 1 {
		t.Fatalf("legacy password auths=%v err=%v", auths, err)
	}
}

func TestCollectSSHAuthError(t *testing.T) {
	items := CollectSSH(context.Background(), SSHConfig{Host: "127.0.0.1", Username: "root", AuthType: "ssh_cert", Secret: "bad"})
	if len(items) != 1 || items[0].Name != "connect" || items[0].Error == "" {
		t.Fatalf("items=%v", items)
	}
}
