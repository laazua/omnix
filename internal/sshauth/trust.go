package sshauth

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

const (
	trustedCAPath   = "/etc/ssh/omnix_ssh_ca.pub"
	sshdConfigPath  = "/etc/ssh/sshd_config"
	trustCmdTimeout = 20 * time.Second
)

// TrustHostResult describes the outcome of configuring SSH CA trust on one host.
type TrustHostResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// TrustTarget identifies one host target for SSH CA trust installation.
type TrustTarget struct {
	Host     string
	Port     int
	Username string
	Auth     []ssh.AuthMethod
}

// SSHTrustRunner installs the SSH CA public key on one target.
type SSHTrustRunner func(ctx context.Context, target TrustTarget, publicKey string) TrustHostResult

// ApplyTrustedCA applies the trust configuration to each target and returns per-target results.
func ApplyTrustedCA(ctx context.Context, targets []TrustTarget, publicKey string, run SSHTrustRunner) []TrustHostResult {
	if run == nil {
		run = func(ctx context.Context, target TrustTarget, publicKey string) TrustHostResult {
			return InstallTrustedCA(ctx, target.Host, target.Port, target.Username, target.Auth, publicKey)
		}
	}
	results := make([]TrustHostResult, 0, len(targets))
	for _, t := range targets {
		results = append(results, run(ctx, t, publicKey))
	}
	return results
}

// InstallTrustedCA installs the SSH CA public key on a remote host and configures sshd to trust it.
func InstallTrustedCA(ctx context.Context, host string, port int, username string, authMethods []ssh.AuthMethod, publicKey string) TrustHostResult {
	if strings.TrimSpace(host) == "" {
		return TrustHostResult{Status: "failed", Message: "主机地址为空"}
	}
	if port <= 0 {
		port = 22
	}
	if strings.TrimSpace(username) == "" {
		return TrustHostResult{Status: "failed", Message: "用户名为空"}
	}
	if len(authMethods) == 0 {
		return TrustHostResult{Status: "failed", Message: "SSH 认证方式为空"}
	}
	pub := strings.TrimSpace(publicKey)
	if pub == "" {
		return TrustHostResult{Status: "failed", Message: "SSH CA 公钥为空"}
	}
	cfg := &ssh.ClientConfig{
		User:            username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), //nolint:gosec // managed host trust bootstrap; fingerprint checked by operator flow
		Timeout:         10 * time.Second,
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	client, err := ssh.Dial("tcp", addr, cfg)
	if err != nil {
		return TrustHostResult{Status: "failed", Message: "SSH 连接失败: " + err.Error()}
	}
	defer client.Close()

	script := buildTrustScript(base64.StdEncoding.EncodeToString([]byte(pub + "\n")))
	out, err := runSSHScript(ctx, client, script)
	if err != nil {
		msg := strings.TrimSpace(out)
		if msg == "" {
			msg = err.Error()
		}
		return TrustHostResult{Status: "failed", Message: msg}
	}
	msg := strings.TrimSpace(out)
	if msg == "" {
		msg = "ok"
	}
	return TrustHostResult{Status: "success", Message: msg}
}

func buildTrustScript(pubB64 string) string {
	// Fixed script; only base64 pubkey is interpolated (safe charset).
	return fmt.Sprintf(`set -eu
PUB_B64='%s'
PUB_PATH='%s'
SSHD_CONFIG='%s'
LINE="TrustedUserCAKeys $PUB_PATH"
TMP_PUB="$(mktemp)"
TMP_CFG="$(mktemp)"
TMP_ORIG="$(mktemp)"
TMP_ORIG_PUB="$(mktemp)"
cleanup() { rm -f "$TMP_PUB" "$TMP_CFG" "$TMP_ORIG" "$TMP_ORIG_PUB"; }
trap cleanup EXIT
echo "$PUB_B64" | base64 -d > "$TMP_PUB"
if [ ! -s "$TMP_PUB" ]; then echo "CA公钥解码失败"; exit 1; fi
cp "$SSHD_CONFIG" "$TMP_ORIG"
cp "$SSHD_CONFIG" "$TMP_CFG"
if grep -Fqx "$LINE" "$SSHD_CONFIG" 2>/dev/null; then
  echo "config_unchanged"
else
  printf '\n%%s\n' "$LINE" >> "$TMP_CFG"
fi
sshd -t -f "$TMP_CFG"
changed=0
pubkey_updated=0
config_updated=0
if [ ! -f "$PUB_PATH" ] || ! cmp -s "$TMP_PUB" "$PUB_PATH"; then
  if [ -f "$PUB_PATH" ]; then cp "$PUB_PATH" "$TMP_ORIG_PUB"; fi
  cp "$TMP_PUB" "$PUB_PATH"
  chmod 0644 "$PUB_PATH"
  changed=1
  pubkey_updated=1
  echo "pubkey_written"
else
  echo "pubkey_unchanged"
fi
if grep -Fqx "$LINE" "$SSHD_CONFIG" 2>/dev/null; then
  :
else
  cp "$TMP_CFG" "$SSHD_CONFIG"
  changed=1
  config_updated=1
  echo "config_updated"
fi
if [ "$changed" -eq 1 ]; then
  if ! sshd -t; then
    if [ "$config_updated" -eq 1 ]; then cp "$TMP_ORIG" "$SSHD_CONFIG"; fi
    if [ "$pubkey_updated" -eq 1 ]; then
      if [ -f "$TMP_ORIG_PUB" ] && [ -s "$TMP_ORIG_PUB" ]; then cp "$TMP_ORIG_PUB" "$PUB_PATH"; chmod 0644 "$PUB_PATH"; else rm -f "$PUB_PATH"; fi
    fi
    exit 1
  fi
  if command -v systemctl >/dev/null 2>&1; then
    systemctl reload sshd || systemctl reload ssh || service sshd reload || service ssh reload
  else
    service sshd reload || service ssh reload
  fi
  echo "sshd_reloaded"
else
  echo "already_configured"
fi
`, pubB64, trustedCAPath, sshdConfigPath)
}

func runSSHScript(ctx context.Context, client *ssh.Client, script string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, trustCmdTimeout)
	defer cancel()
	session, err := client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()
	session.Stdin = strings.NewReader(script)
	type result struct {
		out []byte
		err error
	}
	ch := make(chan result, 1)
	go func() {
		out, err := session.CombinedOutput("sh -eu")
		ch <- result{out: out, err: err}
	}()
	select {
	case <-ctx.Done():
		_ = session.Close()
		return "", fmt.Errorf("执行超时")
	case r := <-ch:
		out := string(r.out)
		if len(out) > 4000 {
			out = out[:4000] + "...(truncated)"
		}
		return out, r.err
	}
}
