package sshauth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"omnix/internal/store"
)

// SplitKeyAndCert splits a credential secret into private key content and SSH certificate content.
// The secret may contain either PEM blocks or an OpenSSH single-line certificate.
func SplitKeyAndCert(secret string) (string, string) {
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

// AuthMethods builds SSH auth methods from an auth type and secret.
// Supported auth types: password, private_key, ssh_cert, ssh_ca_agent.
func AuthMethods(authType, secret string) ([]ssh.AuthMethod, error) {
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
		keyContent, certContent := SplitKeyAndCert(secret)
		signer, err := ParseCertSigner(keyContent, certContent)
		if err != nil {
			return nil, err
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, nil
	case "":
		if strings.Contains(secret, "PRIVATE KEY") {
			keyContent, certContent := SplitKeyAndCert(secret)
			if certContent != "" {
				if signer, err := ParseCertSigner(keyContent, certContent); err == nil {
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

// ParseCertSigner builds an SSH certificate signer from a private key and OpenSSH certificate.
func ParseCertSigner(keyContent, certContent string) (ssh.Signer, error) {
	keyContent = strings.TrimSpace(keyContent)
	certContent = strings.TrimSpace(certContent)
	if keyContent == "" || certContent == "" {
		return nil, fmt.Errorf("SSH 证书认证缺少私钥或证书")
	}
	key, err := ssh.ParsePrivateKey([]byte(keyContent))
	if err != nil {
		return nil, fmt.Errorf("SSH 私钥解析失败: %v", err)
	}
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(certContent))
	if err != nil {
		return nil, fmt.Errorf("SSH 证书解析失败: %v", err)
	}
	cert, ok := pub.(*ssh.Certificate)
	if !ok {
		return nil, fmt.Errorf("SSH 证书格式无效")
	}
	signer, err := ssh.NewCertSigner(cert, key)
	if err != nil {
		return nil, fmt.Errorf("SSH 证书签名器创建失败: %v", err)
	}
	return signer, nil
}

// GenerateEphemeralKey creates a fresh ed25519 key pair for short-lived CA-signed SSH auth.
func GenerateEphemeralKey() (keyPEM, pubKey string, err error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", "", err
	}
	block, err := ssh.MarshalPrivateKey(priv, "omnix-diagnosis")
	if err != nil {
		return "", "", err
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(block)), strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))), nil
}

// SignRequest describes an outbound SSH CA signing request stored for the internal agent.
type SignRequest struct {
	TaskID       int64
	TaskRunID    int64
	CredentialID int64
	MetaJSON     string
	RequestedBy  string
	Logf         func(string)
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

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// RequestCertificate creates a pending release_sign_request and waits for the internal CA agent
// to return a signed OpenSSH certificate.
func RequestCertificate(ctx context.Context, req SignRequest, pubKey string) (string, error) {
	meta, err := parseSSHCAMeta(req.MetaJSON)
	if err != nil {
		return "", err
	}
	reqID := fmt.Sprintf("sr-%d-%d-%s", req.TaskID, time.Now().Unix(), randomHex(4))
	expiresAt := time.Now().UTC().Add(caSignTimeout() + 10*time.Second).Format(time.RFC3339)
	err = store.CreateReleaseSignRequest(store.ReleaseSignRequest{
		RequestID:    reqID,
		TaskID:       req.TaskID,
		TaskRunID:    req.TaskRunID,
		CredentialID: req.CredentialID,
		Mode:         meta.CAMode,
		PublicKey:    strings.TrimSpace(pubKey),
		Principals:   meta.Principals,
		TTLSeconds:   meta.TTLSeconds,
		Status:       "pending",
		RequestedBy:  req.RequestedBy,
		ExpiresAt:    expiresAt,
	})
	if err != nil {
		return "", fmt.Errorf("创建签发请求失败: %v", err)
	}
	if req.Logf != nil {
		req.Logf(fmt.Sprintf("ca-sign: request_id=%s mode=%s ttl=%ds principals=%v\n", reqID, meta.CAMode, meta.TTLSeconds, meta.Principals))
	}
	deadline := time.Now().Add(caSignTimeout())
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			_ = store.ExpireReleaseSignRequest(reqID)
			return "", ctx.Err()
		}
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
		select {
		case <-ctx.Done():
			_ = store.ExpireReleaseSignRequest(reqID)
			return "", ctx.Err()
		case <-time.After(time.Second):
		}
	}
	_ = store.ExpireReleaseSignRequest(reqID)
	return "", fmt.Errorf("签发超时")
}
