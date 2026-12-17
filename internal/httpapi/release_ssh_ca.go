package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"omnix/internal/sshauth"
	"omnix/internal/store"
)

type sshCATrustTargetResult struct {
	ResourceID int64  `json:"resource_id"`
	Name       string `json:"name"`
	Host       string `json:"host"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

func (a *App) apiReleaseSSHCAPubKey(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.credentials") == nil {
		return
	}
	info, err := sshauth.ReadSSHCAPublicKey()
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (a *App) apiReleaseSSHCATrust(w http.ResponseWriter, r *http.Request) {
	u := apiRequirePermission(w, r, "system.credentials")
	if u == nil {
		return
	}
	var in struct {
		CredentialID int64   `json:"credential_id"`
		ResourceIDs  []int64 `json:"resource_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if in.CredentialID <= 0 || len(in.ResourceIDs) == 0 {
		writeAPIError(w, http.StatusBadRequest, "credential_id 与 resource_ids 必填")
		return
	}
	// dedupe resource ids
	seen := map[int64]struct{}{}
	ids := make([]int64, 0, len(in.ResourceIDs))
	for _, id := range in.ResourceIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		writeAPIError(w, http.StatusBadRequest, "resource_ids 无效")
		return
	}
	pub, err := sshauth.ReadSSHCAPublicKey()
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	cred, err := store.GetReleaseCredential(in.CredentialID)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if cred == nil || strings.TrimSpace(cred.Type) != "ssh" {
		writeAPIError(w, http.StatusBadRequest, "SSH 凭证不存在")
		return
	}
	secret, err := store.GetReleaseCredentialSecret(in.CredentialID)
	if err != nil {
		writeStoreErr(w, err)
		return
	}
	authType := strings.TrimSpace(cred.AuthType)
	if authType == "" {
		if strings.Contains(secret, "PRIVATE KEY") {
			authType = "private_key"
		} else {
			authType = "password"
		}
	}
	if authType == "ssh_ca_agent" {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		keyPEM, pubKey, err := sshauth.GenerateEphemeralKey()
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "生成临时密钥失败: "+err.Error())
			return
		}
		cert, err := sshauth.RequestCertificate(ctx, sshauth.SignRequest{
			CredentialID: cred.ID,
			MetaJSON:     cred.Meta,
			RequestedBy:  u.Username,
		}, pubKey)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, "SSH CA 签发失败: "+err.Error())
			return
		}
		secret = strings.TrimSpace(keyPEM) + "\n" + strings.TrimSpace(cert)
	}
	authMethods, err := sshauth.AuthMethods(authType, secret)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	port := cred.Port
	if port <= 0 {
		port = 22
	}
	username := strings.TrimSpace(cred.Username)
	results := make([]sshCATrustTargetResult, 0, len(ids))
	for _, rid := range ids {
		res, err := store.GetResource(rid)
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if res == nil {
			results = append(results, sshCATrustTargetResult{ResourceID: rid, Status: "failed", Message: "资源不存在"})
			continue
		}
		host := strings.TrimSpace(res.IP)
		if host == "" {
			host = strings.TrimSpace(res.PrivateIP)
		}
		if host == "" {
			results = append(results, sshCATrustTargetResult{ResourceID: rid, Name: res.Name, Status: "failed", Message: "资源缺少可用 IP"})
			continue
		}
		if username == "" {
			results = append(results, sshCATrustTargetResult{ResourceID: rid, Name: res.Name, Host: host, Status: "failed", Message: "SSH 用户名为空"})
			continue
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		out := sshauth.InstallTrustedCA(ctx, host, port, username, authMethods, pub.PublicKey)
		cancel()
		results = append(results, sshCATrustTargetResult{ResourceID: rid, Name: res.Name, Host: host, Status: out.Status, Message: out.Message})
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}
