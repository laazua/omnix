package sshauth

import (
	"fmt"
	"omnix/internal/domain"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/ssh"
)

// SSHPublicKeyInfo is the public metadata exposed for a local SSH CA public key.
type SSHPublicKeyInfo struct {
	Path        string `json:"path"`
	Fingerprint string `json:"fingerprint"`
	PublicKey   string `json:"public_key"`
}

func sshCAPubKeyPath() string {
	if v := strings.TrimSpace(os.Getenv("OMNIX_SSH_CA_PUBKEY_FILE")); v != "" {
		return v
	}
	return filepath.Join("pki", "ssh-ca.pub")
}

// ReadSSHCAPublicKey reads and validates the configured SSH CA public key.
func ReadSSHCAPublicKey() (SSHPublicKeyInfo, error) {
	path := sshCAPubKeyPath()
	b, err := os.ReadFile(path)
	if err != nil {
		return SSHPublicKeyInfo{}, fmt.Errorf("读取 SSH CA 公钥失败: %w", err)
	}
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(strings.TrimSpace(string(b))))
	if err != nil {
		return SSHPublicKeyInfo{}, domain.NewValidationError("SSH CA 公钥格式无效")
	}
	return SSHPublicKeyInfo{
		Path:        path,
		Fingerprint: ssh.FingerprintSHA256(pub),
		PublicKey:   strings.TrimSpace(string(b)),
	}, nil
}
