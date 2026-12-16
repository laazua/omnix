package caagent

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Config struct {
	BaseURL      string
	Token        string
	SignerKey    string
	MaxTTL       time.Duration
	PollInterval time.Duration
	AgentID      string
	MTLSCertFile string
	MTLSKeyFile  string
	MTLSCAFile   string
	PolicyFile   string
}

func ConfigFromEnv() (Config, error) {
	cfg := Config{
		BaseURL:      strings.TrimRight(strings.TrimSpace(os.Getenv("OMNIX_BASE_URL")), "/"),
		Token:        strings.TrimSpace(os.Getenv("OMNIX_CA_AGENT_TOKEN")),
		SignerKey:    strings.TrimSpace(os.Getenv("OMNIX_CA_SIGNER_KEY_FILE")),
		AgentID:      strings.TrimSpace(os.Getenv("OMNIX_CA_AGENT_ID")),
		MTLSCertFile: strings.TrimSpace(os.Getenv("OMNIX_MTLS_CERT_FILE")),
		MTLSKeyFile:  strings.TrimSpace(os.Getenv("OMNIX_MTLS_KEY_FILE")),
		MTLSCAFile:   strings.TrimSpace(os.Getenv("OMNIX_MTLS_CA_FILE")),
		PolicyFile:   strings.TrimSpace(os.Getenv("OMNIX_CA_POLICY_FILE")),
		MaxTTL:       24 * time.Hour,
		PollInterval: 3 * time.Second,
	}
	if v := strings.TrimSpace(os.Getenv("OMNIX_CA_MAX_TTL_SECONDS")); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			cfg.MaxTTL = time.Duration(n) * time.Second
		}
	}
	if v := strings.TrimSpace(os.Getenv("OMNIX_CA_POLL_INTERVAL_SECONDS")); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 && n <= 60 {
			cfg.PollInterval = time.Duration(n) * time.Second
		}
	}
	if cfg.BaseURL == "" {
		return cfg, fmt.Errorf("OMNIX_BASE_URL 不能为空")
	}
	if cfg.Token == "" && cfg.MTLSCertFile == "" {
		return cfg, fmt.Errorf("OMNIX_CA_AGENT_TOKEN 或 mTLS 证书不能为空")
	}
	if cfg.SignerKey == "" {
		return cfg, fmt.Errorf("OMNIX_CA_SIGNER_KEY_FILE 不能为空")
	}
	if (cfg.MTLSCertFile == "") != (cfg.MTLSKeyFile == "") {
		return cfg, fmt.Errorf("OMNIX_MTLS_CERT_FILE 与 OMNIX_MTLS_KEY_FILE 必须同时配置")
	}
	if cfg.PolicyFile == "" {
		return cfg, fmt.Errorf("OMNIX_CA_POLICY_FILE 不能为空")
	}
	return cfg, nil
}

type Worker struct {
	cfg    Config
	signer *Signer
	client *http.Client
	policy *SignPolicy
}

func NewWorker(cfg Config) (*Worker, error) {
	signer, err := LoadSigner(cfg.SignerKey, cfg.MaxTTL)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.PolicyFile) == "" {
		return nil, fmt.Errorf("policy file required")
	}
	policy, err := LoadSignPolicy(cfg.PolicyFile)
	if err != nil {
		return nil, fmt.Errorf("load policy: %w", err)
	}
	client, err := newHTTPClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Worker{cfg: cfg, signer: signer, client: client, policy: policy}, nil
}

func newHTTPClient(cfg Config) (*http.Client, error) {
	tr := &http.Transport{}
	if cfg.MTLSCertFile != "" || cfg.MTLSCAFile != "" {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if cfg.MTLSCertFile != "" {
			cert, err := tls.LoadX509KeyPair(cfg.MTLSCertFile, cfg.MTLSKeyFile)
			if err != nil {
				return nil, fmt.Errorf("load mTLS cert: %w", err)
			}
			tlsCfg.Certificates = []tls.Certificate{cert}
		}
		if cfg.MTLSCAFile != "" {
			b, err := os.ReadFile(cfg.MTLSCAFile)
			if err != nil {
				return nil, fmt.Errorf("read mTLS ca: %w", err)
			}
			pool := x509.NewCertPool()
			if !pool.AppendCertsFromPEM(b) {
				return nil, fmt.Errorf("invalid mTLS ca pem")
			}
			tlsCfg.RootCAs = pool
		}
		tr.TLSClientConfig = tlsCfg
	}
	return &http.Client{Timeout: 15 * time.Second, Transport: tr}, nil
}

func (w *Worker) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		n, err := w.pollOnce(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ca-agent: poll error: %v\n", err)
		}
		wait := w.cfg.PollInterval
		if n > 0 {
			wait = 200 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}

func (w *Worker) pollOnce(ctx context.Context) (int, error) {
	body, _ := json.Marshal(map[string]any{"max": 10, "agent_id": w.cfg.AgentID})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.cfg.BaseURL+"/api/internal/ca-sign/pull", bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	if w.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+w.cfg.Token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := w.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("pull status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	var out struct {
		Items []SignRequest `json:"items"`
	}
	if err := json.Unmarshal(respBody, &out); err != nil {
		return 0, err
	}
	for _, item := range out.Items {
		res := w.signOne(item)
		if err := w.postResult(ctx, res); err != nil {
			fmt.Fprintf(os.Stderr, "ca-agent: post result error request_id=%s: %v\n", item.RequestID, err)
		}
	}
	return len(out.Items), nil
}

func (w *Worker) signOne(req SignRequest) SignResult {
	if err := w.policy.Allow(req, req.RequestedBy); err != nil {
		return SignResult{RequestID: req.RequestID, Status: "denied", Error: "policy denied: " + err.Error()}
	}
	res, err := w.signer.Sign(req)
	if err != nil {
		return SignResult{RequestID: req.RequestID, Status: "error", Error: err.Error()}
	}
	return res
}

func (w *Worker) postResult(ctx context.Context, res SignResult) error {
	b, _ := json.Marshal(res)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.cfg.BaseURL+"/api/internal/ca-sign/result", bytes.NewReader(b))
	if err != nil {
		return err
	}
	if w.cfg.Token != "" {
		req.Header.Set("Authorization", "Bearer "+w.cfg.Token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("result status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}
