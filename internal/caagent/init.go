package caagent

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"

	"golang.org/x/crypto/ssh"
)

// GenerateSignerKey generates an ed25519 SSH CA signing keypair.
func GenerateSignerKey(privatePath, publicPath string) error {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	pemBlock, err := ssh.MarshalPrivateKey(priv, "omnix-ca-signer")
	if err != nil {
		return err
	}
	privBytes := pem.EncodeToMemory(pemBlock)
	if err := os.WriteFile(privatePath, privBytes, 0600); err != nil {
		return err
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		return err
	}
	pubBytes := ssh.MarshalAuthorizedKey(signer.PublicKey())
	if err := os.WriteFile(publicPath, pubBytes, 0644); err != nil {
		return err
	}
	fmt.Printf("signer private key: %s\nsigner public key:  %s\n", privatePath, publicPath)
	return nil
}
