package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"omnix/internal/diagnosis"
	"omnix/internal/sshauth"
	"omnix/internal/store"
)

func (a *App) apiDiagnosisConnections(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.connection") == nil {
		return
	}
	items, err := store.ListDiagnosisConnections()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiDiagnosisConnectionCreate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "assistant", "assistant.connection")
	if u == nil {
		return
	}
	var in struct {
		Name         string  `json:"name"`
		Type         string  `json:"type"`
		Host         string  `json:"host"`
		Port         int     `json:"port"`
		Username     string  `json:"username"`
		KubeContext  string  `json:"kube_context"`
		Secret       string  `json:"secret"`
		CredentialID int64   `json:"credential_id"`
		ResourceIDs  []int64 `json:"resource_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	id, err := store.CreateDiagnosisConnection(in.Name, in.Type, in.Host, in.Port, in.Username, in.KubeContext, in.Secret, in.CredentialID, in.ResourceIDs)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	_ = u
	writeJSON(w, http.StatusOK, map[string]any{"id": id})
}

func (a *App) apiDiagnosisConnectionDetail(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.connection") == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	c, err := store.GetDiagnosisConnection(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if c == nil {
		writeAPIError(w, http.StatusNotFound, "连接不存在")
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (a *App) apiDiagnosisConnectionUpdate(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.connection") == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var in struct {
		Name         string  `json:"name"`
		Type         string  `json:"type"`
		Host         string  `json:"host"`
		Port         int     `json:"port"`
		Username     string  `json:"username"`
		KubeContext  string  `json:"kube_context"`
		Secret       string  `json:"secret"`
		CredentialID int64   `json:"credential_id"`
		ResourceIDs  []int64 `json:"resource_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := store.UpdateDiagnosisConnection(id, in.Name, in.Type, in.Host, in.Port, in.Username, in.KubeContext, in.Secret, in.CredentialID, in.ResourceIDs); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiDiagnosisConnectionDelete(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.connection") == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err := store.DeleteDiagnosisConnection(id); err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiDiagnosisModelGet(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.model") == nil {
		return
	}
	cfg, err := store.GetDiagnosisModelConfig()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (a *App) apiDiagnosisModelPut(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.model") == nil {
		return
	}
	var in struct {
		BaseURL string `json:"base_url"`
		Model   string `json:"model"`
		APIKey  string `json:"api_key"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := store.SaveDiagnosisModelConfig(in.BaseURL, in.Model, in.APIKey); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) apiDiagnosisModelTest(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.model") == nil {
		return
	}
	var in struct {
		BaseURL string `json:"base_url"`
		Model   string `json:"model"`
		APIKey  string `json:"api_key"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	baseURL := strings.TrimSpace(in.BaseURL)
	model := strings.TrimSpace(in.Model)
	apiKey := strings.TrimSpace(in.APIKey)
	if baseURL == "" || model == "" || apiKey == "" {
		storedBase, storedModel, storedKey, err := store.GetDiagnosisModelConfigSecret()
		if err == nil {
			if baseURL == "" {
				baseURL = strings.TrimSpace(storedBase)
			}
			if model == "" {
				model = strings.TrimSpace(storedModel)
			}
			if apiKey == "" {
				apiKey = strings.TrimSpace(storedKey)
			}
		}
	}
	if baseURL == "" || model == "" {
		writeAPIError(w, http.StatusBadRequest, "模型配置不完整")
		return
	}
	if apiKey == "" {
		writeAPIError(w, http.StatusBadRequest, "模型 API Key 未配置")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := diagnosis.TestOpenAICompatible(ctx, baseURL, apiKey, model); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "模型配置测试成功"})
}

func (a *App) apiDiagnosisConnectionTest(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "assistant", "assistant.connection")
	if u == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	conn, err := store.GetDiagnosisConnection(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if conn == nil {
		writeAPIError(w, http.StatusNotFound, "连接不存在")
		return
	}
	// 可选指定目标资源（与诊断执行一致）
	var in struct {
		ResourceID *int64 `json:"resource_id"`
	}
	if r.Body != nil && r.ContentLength != 0 {
		if err := readJSON(w, r, &in); err != nil {
			// 允许空 body
		}
	}
	auth, err := store.ResolveDiagnosisConnectionAuth(conn, in.ResourceID)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if conn.Type == "ssh" && auth.AuthType == "ssh_ca_agent" {
		keyPEM, pubKey, err := sshauth.GenerateEphemeralKey()
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "生成临时密钥失败: "+err.Error())
			return
		}
		cert, err := sshauth.RequestCertificate(ctx, sshauth.SignRequest{
			CredentialID: auth.CredentialID,
			MetaJSON:     auth.CredentialMeta,
			RequestedBy:  u.Username,
		}, pubKey)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "SSH CA 签发失败: "+err.Error())
			return
		}
		auth.Secret = strings.TrimSpace(keyPEM) + "\n" + strings.TrimSpace(cert)
	}
	switch conn.Type {
	case "ssh":
		err = diagnosis.ProbeSSH(ctx, diagnosis.SSHConfig{Host: auth.Host, Port: auth.Port, Username: auth.Username, AuthType: auth.AuthType, Secret: auth.Secret})
	case "k8s":
		err = diagnosis.ProbeK8s(ctx, diagnosis.K8sConfig{Kubeconfig: auth.Secret, Context: auth.KubeContext})
	default:
		err = fmt.Errorf("不支持的连接类型")
	}
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "连接测试成功"})
}

