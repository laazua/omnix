package diagnosis

import (
	"bytes"
	"context"
	"fmt"
	"omnix/internal/domain"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"omnix/internal/sshauth"
)

type EvidenceItem struct {
	Name   string `json:"name"`
	Cmd    string `json:"cmd"`
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

type SSHConfig struct {
	Host     string
	Port     int
	Username string
	AuthType string // password|private_key|ssh_cert|ssh_ca_agent；空值兼容旧连接自动识别
	Secret   string // password, private key, or private key + certificate
}

type K8sConfig struct {
	Kubeconfig string
	Context    string
}

var sshDial = func(network, addr string, config *ssh.ClientConfig) (*ssh.Client, error) {
	return ssh.Dial(network, addr, config)
}

func CollectSSH(ctx context.Context, cfg SSHConfig) []EvidenceItem {
	cmds := []struct{ name, cmd string }{
		{"uname", "uname -a"},
		{"uptime", "uptime"},
		{"memory", "free -m || vm_stat || true"},
		{"disk", "df -h"},
		{"top", "COLUMNS=200 top -b -n 1 2>/dev/null | head -n 40 || ps aux | head -n 30"},
		{"socket", "ss -lntup 2>/dev/null | head -n 40 || netstat -lntup 2>/dev/null | head -n 40 || true"},
		{"failed_services", "systemctl --failed --no-pager 2>/dev/null | head -n 40 || true"},
		{"docker_ps", "docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Image}}' 2>/dev/null | head -n 40 || true"},
		{"dmesg", "dmesg -T 2>/dev/null | tail -n 60 || tail -n 60 /var/log/messages 2>/dev/null || true"},
	}
	var out []EvidenceItem
	if cfg.Port <= 0 {
		cfg.Port = 22
	}
	auths, err := sshAuthMethods(cfg.AuthType, cfg.Secret)
	if err != nil {
		return []EvidenceItem{{Name: "connect", Cmd: "ssh auth", Error: err.Error()}}
	}
	conf := &ssh.ClientConfig{
		User:            cfg.Username,
		Auth:            auths,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), // MVP: trusted environment; TODO tighten with known_hosts
		Timeout:         10 * time.Second,
	}
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	client, err := sshDial("tcp", addr, conf)
	if err != nil {
		return []EvidenceItem{{Name: "connect", Cmd: "ssh connect", Error: err.Error()}}
	}
	defer client.Close()
	for _, c := range cmds {
		out = append(out, runSSHCommand(ctx, client, c.name, c.cmd))
	}
	return out
}

