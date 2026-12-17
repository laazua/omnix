package sshauth

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestApplyTrustedCAContinuesOnFailure(t *testing.T) {
	targets := []TrustTarget{{Host: "h1", Port: 22, Username: "root"}, {Host: "h2", Port: 22, Username: "root"}}
	got := ApplyTrustedCA(context.Background(), targets, "ssh-ed25519 AAAATEST", func(_ context.Context, target TrustTarget, _ string) TrustHostResult {
		if target.Host == "h1" {
			return TrustHostResult{Status: "failed", Message: "perm denied"}
		}
		return TrustHostResult{Status: "success", Message: "already_configured"}
	})
	if len(got) != 2 || got[0].Status != "failed" || got[1].Status != "success" {
		t.Fatalf("got=%+v", got)
	}
	if !strings.Contains(got[0].Message, "perm denied") {
		t.Fatalf("msg=%q", got[0].Message)
	}
}

func TestInstallTrustedCAValidatesInput(t *testing.T) {
	res := InstallTrustedCA(context.Background(), "", 22, "root", []ssh.AuthMethod{ssh.Password("x")}, "ssh-ed25519 AAAA")
	if res.Status != "failed" || !strings.Contains(res.Message, "主机地址为空") {
		t.Fatalf("res=%+v", res)
	}
	res = InstallTrustedCA(context.Background(), "1.2.3.4", 22, "root", nil, "ssh-ed25519 AAAA")
	if res.Status != "failed" || !strings.Contains(res.Message, "认证方式为空") {
		t.Fatalf("res=%+v", res)
	}
}

func TestBuildTrustScript(t *testing.T) {
	pub := "ssh-ed25519 AAAATEST"
	script := buildTrustScript(base64.StdEncoding.EncodeToString([]byte(pub + "\n")))
	for _, want := range []string{
		"set -eu",
		"TrustedUserCAKeys $PUB_PATH",
		"/etc/ssh/omnix_ssh_ca.pub",
		"cmp -s",
		"sshd -t",
		"systemctl reload sshd",
		"already_configured",
		"base64 -d",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("script missing %q:\n%s", want, script)
		}
	}
	if !strings.Contains(script, base64.StdEncoding.EncodeToString([]byte(pub+"\n"))) {
		t.Fatalf("script missing encoded pubkey")
	}
	// sshd -t must appear before reload
	if strings.Index(script, "sshd -t") > strings.Index(script, "systemctl reload sshd") {
		t.Fatalf("sshd -t must run before reload")
	}
}