func (a *App) apiDiagnosisRuns(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.run") == nil {
		return
	}
	items, err := store.ListDiagnosisRuns(100)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiDiagnosisRunDetail(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.run") == nil {
		return
	}
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	item, err := store.GetDiagnosisRun(id)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if item == nil {
		writeAPIError(w, http.StatusNotFound, "记录不存在")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (a *App) apiDiagnosisRunCreate(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "assistant", "assistant.run")
	if u == nil {
		return
	}
	var in struct {
		ConnectionID int64  `json:"connection_id"`
		ResourceID   *int64 `json:"resource_id"`
		Symptom      string `json:"symptom"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := store.ValidateDiagnosisSymptom(in.Symptom); err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	conn, err := store.GetDiagnosisConnection(in.ConnectionID)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if conn == nil {
		writeAPIError(w, http.StatusBadRequest, "连接不存在")
		return
	}
	auth, err := store.ResolveDiagnosisConnectionAuth(conn, in.ResourceID)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	baseURL, model, apiKey, err := store.GetDiagnosisModelConfigSecret()
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	if conn.Type == "ssh" && auth.AuthType == "ssh_ca_agent" {
		keyPEM, pubKey, err := sshauth.GenerateEphemeralKey()
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "生成临时密钥失败: "+err.Error())
			return
		}
		cert, err := sshauth.RequestCertificate(ctx, sshauth.SignRequest{
			CredentialID: auth.CredentialID,
			MetaJSON:     auth.CredentialMeta,
			RequestedBy:  u.Username,
		}, pubKey)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "SSH CA 签发失败: "+err.Error())
			return
		}
		auth.Secret = strings.TrimSpace(keyPEM) + "\n" + strings.TrimSpace(cert)
	}
	resourceID := in.ResourceID
	if auth.Resource != nil {
		rid := auth.Resource.ID
		resourceID = &rid
	}
	runID, err := store.CreateDiagnosisRun(in.ConnectionID, resourceID, u.Username, in.Symptom)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}

	var items []diagnosis.EvidenceItem
	switch conn.Type {
	case "ssh":
		items = diagnosis.CollectSSH(ctx, diagnosis.SSHConfig{Host: auth.Host, Port: auth.Port, Username: auth.Username, AuthType: auth.AuthType, Secret: auth.Secret})
	case "k8s":
		items = diagnosis.CollectK8s(ctx, diagnosis.K8sConfig{Kubeconfig: auth.Secret, Context: auth.KubeContext})
	default:
		items = []diagnosis.EvidenceItem{{Name: "config", Cmd: "", Error: "不支持的连接类型"}}
	}
	evidence := store.MarshalEvidence(items)
	resourceContext := ""
	if auth.Resource != nil {
		resourceContext = auth.Resource.Name
		ip := strings.TrimSpace(auth.Resource.IP)
		if ip == "" {
			ip = strings.TrimSpace(auth.Resource.PrivateIP)
		}
		if ip != "" {
			resourceContext += " (" + ip + ")"
		}
	}
	report, err := diagnosis.CallOpenAICompatible(ctx, baseURL, apiKey, model, diagnosis.BuildPrompt(in.Symptom, items, resourceContext))
	status := "success"
	errMsg := ""
	if err != nil {
		status = "failed"
		errMsg = err.Error()
	}
	_ = store.FinishDiagnosisRun(runID, evidence, report, model, status, errMsg)
	result, _ := store.GetDiagnosisRun(runID)
	if result == nil {
		writeJSON(w, http.StatusOK, map[string]any{"id": runID, "status": status, "report": report, "error": errMsg})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type diagnosisCredentialOption struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	AuthType string `json:"auth_type"`
	Username string `json:"username,omitempty"`
	Port     int    `json:"port,omitempty"`
}

func (a *App) apiDiagnosisCredentialOptions(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "assistant", "assistant.connection") == nil {
		return
	}
	filterType := r.URL.Query().Get("type")
	items, err := store.ListReleaseCredentials()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	out := make([]diagnosisCredentialOption, 0, len(items))
	for _, it := range items {
		if filterType != "" && it.Type != filterType {
			continue
		}
		out = append(out, diagnosisCredentialOption{ID: it.ID, Name: it.Name, Type: it.Type, AuthType: it.AuthType, Username: it.Username, Port: it.Port})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