func sshAuthMethods(authType, secret string) ([]ssh.AuthMethod, error) {
	switch strings.TrimSpace(authType) {
	case "password":
		if secret == "" {
			return nil, fmt.Errorf("SSH 密码为空")
		}
		return []ssh.AuthMethod{ssh.Password(secret)}, nil
	case "private_key":
		signer, err := ssh.ParsePrivateKey([]byte(secret))
		if err != nil {
			return nil, fmt.Errorf("SSH 私钥解析失败: %v", err)
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	case "ssh_cert", "ssh_ca_agent":
		keyContent, certContent := sshauth.SplitKeyAndCert(secret)
		signer, err := sshauth.ParseCertSigner(keyContent, certContent)
		if err != nil {
			return nil, err
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	case "":
		// 旧连接仅存 secret：保持按内容自动识别私钥/密码的兼容行为
		if strings.Contains(secret, "PRIVATE KEY") {
			keyContent, certContent := sshauth.SplitKeyAndCert(secret)
			if certContent != "" {
				if signer, err := sshauth.ParseCertSigner(keyContent, certContent); err == nil {
					return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
				}
			}
			if signer, err := ssh.ParsePrivateKey([]byte(keyContent)); err == nil {
				return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
			}
		}
		if secret != "" {
			return []ssh.AuthMethod{ssh.Password(secret)}, nil
		}
		return nil, fmt.Errorf("SSH 凭据为空")
	default:
		return nil, fmt.Errorf("不支持的 SSH 认证方式")
	}
}

func runSSHCommand(ctx context.Context, client *ssh.Client, name, cmd string) EvidenceItem {
	item := EvidenceItem{Name: name, Cmd: cmd}
	sess, err := client.NewSession()
	if err != nil {
		item.Error = redactSensitive(err.Error())
		return item
	}
	defer sess.Close()
	var buf bytes.Buffer
	sess.Stdout = &buf
	sess.Stderr = &buf
	done := make(chan error, 1)
	go func() { done <- sess.Run(cmd) }()
	select {
	case err := <-done:
		item.Output = truncateOutput(redactSensitive(buf.String()), 8000)
		if err != nil {
			item.Error = redactSensitive(err.Error())
		}
	case <-ctx.Done():
		_ = sess.Close()
		item.Output = truncateOutput(redactSensitive(buf.String()), 8000)
		item.Error = "timeout"
	}
	return item
}

func CollectK8s(ctx context.Context, cfg K8sConfig) []EvidenceItem {
	// MVP: use kubectl with temp kubeconfig. Only read-only whitelist commands.
	if strings.TrimSpace(cfg.Kubeconfig) == "" {
		return []EvidenceItem{{Name: "config", Cmd: "kubeconfig", Error: "kubeconfig 为空"}}
	}
	tmp, err := os.CreateTemp("", "omnix-kubeconfig-*")
	if err != nil {
		return []EvidenceItem{{Name: "config", Cmd: "kubeconfig", Error: err.Error()}}
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(cfg.Kubeconfig); err != nil {
		tmp.Close()
		return []EvidenceItem{{Name: "config", Cmd: "kubeconfig", Error: err.Error()}}
	}
	tmp.Close()
	_ = os.Chmod(tmp.Name(), 0600)

	base := []string{"--kubeconfig", tmp.Name()}
	if strings.TrimSpace(cfg.Context) != "" {
		base = append(base, "--context", strings.TrimSpace(cfg.Context))
	}
	cmds := []struct {
		name string
		args []string
	}{
		{"nodes", append(append([]string{}, base...), "get", "nodes", "-o", "wide")},
		{"pods", append(append([]string{}, base...), "get", "pods", "-A", "--field-selector=status.phase!=Running")},
		{"events", append(append([]string{}, base...), "get", "events", "-A", "--sort-by=.lastTimestamp")},
		{"deployments", append(append([]string{}, base...), "get", "deployments", "-A")},
	}
	var out []EvidenceItem
	for _, c := range cmds {
		out = append(out, runKubectl(ctx, c.name, c.args))
	}
	return out
}

var execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, name, args...)
}

func runKubectl(ctx context.Context, name string, args []string) EvidenceItem {
	item := EvidenceItem{Name: name, Cmd: "kubectl " + strings.Join(args, " ")}
	cmd := execCommandContext(ctx, "kubectl", args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Run(); err != nil {
		item.Error = redactSensitive(err.Error())
	}
	item.Output = truncateOutput(redactSensitive(buf.String()), 8000)
	return item
}

func truncateOutput(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "\n...[truncated]"
}

func BuildPrompt(symptom string, items []EvidenceItem, resourceContext string) []ChatMessage {
	var b strings.Builder
	b.WriteString("你是运维诊断助手。根据故障现象和只读采集证据，给出：1) 现象归纳 2) 可能原因(按概率) 3) 证据依据 4) 分步修复建议(仅建议，不执行) 5) 风险提示。\n")
	if strings.TrimSpace(resourceContext) != "" {
		b.WriteString("目标资源：" + redactSensitive(resourceContext) + "\n")
	}
	b.WriteString("故障现象：\n")
	b.WriteString(redactSensitive(symptom))
	b.WriteString("\n\n采集证据：\n")
	for _, it := range items {
		b.WriteString("### " + redactSensitive(it.Name) + "\n")
		b.WriteString("cmd: " + redactSensitive(it.Cmd) + "\n")
		if it.Error != "" {
			b.WriteString("error: " + redactSensitive(it.Error) + "\n")
		}
		b.WriteString(truncateOutput(redactSensitive(it.Output), 8000))
		b.WriteString("\n\n")
	}
	return []ChatMessage{
		{Role: "system", Content: "你是资深SRE/运维诊断助手。只基于证据推断，不要编造不存在的证据。输出清晰的中文Markdown。"},
		{Role: "user", Content: b.String()},
	}
}

// ProbeSSH validates SSH connectivity/auth with a minimal read-only command.
func ProbeSSH(ctx context.Context, cfg SSHConfig) error {
	if cfg.Port <= 0 {
		cfg.Port = 22
	}
	auths, err := sshAuthMethods(cfg.AuthType, cfg.Secret)
	if err != nil {
		return err
	}
	conf := &ssh.ClientConfig{
		User:            cfg.Username,
		Auth:            auths,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), //nolint:gosec // managed diagnostic probe
		Timeout:         10 * time.Second,
	}
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	client, err := sshDial("tcp", addr, conf)
	if err != nil {
		return domain.NewValidationError("SSH 连接失败")
	}
	defer client.Close()
	item := runSSHCommand(ctx, client, "probe", "echo omnix-probe-ok")
	if item.Error != "" {
		msg := item.Error
		if item.Output != "" {
			msg = msg + ": " + strings.TrimSpace(item.Output)
		}
		return fmt.Errorf("SSH 探测失败: %s", msg)
	}
	return nil
}

// ProbeK8s validates Kubernetes connectivity with a minimal read-only request.
func ProbeK8s(ctx context.Context, cfg K8sConfig) error {
	if strings.TrimSpace(cfg.Kubeconfig) == "" {
		return fmt.Errorf("kubeconfig 为空")
	}
	tmp, err := os.CreateTemp("", "omnix-kubeconfig-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(cfg.Kubeconfig); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()
	_ = os.Chmod(tmp.Name(), 0600)
	args := []string{"--kubeconfig", tmp.Name(), "--request-timeout=10s"}
	if strings.TrimSpace(cfg.Context) != "" {
		args = append(args, "--context", strings.TrimSpace(cfg.Context))
	}
	args = append(args, "version", "--output=json")
	item := runKubectl(ctx, "probe", args)
	if item.Error != "" {
		msg := item.Error
		if item.Output != "" {
			msg = msg + ": " + strings.TrimSpace(item.Output)
		}
		return fmt.Errorf("K8s 探测失败: %s", msg)
	}
	return nil
}
