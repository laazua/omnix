package releaseexec

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var safeName = regexp.MustCompile(`^[a-zA-Z0-9./_~][a-zA-Z0-9._:/~@-]{0,200}$`)
var safeSimple = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,100}$`)

type logSink struct {
	taskID int64
	runID  int64
	mu     sync.Mutex
	buf    strings.Builder
	last   time.Time
}

func (l *logSink) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.buf.Write(p)
	if time.Since(l.last) >= 1*time.Second || l.buf.Len() >= 4096 {
		l.flushLocked()
	}
	return len(p), nil
}

func (l *logSink) flushLocked() {
	if l.buf.Len() == 0 {
		return
	}
	chunk := l.buf.String()
	l.buf.Reset()
	l.last = time.Now()
	_ = store.AppendReleaseTaskRunLog(l.taskID, l.runID, chunk)
}

func (l *logSink) Flush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.flushLocked()
}

func (l *logSink) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	// final text comes from DB; this is fallback
	return ""
}

func Run(taskID int64) {
	task, err := store.GetReleaseTask(taskID)
	if err != nil || task == nil {
		_ = store.FinishReleaseTask(taskID, "failed", "任务不存在: "+fmt.Sprint(err))
		return
	}
	ok, err := store.MarkReleaseTaskRunning(taskID)
	if err != nil || !ok {
		return
	}
	runID, _ := store.CreateReleaseTaskRun(taskID, task.Name, task.CreatedBy)
	sink := &logSink{taskID: taskID, runID: runID, last: time.Now()}
	logText, runErr := runTask(*task, sink)
	sink.Flush()
	// ensure final log includes captured tail
	if strings.TrimSpace(logText) == "" {
		// read back from task
		if t2, err2 := store.GetReleaseTask(taskID); err2 == nil && t2 != nil {
			logText = t2.LogText
		}
	}
	status := "success"
	if runErr != nil {
		status = "failed"
		if logText != "" && !strings.HasSuffix(logText, "\n") {
			logText += "\n"
		}
		logText += "ERROR: " + runErr.Error()
	}
	if len(logText) > 256000 {
		logText = logText[:256000] + "\n...(truncated)"
	}
	_ = store.FinishReleaseTaskRun(taskID, runID, status, logText)
}

func runTask(task domain.ReleaseTask, sink *logSink) (string, error) {
	var cfg map[string]any
	_ = json.Unmarshal([]byte(task.Config), &cfg)
	switch task.Type {
	case "ansible_host":
		return runAnsible(task, cfg, sink)
	case "kubernetes":
		return runKubernetes(task, cfg, sink)
	default:
		return "", fmt.Errorf("不支持的发布类型")
	}
}

func str(m map[string]any, k string) string {
	v, _ := m[k].(string)
	return strings.TrimSpace(v)
}

func inventoryEscape(v string) string {
	r := strings.NewReplacer(`\`, `\\`, `'`, `\'`, `"`, `\"`, ` `, `\ `, "\t", `\t`, "\n", `\n`, "\r", `\r`)
	return r.Replace(v)
}

func splitKeyAndCert(secret string) (string, string) {
	s := strings.TrimSpace(secret)
	key := s
	cert := ""
	// PEM 格式证书块
	if strings.Contains(s, "-----BEGIN") && strings.Contains(s, "CERTIFICATE-----") {
		var keyParts, certParts []string
		rest := s
		for {
			start := strings.Index(rest, "-----BEGIN ")
			if start < 0 {
				left := strings.TrimSpace(rest)
				if left != "" {
					keyParts = append(keyParts, left)
				}
				break
			}
			if start > 0 {
				left := strings.TrimSpace(rest[:start])
				if left != "" {
					keyParts = append(keyParts, left)
				}
			}
			endMarkerIdx := strings.Index(rest[start:], "-----END ")
			if endMarkerIdx < 0 {
				keyParts = append(keyParts, strings.TrimSpace(rest[start:]))
				break
			}
			endMarkerIdx = start + endMarkerIdx
			afterEndPrefix := rest[endMarkerIdx+len("-----END "):]
			closeIdx := strings.Index(afterEndPrefix, "-----")
			if closeIdx < 0 {
				keyParts = append(keyParts, strings.TrimSpace(rest[start:]))
				break
			}
			blockEnd := endMarkerIdx + len("-----END ") + closeIdx + len("-----")
			block := strings.TrimSpace(rest[start:blockEnd])
			rest = rest[blockEnd:]
			if strings.Contains(block, "CERTIFICATE-----") {
				certParts = append(certParts, block)
			} else {
				keyParts = append(keyParts, block)
			}
		}
		if len(keyParts) > 0 {
			key = strings.Join(keyParts, "\n")
		}
		if len(certParts) > 0 {
			cert = strings.Join(certParts, "\n")
		}
		return strings.TrimSpace(key), strings.TrimSpace(cert)
	}
	// OpenSSH 单行证书格式（ssh-xxx-cert-v01@openssh.com AAAA...）
	var keyLines, certLines []string
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.Contains(t, "-cert-v01@openssh.com ") || strings.HasPrefix(t, "@cert-authority ") {
			certLines = append(certLines, t)
		} else {
			keyLines = append(keyLines, line)
		}
	}
	if len(certLines) > 0 && len(keyLines) > 0 {
		return strings.TrimSpace(strings.Join(keyLines, "\n")), strings.TrimSpace(strings.Join(certLines, "\n"))
	}
	return s, ""
}

