package caagent

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

type SignRequest struct {
	RequestID   string   `json:"request_id"`
	Mode        string   `json:"mode"`
	PublicKey   string   `json:"public_key"`
	Principals  []string `json:"principals"`
	TTLSeconds  int      `json:"ttl_seconds"`
	KeyID       string   `json:"key_id"`
	RequestedBy string   `json:"requested_by,omitempty"`
}

type SignResult struct {
	RequestID   string `json:"request_id"`
	Status      string `json:"status"`
	Certificate string `json:"certificate,omitempty"`
	CertMeta    string `json:"cert_meta_json,omitempty"`
	Error       string `json:"error,omitempty"`
}

type Signer struct {
	ca     ssh.Signer
	maxTTL time.Duration
}

func LoadSigner(keyPath string, maxTTL time.Duration) (*Signer, error) {
	b, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("read ca key: %w", err)
	}
	ca, err := ssh.ParsePrivateKey(b)
	if err != nil {
		return nil, fmt.Errorf("parse ca key: %w", err)
	}
	if maxTTL <= 0 {
		maxTTL = 24 * time.Hour
	}
	return &Signer{ca: ca, maxTTL: maxTTL}, nil
}

func (s *Signer) Sign(req SignRequest) (SignResult, error) {
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(req.PublicKey))
	if err != nil {
		return SignResult{RequestID: req.RequestID, Status: "denied", Error: "public_key 无效"}, nil
	}
	if req.Mode != "user" && req.Mode != "host" {
		return SignResult{RequestID: req.RequestID, Status: "denied", Error: "mode 无效"}, nil
	}
	if len(req.Principals) == 0 {
		return SignResult{RequestID: req.RequestID, Status: "denied", Error: "principals 为空"}, nil
	}
	ttl := time.Duration(req.TTLSeconds) * time.Second
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	if ttl > s.maxTTL {
		ttl = s.maxTTL
	}
	serial := randomSerial()
	now := time.Now().UTC()
	cert := &ssh.Certificate{
		Key:             pub,
		Serial:          serial,
		CertType:        ssh.UserCert,
		KeyId:           strings.TrimSpace(req.KeyID),
		ValidPrincipals: req.Principals,
		ValidAfter:      uint64(now.Add(-30 * time.Second).Unix()),
		ValidBefore:     uint64(now.Add(ttl).Unix()),
		Permissions: ssh.Permissions{
			Extensions: map[string]string{
				"permit-pty":     "",
				"permit-user-rc": "",
			},
		},
	}
	if req.Mode == "host" {
		cert.CertType = ssh.HostCert
		cert.Permissions = ssh.Permissions{} // host certs don't need user extensions
	}
	if cert.KeyId == "" {
		cert.KeyId = req.RequestID
	}
	if err := cert.SignCert(rand.Reader, s.ca); err != nil {
		return SignResult{RequestID: req.RequestID, Status: "error", Error: "签发失败: " + err.Error()}, nil
	}
	certPEM := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(cert)))
	meta := fmt.Sprintf(`{"serial":"%d","valid_before":"%s","cert_type":"%s"}`, serial, now.Add(ttl).Format(time.RFC3339), req.Mode)
	return SignResult{RequestID: req.RequestID, Status: "signed", Certificate: certPEM, CertMeta: meta}, nil
}

func randomSerial() uint64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return uint64(time.Now().UnixNano())
	}
	return binary.BigEndian.Uint64(b[:])
}
