package httpapi

import (
	"crypto/subtle"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"omnix/internal/store"
)

type caRateLimiter struct {
	mu     sync.Mutex
	window time.Duration
	limit  int
	hits   map[string]struct {
		count int
		at    time.Time
	}
}

func newCARateLimiter(limit int, window time.Duration) *caRateLimiter {
	if limit <= 0 {
		limit = 120
	}
	if window <= 0 {
		window = time.Minute
	}
	return &caRateLimiter{limit: limit, window: window, hits: map[string]struct {
		count int
		at    time.Time
	}{}}
}

func (l *caRateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	v := l.hits[key]
	if v.at.IsZero() || now.Sub(v.at) >= l.window {
		l.hits[key] = struct {
			count int
			at    time.Time
		}{count: 1, at: now}
		return true
	}
	if v.count >= l.limit {
		return false
	}
	v.count++
	l.hits[key] = v
	return true
}

var (
	caRateOnce sync.Once
	caRate     *caRateLimiter
	caCAPoolMu sync.Mutex
	caCAPool   *x509.CertPool
	caCAFile   string
)

func getCARateLimiter() *caRateLimiter {
	caRateOnce.Do(func() {
		limit := 120
		if v := strings.TrimSpace(os.Getenv("OMNIX_CA_SIGN_RATE_LIMIT")); v != "" {
			var n int
			if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
				limit = n
			}
		}
		caRate = newCARateLimiter(limit, time.Minute)
	})
	return caRate
}

func resetCASignAuthForTest() {
	caCAPoolMu.Lock()
	caCAPool = nil
	caCAFile = ""
	caCAPoolMu.Unlock()
	caRateOnce = sync.Once{}
	caRate = nil
}

func loadCACertPool() (*x509.CertPool, string, error) {
	file := strings.TrimSpace(os.Getenv("OMNIX_CA_CLIENT_CA_FILE"))
	if file == "" {
		return nil, "", nil
	}
	caCAPoolMu.Lock()
	defer caCAPoolMu.Unlock()
	if caCAPool != nil && caCAFile == file {
		return caCAPool, file, nil
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, file, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(b) {
		return nil, file, fmt.Errorf("invalid ca pem")
	}
	caCAPool = pool
	caCAFile = file
	return pool, file, nil
}

func caAgentToken() string {
	return strings.TrimSpace(os.Getenv("OMNIX_CA_AGENT_TOKEN"))
}

func caAgentTokenOK(r *http.Request) bool {
	token := caAgentToken()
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

func caAgentMTLSIdentity(r *http.Request) (string, bool, error) {
	pool, file, err := loadCACertPool()
	if err != nil {
		return "", file != "", err
	}
	if pool == nil {
		return "", false, nil
	}
	if r.TLS == nil || len(r.TLS.PeerCertificates) == 0 {
		return "", true, fmt.Errorf("missing client certificate")
	}
	cert := r.TLS.PeerCertificates[0]
	if _, err := cert.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
		// allow Any key usage if clientAuth ext not set in cert profile
		if _, err2 := cert.Verify(x509.VerifyOptions{Roots: pool}); err2 != nil {
			return "", true, fmt.Errorf("invalid client certificate")
		}
	}
	id := strings.TrimSpace(cert.Subject.CommonName)
	if id == "" {
		id = cert.SerialNumber.String()
	}
	return "mtls:" + id, true, nil
}

func (a *App) authorizeCASignRequest(w http.ResponseWriter, r *http.Request) (string, bool) {
	mtlsID, mtlsEnabled, mtlsErr := caAgentMTLSIdentity(r)
	tokenConfigured := caAgentToken() != ""
	tokenOK := caAgentTokenOK(r)

	if mtlsErr != nil {
		writeAPIError(w, http.StatusUnauthorized, "未授权")
		return "", false
	}
	if mtlsEnabled && !tokenConfigured {
		if mtlsID == "" {
			writeAPIError(w, http.StatusUnauthorized, "未授权")
			return "", false
		}
	} else if mtlsEnabled && tokenConfigured {
		if mtlsID == "" || !tokenOK {
			writeAPIError(w, http.StatusUnauthorized, "未授权")
			return "", false
		}
	} else {
		// token-only mode (or neither configured -> deny)
		if !tokenOK {
			writeAPIError(w, http.StatusUnauthorized, "未授权")
			return "", false
		}
	}

	id := mtlsID
	if id == "" {
		id = "token:agent"
	}
	if !getCARateLimiter().Allow(id + ":" + r.URL.Path) {
		writeAPIError(w, http.StatusTooManyRequests, "请求过于频繁")
		return "", false
	}
	return id, true
}

func (a *App) apiCASignPull(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.authorizeCASignRequest(w, r); !ok {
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
	for i := range items {
		items[i].CertPEM = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *App) apiCASignResult(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.authorizeCASignRequest(w, r); !ok {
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

type releaseSignRequestView struct {
	ID           int64    `json:"id"`
	RequestID    string   `json:"request_id"`
	TaskID       int64    `json:"task_id"`
	TaskRunID    int64    `json:"task_run_id"`
	CredentialID int64    `json:"credential_id"`
	Mode         string   `json:"mode"`
	Principals   []string `json:"principals"`
	TTLSeconds   int      `json:"ttl_seconds"`
	Status       string   `json:"status"`
	ErrorText    string   `json:"error,omitempty"`
	RequestedBy  string   `json:"requested_by,omitempty"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
	ExpiresAt    string   `json:"expires_at"`
}

func (a *App) apiReleaseSignRequests(w http.ResponseWriter, r *http.Request) {
	if apiRequirePermission(w, r, "system.credentials") == nil {
		return
	}
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	taskID, _ := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("task_id")), 10, 64)
	limit, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("limit")))
	items, err := store.ListReleaseSignRequests(store.ReleaseSignRequestFilter{Status: status, TaskID: taskID, Limit: limit})
	if err != nil {
		a.internalAPIError(w, err)
		return
	}
	out := make([]releaseSignRequestView, 0, len(items))
	for _, it := range items {
		out = append(out, releaseSignRequestView{
			ID:           it.ID,
			RequestID:    it.RequestID,
			TaskID:       it.TaskID,
			TaskRunID:    it.TaskRunID,
			CredentialID: it.CredentialID,
			Mode:         it.Mode,
			Principals:   it.Principals,
			TTLSeconds:   it.TTLSeconds,
			Status:       it.Status,
			ErrorText:    it.ErrorText,
			RequestedBy:  it.RequestedBy,
			CreatedAt:    it.CreatedAt,
			UpdatedAt:    it.UpdatedAt,
			ExpiresAt:    it.ExpiresAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