func runCmd(ctx context.Context, name string, args []string, env []string, sink *logSink) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if len(env) > 0 {
		cmd.Env = env
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	var all bytes.Buffer
	mw := io.MultiWriter(&all, sink)
	if err := cmd.Start(); err != nil {
		return "", err
	}
	var wg sync.WaitGroup
	copyFn := func(r io.Reader) {
		defer wg.Done()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			_, _ = mw.Write(append(sc.Bytes(), '\n'))
		}
		if err := sc.Err(); err != nil {
			// fallback copy
			_, _ = io.Copy(mw, r)
		}
	}
	wg.Add(2)
	go copyFn(stdout)
	go copyFn(stderr)
	wg.Wait()
	err = cmd.Wait()
	out := all.String()
	if ctx.Err() == context.DeadlineExceeded {
		return out, fmt.Errorf("执行超时")
	}
	return out, err
}

type ansibleTarget struct {
	ResourceID int64
	Name       string
	Host       string
}

func normalizeReleaseIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, v := range ids {
		if v <= 0 {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

func releaseTaskResourceIDs(task domain.ReleaseTask, cfg map[string]any) []int64 {
	ids := normalizeReleaseIDs(task.ResourceIDs)
	if len(ids) > 0 {
		return ids
	}
	if task.ResourceID > 0 {
		return []int64{task.ResourceID}
	}
	if v, ok := cfg["resource_id"].(float64); ok && int64(v) > 0 {
		return []int64{int64(v)}
	}
	if arr, ok := cfg["resource_ids"].([]any); ok {
		raw := make([]int64, 0, len(arr))
		for _, x := range arr {
			n, ok := x.(float64)
			if ok {
				raw = append(raw, int64(n))
			}
		}
		return normalizeReleaseIDs(raw)
	}
	return nil
}

func buildAnsibleInventory(targets []ansibleTarget, username string, port int, authLine string) string {
	var b strings.Builder
	b.WriteString("[targets]\n")
	for _, t := range targets {
		fmt.Fprintf(&b, "%s ansible_user=%s ansible_port=%d %s ansible_ssh_common_args='-o StrictHostKeyChecking=no'\n", t.Host, username, port, authLine)
	}
	return b.String()
}

func loadAnsibleTargets(task domain.ReleaseTask, cfg map[string]any) ([]ansibleTarget, error) {
	ids := releaseTaskResourceIDs(task, cfg)
	if len(ids) == 0 {
		return nil, fmt.Errorf("缺少目标主机")
	}
	targets := make([]ansibleTarget, 0, len(ids))
	for _, id := range ids {
		res, err := store.GetResource(id)
		if err != nil || res == nil {
			return nil, fmt.Errorf("目标主机不存在: %d", id)
		}
		host := strings.TrimSpace(res.IP)
		if host == "" {
			host = strings.TrimSpace(res.PrivateIP)
		}
		if host == "" {
			return nil, fmt.Errorf("目标主机没有可用 IP: %s(%d)", strings.TrimSpace(res.Name), id)
		}
		targets = append(targets, ansibleTarget{ResourceID: id, Name: strings.TrimSpace(res.Name), Host: host})
	}
	return targets, nil
}

func isPlaybookFileName(name string) bool {
	return ValidatePlaybookName(name) == nil
}

func resolveAnsiblePlaybook(cfg map[string]any, dir string) (string, error) {
	mode := strings.TrimSpace(str(cfg, "playbook_mode"))
	content := str(cfg, "playbook_content")
	playbook := str(cfg, "playbook")
	if mode == "" {
		if strings.TrimSpace(content) != "" {
			mode = "inline"
		} else if isPlaybookFileName(playbook) {
			mode = "file"
		} else {
			mode = "path"
		}
	}
	switch mode {
	case "inline":
		if strings.TrimSpace(content) == "" {
			return "", fmt.Errorf("playbook_content 不能为空")
		}
		if len([]byte(content)) > 256*1024 {
			return "", fmt.Errorf("playbook_content 超过大小上限(256KB)")
		}
		p := filepath.Join(dir, "playbook.yml")
		if err := os.WriteFile(p, []byte(content), 0600); err != nil {
			return "", err
		}
		return p, nil
	case "file":
		p, err := ResolvePlaybookPath(playbook)
		if err != nil {
			return "", err
		}
		if _, err := os.Stat(p); err != nil {
			if os.IsNotExist(err) {
				return "", fmt.Errorf("playbook 文件不存在: %s", filepath.Base(playbook))
			}
			return "", err
		}
		return p, nil
	case "path":
		if isPlaybookFileName(playbook) {
			p, err := ResolvePlaybookPath(playbook)
			if err != nil {
				return "", err
			}
			if _, err := os.Stat(p); err != nil {
				if os.IsNotExist(err) {
					return "", fmt.Errorf("playbook 文件不存在: %s", filepath.Base(playbook))
				}
				return "", err
			}
			return p, nil
		}
		if playbook == "" || !safeName.MatchString(playbook) {
			return "", fmt.Errorf("playbook 路径无效")
		}
		return playbook, nil
	default:
		return "", fmt.Errorf("playbook_mode 无效")
	}
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func caSignTimeout() time.Duration {
	sec := 30
	if v := strings.TrimSpace(os.Getenv("OMNIX_CA_SIGN_TIMEOUT_SECONDS")); v != "" {
		var n int
		_, err := fmt.Sscanf(v, "%d", &n)
		if err == nil && n > 0 && n <= 600 {
			sec = n
		}
	}
	return time.Duration(sec) * time.Second
}

func parseSSHCAMeta(metaJSON string) (store.SSHCAMeta, error) {
	var m store.SSHCAMeta
	if err := json.Unmarshal([]byte(metaJSON), &m); err != nil {
		return m, fmt.Errorf("凭证CA元数据无效")
	}
	if m.CAMode != "user" && m.CAMode != "host" {
		return m, fmt.Errorf("凭证CA模式无效")
	}
	if len(m.Principals) == 0 {
		return m, fmt.Errorf("凭证CA principals 为空")
	}
	if m.TTLSeconds <= 0 {
		m.TTLSeconds = 600
	}
	return m, nil
}

func requestSSHCertificate(task domain.ReleaseTask, cred *domain.ReleaseCredential, sink *logSink, pubKey string) (string, error) {
	meta, err := parseSSHCAMeta(cred.Meta)
	if err != nil {
		return "", err
	}
	reqID := fmt.Sprintf("sr-%d-%d-%s", task.ID, time.Now().Unix(), randomHex(4))
	expiresAt := time.Now().UTC().Add(caSignTimeout() + 10*time.Second).Format(time.RFC3339)
	err = store.CreateReleaseSignRequest(store.ReleaseSignRequest{
		RequestID:    reqID,
		TaskID:       task.ID,
		TaskRunID:    sink.runID,
		CredentialID: cred.ID,
		Mode:         meta.CAMode,
		PublicKey:    strings.TrimSpace(pubKey),
		Principals:   meta.Principals,
		TTLSeconds:   meta.TTLSeconds,
		Status:       "pending",
		RequestedBy:  task.CreatedBy,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		return "", fmt.Errorf("创建签发请求失败: %v", err)
	}
	sink.Write([]byte(fmt.Sprintf("ca-sign: request_id=%s mode=%s ttl=%ds principals=%v\n", reqID, meta.CAMode, meta.TTLSeconds, meta.Principals)))
	deadline := time.Now().Add(caSignTimeout())
	for time.Now().Before(deadline) {
		r, err := store.GetReleaseSignRequest(reqID)
		if err != nil {
			return "", fmt.Errorf("查询签发请求失败: %v", err)
		}
		if r == nil {
			return "", fmt.Errorf("签发请求不存在")
		}
		switch r.Status {
		case "signed":
			cert := strings.TrimSpace(r.CertPEM)
			if cert == "" {
				return "", fmt.Errorf("签发结果缺少证书")
			}
			// basic validation: must look like an ssh cert line
			if !strings.Contains(cert, "-cert-v01@openssh.com") && !strings.Contains(cert, "CERTIFICATE") {
				return "", fmt.Errorf("签发证书格式无效")
			}
			return cert, nil
		case "denied", "error":
			msg := strings.TrimSpace(r.ErrorText)
			if msg == "" {
				msg = r.Status
			}
			return "", fmt.Errorf("签发失败: %s", msg)
		case "expired":
			return "", fmt.Errorf("签发请求已过期")
		}
		time.Sleep(1 * time.Second)
	}
	_ = store.ExpireReleaseSignRequest(reqID)
	return "", fmt.Errorf("签发超时")
}

type ansibleAuthPreparer func(task domain.ReleaseTask, cred *domain.ReleaseCredential, secret, dir string, sink *logSink) (string, error)

func prepareAnsibleAuth(task domain.ReleaseTask, cred *domain.ReleaseCredential, secret, dir string, sink *logSink) (string, error) {
	authType := strings.TrimSpace(cred.AuthType)
	if authType == "" { // 兼容旧数据
		if strings.Contains(secret, "PRIVATE KEY-----") {
			authType = "private_key"
		} else {
			authType = "password"
		}
	}
	preparers := map[string]ansibleAuthPreparer{
		"password": func(_ domain.ReleaseTask, _ *domain.ReleaseCredential, secret, _ string, _ *logSink) (string, error) {
			return "ansible_password=" + inventoryEscape(secret), nil
		},
		"private_key": prepareAnsibleKeyAuth,
		"ssh_cert":    prepareAnsibleKeyAuth,
		"ssh_ca_agent": func(task domain.ReleaseTask, cred *domain.ReleaseCredential, _ string, dir string, sink *logSink) (string, error) {
			keyPath := filepath.Join(dir, "id_key")
			gen := exec.CommandContext(context.Background(), "ssh-keygen", "-t", "ed25519", "-N", "", "-f", keyPath, "-C", "omnix-ca")
			if out, err := gen.CombinedOutput(); err != nil {
				return "", fmt.Errorf("生成临时密钥失败: %v: %s", err, strings.TrimSpace(string(out)))
			}
			pub, err := os.ReadFile(keyPath + ".pub")
			if err != nil {
				return "", fmt.Errorf("读取临时公钥失败: %v", err)
			}
			cert, err := requestSSHCertificate(task, cred, sink, string(pub))
			if err != nil {
				return "", err
			}
			if err := os.WriteFile(keyPath+"-cert.pub", []byte(strings.TrimSpace(cert)+"\n"), 0600); err != nil {
				return "", err
			}
			return fmt.Sprintf("ansible_ssh_private_key_file=%s", keyPath), nil
		},
	}
	fn, ok := preparers[authType]
	if !ok {
		return "", fmt.Errorf("不支持的 SSH 认证方式")
	}
	return fn(task, cred, secret, dir, sink)
}

func prepareAnsibleKeyAuth(_ domain.ReleaseTask, _ *domain.ReleaseCredential, secret, dir string, _ *logSink) (string, error) {
	keyPath := filepath.Join(dir, "id_key")
	keyContent, certContent := splitKeyAndCert(secret)
	if err := os.WriteFile(keyPath, []byte(strings.TrimSpace(keyContent)+"\n"), 0600); err != nil {
		return "", err
	}
	if certContent != "" {
		if err := os.WriteFile(keyPath+"-cert.pub", []byte(strings.TrimSpace(certContent)+"\n"), 0600); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("ansible_ssh_private_key_file=%s", keyPath), nil
}

func runAnsible(task domain.ReleaseTask, cfg map[string]any, sink *logSink) (string, error) {
	cred, err := store.GetReleaseCredential(task.CredentialID)
	if err != nil || cred == nil {
		return "", fmt.Errorf("凭证不存在")
	}
	if cred.Type != "ssh" {
		return "", fmt.Errorf("凭证类型不匹配")
	}
	secret, err := store.GetReleaseCredentialSecret(task.CredentialID)
	if err != nil {
		return "", fmt.Errorf("读取凭证失败: %v", err)
	}
	targets, err := loadAnsibleTargets(task, cfg)
	if err != nil {
		return "", err
	}
	ansibleBin := str(cfg, "ansible_bin")
	if ansibleBin == "" {
		ansibleBin = "ansible-playbook"
	}
	if !safeName.MatchString(ansibleBin) {
		return "", fmt.Errorf("ansible 执行路径无效")
	}
	pythonPath := str(cfg, "pythonpath")
	if pythonPath != "" && !safeName.MatchString(pythonPath) {
		return "", fmt.Errorf("PYTHONPATH 无效")
	}
	extraVars := str(cfg, "extra_vars")
	if extraVars == "" {
		extraVars = "{}"
	}
	var tmp any
	if err := json.Unmarshal([]byte(extraVars), &tmp); err != nil {
		return "", fmt.Errorf("extra_vars 必须是 JSON")
	}

	dir, err := os.MkdirTemp("", "omnix-ansible-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)

	playbookArg, err := resolveAnsiblePlaybook(cfg, dir)
	if err != nil {
		return "", err
	}

	authLine, err := prepareAnsibleAuth(task, cred, secret, dir, sink)
	if err != nil {
		return "", err
	}
	inventory := buildAnsibleInventory(targets, cred.Username, cred.Port, authLine)
	invPath := filepath.Join(dir, "inventory.ini")
	if err := os.WriteFile(invPath, []byte(inventory), 0600); err != nil {
		return "", err
	}

	names := make([]string, 0, len(targets))
	for _, t := range targets {
		names = append(names, fmt.Sprintf("%s(%s)", t.Name, t.Host))
	}
	header := "targets: " + strings.Join(names, ", ") + "\n"
	sink.Write([]byte(header))

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	env := os.Environ()
	if pythonPath != "" {
		env = append(env, "PYTHONPATH="+pythonPath)
	}
	out, err := runCmd(ctx, ansibleBin, []string{"-i", invPath, playbookArg, "--extra-vars", extraVars}, env, sink)
	return header + out, err
}

func runKubernetes(task domain.ReleaseTask, cfg map[string]any, sink *logSink) (string, error) {
	cred, err := store.GetReleaseCredential(task.CredentialID)
	if err != nil || cred == nil {
		return "", fmt.Errorf("凭证不存在")
	}
	if cred.Type != "kubernetes" {
		return "", fmt.Errorf("凭证类型不匹配")
	}
	secret, err := store.GetReleaseCredentialSecret(task.CredentialID)
	if err != nil {
		return "", fmt.Errorf("读取凭证失败: %v", err)
	}
	namespace := str(cfg, "namespace")
	deployment := str(cfg, "deployment")
	container := str(cfg, "container")
	image := str(cfg, "image")
	tag := str(cfg, "tag")
	kubectlBin := str(cfg, "kubectl_bin")
	if kubectlBin == "" {
		kubectlBin = "kubectl"
	}
	if !safeName.MatchString(kubectlBin) {
		return "", fmt.Errorf("kubectl 执行路径无效")
	}
	if namespace == "" {
		namespace = "default"
	}
	for k, v := range map[string]string{"namespace": namespace, "deployment": deployment, "container": container, "image": image, "tag": tag} {
		if !safeSimple.MatchString(v) && !(k == "image" && safeName.MatchString(v)) {
			return "", fmt.Errorf("%s 参数无效", k)
		}
	}
	dir, err := os.MkdirTemp("", "omnix-k8s-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	kubePath := filepath.Join(dir, "kubeconfig")
	if err := os.WriteFile(kubePath, []byte(secret), 0600); err != nil {
		return "", err
	}
	target := fmt.Sprintf("deployment/%s", deployment)
	imageRef := image + ":" + tag
	containerArg := fmt.Sprintf("%s=%s", container, imageRef)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return runCmd(ctx, kubectlBin, []string{"--kubeconfig", kubePath, "-n", namespace, "set", "image", target, containerArg}, os.Environ(), sink)
}
