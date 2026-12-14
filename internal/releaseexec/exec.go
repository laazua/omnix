package releaseexec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"omnix/internal/domain"
	"omnix/internal/store"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var safeName = regexp.MustCompile(`^[a-zA-Z0-9./_~][a-zA-Z0-9._:/~@-]{0,200}$`)
var safeSimple = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,100}$`)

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
	logText, runErr := runTask(*task)
	status := "success"
	if runErr != nil {
		status = "failed"
		if logText != "" {
			logText += "\n"
		}
		logText += "ERROR: " + runErr.Error()
	}
	if len(logText) > 256000 {
		logText = logText[:256000] + "\n...(truncated)"
	}
	_ = store.FinishReleaseTask(taskID, status, logText)
}

func runTask(task domain.ReleaseTask) (string, error) {
	var cfg map[string]any
	_ = json.Unmarshal([]byte(task.Config), &cfg)
	switch task.Type {
	case "ansible_host":
		return runAnsible(task, cfg)
	case "kubernetes":
		return runKubernetes(task, cfg)
	default:
		return "", fmt.Errorf("不支持的发布类型")
	}
}

func str(m map[string]any, k string) string {
	v, _ := m[k].(string)
	return strings.TrimSpace(v)
}

func inventoryEscape(v string) string {
	r := strings.NewReplacer(`\\`, `\\\\`, `'`, `\\'`, `"`, `\\"`, ` `, `\\ `, `\t`, `\\t`, `\n`, `\\n`, `\r`, `\\r`)
	return r.Replace(v)
}

func runAnsible(task domain.ReleaseTask, cfg map[string]any) (string, error) {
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
	resID := task.ResourceID
	if resID <= 0 {
		// allow resource_id in config
		if v, ok := cfg["resource_id"].(float64); ok {
			resID = int64(v)
		}
	}
	res, err := store.GetResource(resID)
	if err != nil || res == nil {
		return "", fmt.Errorf("目标主机不存在")
	}
	host := strings.TrimSpace(res.IP)
	if host == "" {
		host = strings.TrimSpace(res.PrivateIP)
	}
	if host == "" {
		return "", fmt.Errorf("目标主机没有可用 IP")
	}
	playbook := str(cfg, "playbook")
	if playbook == "" || !safeName.MatchString(playbook) {
		return "", fmt.Errorf("playbook 路径无效")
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
	// validate json
	var tmp any
	if err := json.Unmarshal([]byte(extraVars), &tmp); err != nil {
		return "", fmt.Errorf("extra_vars 必须是 JSON")
	}

	dir, err := os.MkdirTemp("", "omnix-ansible-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)

	authLine := ""
	if strings.Contains(secret, "PRIVATE KEY-----") {
		keyPath := filepath.Join(dir, "id_key")
		if err := os.WriteFile(keyPath, []byte(strings.TrimSpace(secret)+"\n"), 0600); err != nil {
			return "", err
		}
		authLine = fmt.Sprintf("ansible_ssh_private_key_file=%s", keyPath)
	} else {
		// 密码认证：写入临时 inventory（0600，执行后删除）
		authLine = "ansible_password=" + inventoryEscape(secret)
	}
	inventory := fmt.Sprintf("[targets]\n%s ansible_user=%s ansible_port=%d %s ansible_ssh_common_args='-o StrictHostKeyChecking=no'\n", host, cred.Username, cred.Port, authLine)
	invPath := filepath.Join(dir, "inventory.ini")
	if err := os.WriteFile(invPath, []byte(inventory), 0600); err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, ansibleBin, "-i", invPath, playbook, "--extra-vars", extraVars)
	cmd.Env = os.Environ()
	if pythonPath != "" {
		cmd.Env = append(cmd.Env, "PYTHONPATH="+pythonPath)
	}
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err = cmd.Run()
	out := buf.String()
	if ctx.Err() == context.DeadlineExceeded {
		return out, fmt.Errorf("执行超时")
	}
	return out, err
}

func runKubernetes(task domain.ReleaseTask, cfg map[string]any) (string, error) {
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
	cmd := exec.CommandContext(ctx, kubectlBin, "--kubeconfig", kubePath, "-n", namespace, "set", "image", target, containerArg)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err = cmd.Run()
	out := buf.String()
	if ctx.Err() == context.DeadlineExceeded {
		return out, fmt.Errorf("执行超时")
	}
	return out, err
}
