package httpapi

import (
	"crypto/subtle"
	"net/http"
	"os"
	"strings"

	"omnix/internal/store"
)

func caAgentAuthorized(r *http.Request) bool {
	token := strings.TrimSpace(os.Getenv("OMNIX_CA_AGENT_TOKEN"))
	if token == "" {
		return false
	}
	given := strings.TrimSpace(r.Header.Get("X-CA-Agent-Token"))
	if given == "" {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			given = strings.TrimSpace(auth[7:])
		}
	}
	if given == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(given), []byte(token)) == 1
}

func (a *App) apiCASignPull(w http.ResponseWriter, r *http.Request) {
	if !caAgentAuthorized(r) {
		writeAPIError(w, http.StatusUnauthorized, "未授权")
		return
	}
	var in struct {
		Max     int    `json:"max"`
		AgentID string `json:"agent_id"`
	}
	_ = readJSON(w, r, &in)
	items, err := store.PullPendingReleaseSignRequests(in.Max)
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	if items == nil {
		items = []store.ReleaseSignRequest{}
	}
	// never expose cert_pem on pull; it should be empty anyway
	for i := range items {
		items[i].CertPEM = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiCASignResult(w http.ResponseWriter, r *http.Request) {
	if !caAgentAuthorized(r) {
		writeAPIError(w, http.StatusUnauthorized, "未授权")
		return
	}
	var in struct {
		RequestID   string `json:"request_id"`
		Status      string `json:"status"`
		Certificate string `json:"certificate"`
		CertMeta    string `json:"cert_meta_json"`
		Error       string `json:"error"`
	}
	if err := readJSON(w, r, &in); err != nil {
		writeAPIError(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	in.RequestID = strings.TrimSpace(in.RequestID)
	in.Status = strings.TrimSpace(in.Status)
	if in.RequestID == "" {
		writeAPIError(w, http.StatusBadRequest, "request_id 不能为空")
		return
	}
	switch in.Status {
	case "signed":
		if strings.TrimSpace(in.Certificate) == "" {
			writeAPIError(w, http.StatusBadRequest, "certificate 不能为空")
			return
		}
	case "denied", "error":
		// ok
	default:
		writeAPIError(w, http.StatusBadRequest, "status 无效")
		return
	}
	got, err := store.SubmitReleaseSignResult(in.RequestID, in.Status, in.Certificate, in.CertMeta, in.Error)
	if err != nil {
		if err.Error() == "sql: no rows in result set" || strings.Contains(err.Error(), "no rows") {
			writeAPIError(w, http.StatusNotFound, "签发请求不存在")
			return
		}
		a.internalAPIError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "request": got})
}
