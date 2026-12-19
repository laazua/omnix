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
		a.badRequestError(w, err)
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
		Username    string  `json:"username"`
		Password    string  `json:"password"`
		Port        int     `json:"port"`
		ResourceIDs []int64 `json:"resource_ids"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || in.Password == "" || len(in.ResourceIDs) == 0 {
		writeAPIError(w, http.StatusBadRequest, "username、password 与 resource_ids 必填")
		return
	}
	if in.Port <= 0 {
		in.Port = 22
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
		a.badRequestError(w, err)
		return
	}
	authMethods, err := sshauth.AuthMethods("password", in.Password)
	if err != nil {
		a.badRequestError(w, err)
		return
	}
	results := make([]sshCATrustTargetResult, 0, len(ids))
	for _, rid := range ids {
		res, err := store.GetResource(rid)
		if err != nil {
			a.internalAPIError(w, err)
			return
		}
		if res == nil {
			result := sshCATrustTargetResult{ResourceID: rid, Status: "failed", Message: "资源不存在"}
			_ = store.UpsertReleaseSSHCATrustStatus(result.ResourceID, result.Name, result.Host, result.Status, result.Message, u.Username)
			results = append(results, result)
			continue
		}
		host := strings.TrimSpace(res.IP)
		if host == "" {
			host = strings.TrimSpace(res.PrivateIP)
		}
		if host == "" {
			result := sshCATrustTargetResult{ResourceID: rid, Name: res.Name, Status: "failed", Message: "资源缺少可用 IP"}
			_ = store.UpsertReleaseSSHCATrustStatus(result.ResourceID, result.Name, result.Host, result.Status, result.Message, u.Username)
			results = append(results, result)
			continue
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		out := sshauth.InstallTrustedCA(ctx, host, in.Port, in.Username, authMethods, pub.PublicKey)
		cancel()
		result := sshCATrustTargetResult{ResourceID: rid, Name: res.Name, Host: host, Status: out.Status, Message: out.Message}
		_ = store.UpsertReleaseSSHCATrustStatus(result.ResourceID, result.Name, result.Host, result.Status, result.Message, u.Username)
		results = append(results, result)
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func (a *App) apiReleaseSSHCATrustStatus(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.credentials") == nil {
		return
	}
	items, err := store.ListReleaseSSHCATrustStatuses()
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
