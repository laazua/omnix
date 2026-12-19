package releaseexec

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"omnix/internal/domain"
	"omnix/internal/sshauth"
	"omnix/internal/store"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

var safeName = regexp.MustCompile(`^[a-zA-Z0-9./_~][a-zA-Z0-9._:/~@-]{0,200}$`)
var safeSimple = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,100}$`)
var safeHelmChart = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@+\-]{0,511}$`)
var safeHelmVersion = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+\-]{0,127}$`)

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

func Run(taskID int64, actor string) {
	run(taskID, actor, false)
}

// RunMarked executes a task that has already been atomically marked running.
func RunMarked(taskID int64, actor string) {
	run(taskID, actor, true)
}

func run(taskID int64, actor string, alreadyMarked bool) {
	task, err := store.GetReleaseTask(taskID)
	if err != nil || task == nil {
		_ = store.FinishReleaseTask(taskID, "failed", "任务不存在: "+fmt.Sprint(err))
		return
	}
	if !alreadyMarked {
		ok, err := store.MarkReleaseTaskRunning(taskID)
		if err != nil || !ok {
			return
		}
	}
	if strings.TrimSpace(actor) == "" {
		actor = task.CreatedBy
	}
	runID, _ := store.CreateReleaseTaskRun(taskID, task.Name, actor)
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
	case "helm":
		return runHelm(task, cfg, sink)
	case "ansible_role":
		return runAnsibleRole(task, cfg, sink)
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
	return sshauth.SplitKeyAndCert(secret)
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

func requestSSHCertificate(task domain.ReleaseTask, cred *domain.ReleaseCredential, sink *logSink, pubKey string) (string, error) {
	return sshauth.RequestCertificate(context.Background(), sshauth.SignRequest{
		TaskID:       task.ID,
		TaskRunID:    sink.runID,
		CredentialID: cred.ID,
		MetaJSON:     cred.Meta,
		RequestedBy:  task.CreatedBy,
		Logf:         func(line string) { sink.Write([]byte(line)) },
	}, pubKey)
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

func prepareGitAuth(cred *domain.ReleaseCredential, secret, dir string) (func([]string) []string, error) {
	if cred == nil {
		return func(env []string) []string { return env }, nil
	}
	if cred.Type != "external" {
		return nil, fmt.Errorf("仓库凭证类型不匹配")
	}
	switch cred.AuthType {
	case "ssh_key":
		keyPath := filepath.Join(dir, "repo_id")
		if err := os.WriteFile(keyPath, []byte(strings.TrimSpace(secret)+"\n"), 0600); err != nil {
			return nil, err
		}
		sshCmd := fmt.Sprintf("ssh -i %s -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile=%s", keyPath, filepath.Join(dir, "known_hosts"))
		return func(env []string) []string { return append(env, "GIT_SSH_COMMAND="+sshCmd, "GIT_TERMINAL_PROMPT=0") }, nil
	case "token", "basic":
		ask := filepath.Join(dir, "git-askpass.sh")
		username := strings.TrimSpace(cred.Username)
		if username == "" {
			username = "oauth2"
		}
		script := "#!/bin/sh\ncase \"$1\" in\n*Username*) printf '%s' \"$GIT_OMNIX_USER\" ;;\n*) printf '%s' \"$GIT_OMNIX_SECRET\" ;;\nesac\n"
		if err := os.WriteFile(ask, []byte(script), 0700); err != nil {
			return nil, err
		}
		return func(env []string) []string {
			return append(env, "GIT_ASKPASS="+ask, "GIT_OMNIX_USER="+username, "GIT_OMNIX_SECRET="+secret, "GIT_TERMINAL_PROMPT=0")
		}, nil
	default:
		return nil, fmt.Errorf("不支持的仓库凭证认证方式")
	}
}

func runAnsibleRole(task domain.ReleaseTask, cfg map[string]any, sink *logSink) (string, error) {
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
	repoURL := str(cfg, "repo_url")
	ref := str(cfg, "ref")
	roleName := str(cfg, "role_name")
	ansibleBin := str(cfg, "ansible_bin")
	pythonPath := str(cfg, "pythonpath")
	extraVars := str(cfg, "extra_vars")
	repoCredID := int64(0)
	if v, ok := cfg["repo_credential_id"].(float64); ok {
		repoCredID = int64(v)
	}
	if ansibleBin == "" {
		ansibleBin = "ansible-playbook"
	}
	if extraVars == "" {
		extraVars = "{}"
	}
	// defensive validation
	if repoURL == "" || strings.HasPrefix(repoURL, "-") || strings.ContainsAny(repoURL, " \t\r\n") {
		return "", fmt.Errorf("repo_url 参数无效")
	}
	if ref == "" || strings.HasPrefix(ref, "-") || strings.Contains(ref, "..") || strings.ContainsAny(ref, " \t\r\n") {
		return "", fmt.Errorf("ref 参数无效")
	}
	if !safeSimple.MatchString(roleName) {
		return "", fmt.Errorf("role_name 参数无效")
	}
	if !safeName.MatchString(ansibleBin) {
		return "", fmt.Errorf("ansible 执行路径无效")
	}
	if pythonPath != "" && !safeName.MatchString(pythonPath) {
		return "", fmt.Errorf("PYTHONPATH 无效")
	}
	var extra any
	if err := json.Unmarshal([]byte(extraVars), &extra); err != nil {
		return "", fmt.Errorf("extra_vars 必须是 JSON")
	}
	extraMap, ok := extra.(map[string]any)
	if !ok {
		return "", fmt.Errorf("extra_vars 必须是 JSON 对象")
	}

	dir, err := os.MkdirTemp("", "omnix-ansible-role-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)

	var repoCred *domain.ReleaseCredential
	var repoSecret string
	if repoCredID > 0 {
		repoCred, err = store.GetReleaseCredential(repoCredID)
		if err != nil || repoCred == nil {
			return "", fmt.Errorf("仓库凭证不存在")
		}
		repoSecret, err = store.GetReleaseCredentialSecret(repoCredID)
		if err != nil {
			return "", fmt.Errorf("读取仓库凭证失败: %v", err)
		}
	}
	env := os.Environ()
	authEnv, err := prepareGitAuth(repoCred, repoSecret, dir)
	if err != nil {
		return "", err
	}
	env = authEnv(env)
	repoDir := filepath.Join(dir, "repo")
	sink.Write([]byte(fmt.Sprintf("repo: %s\nref: %s\nrole: %s\n", repoURL, ref, roleName)))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	cloneOut, err := runCmd(ctx, "git", []string{"clone", "--depth", "1", "--branch", ref, repoURL, repoDir}, env, sink)
	cancel()
	if err != nil {
		return cloneOut, fmt.Errorf("拉取仓库失败: %v", err)
	}

	playbook := map[string]any{"hosts": "all", "become": false, "roles": []any{roleName}}
	if len(extraMap) > 0 {
		playbook["vars"] = extraMap
	}
	pbBytes, err := json.Marshal([]any{playbook})
	if err != nil {
		return "", err
	}
	// convert to yaml
	var y any
	if err := json.Unmarshal(pbBytes, &y); err != nil {
		return "", err
	}
	yamlBytes, err := yaml.Marshal(y)
	if err != nil {
		return "", err
	}
	playbookPath := filepath.Join(dir, "playbook.yml")
	if err := os.WriteFile(playbookPath, yamlBytes, 0600); err != nil {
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

	runEnv := os.Environ()
	if pythonPath != "" {
		runEnv = append(runEnv, "PYTHONPATH="+pythonPath)
	}
	runCtx, runCancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer runCancel()
	out, err := runCmd(runCtx, ansibleBin, []string{"-i", invPath, playbookPath, "--extra-vars", extraVars}, runEnv, sink)
	return cloneOut + header + out, err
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

func runHelm(task domain.ReleaseTask, cfg map[string]any, sink *logSink) (string, error) {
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
	releaseName := str(cfg, "release_name")
	chart := str(cfg, "chart")
	namespace := str(cfg, "namespace")
	chartVersion := str(cfg, "chart_version")
	valuesYAML, _ := cfg["values_yaml"].(string)
	helmBin := str(cfg, "helm_bin")
	if helmBin == "" {
		helmBin = "helm"
	}
	if namespace == "" {
		namespace = "default"
	}
	if !safeSimple.MatchString(releaseName) {
		return "", fmt.Errorf("release_name 参数无效")
	}
	if chart == "" || strings.HasPrefix(chart, "-") || !safeHelmChart.MatchString(chart) || strings.ContainsAny(chart, " \t\r\n") {
		return "", fmt.Errorf("chart 参数无效")
	}
	if !safeSimple.MatchString(namespace) {
		return "", fmt.Errorf("namespace 参数无效")
	}
	if chartVersion != "" && !safeHelmVersion.MatchString(chartVersion) {
		return "", fmt.Errorf("chart_version 参数无效")
	}
	if !safeName.MatchString(helmBin) {
		return "", fmt.Errorf("helm_bin 参数无效")
	}
	dir, err := os.MkdirTemp("", "omnix-helm-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	kubePath := filepath.Join(dir, "kubeconfig")
	if err := os.WriteFile(kubePath, []byte(secret), 0600); err != nil {
		return "", err
	}
	args := []string{"--kubeconfig", kubePath, "-n", namespace, "upgrade", "--install", releaseName, chart}
	if chartVersion != "" {
		args = append(args, "--version", chartVersion)
	}
	if strings.TrimSpace(valuesYAML) != "" {
		valuesPath := filepath.Join(dir, "values.yaml")
		if err := os.WriteFile(valuesPath, []byte(valuesYAML), 0600); err != nil {
			return "", err
		}
		args = append(args, "-f", valuesPath)
	}
	sink.Write([]byte(fmt.Sprintf("helm release: %s\nchart: %s\nnamespace: %s\n", releaseName, chart, namespace)))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return runCmd(ctx, helmBin, args, os.Environ(), sink)
}
