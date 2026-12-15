package store

import (
	"encoding/base64"
	"testing"
)

func TestEncryptRejectsPlaceholderKey(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "change-me-encryption-key")
	if _, _, err := EncryptSecret("s"); err == nil {
		t.Fatal("expected error")
	}
}

func TestEncryptDecryptWithRawKeyAndRotation(t *testing.T) {
	oldKey := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	newKey := base64.StdEncoding.EncodeToString([]byte("fedcba9876543210fedcba9876543210"))
	t.Setenv("OMNIX_ENCRYPTION_KEY", oldKey)
	ct, nonce, err := EncryptSecret("secret")
	if err != nil {
		t.Fatal(err)
	}
	// rotate
	t.Setenv("OMNIX_ENCRYPTION_KEY", newKey)
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", oldKey)
	got, err := DecryptSecret(ct, nonce)
	if err != nil {
		t.Fatal(err)
	}
	if got != "secret" {
		t.Fatalf("got=%q", got)
	}
	// new encrypt uses primary
	ct2, nonce2, err := EncryptSecret("s2")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	got2, err := DecryptSecret(ct2, nonce2)
	if err != nil {
		t.Fatal(err)
	}
	if got2 != "s2" {
		t.Fatalf("got=%q", got2)
	}
}

func TestEncryptDecryptLegacyPassphrase(t *testing.T) {
	t.Setenv("OMNIX_ENCRYPTION_KEY", "some-long-random-passphrase")
	t.Setenv("OMNIX_ENCRYPTION_KEY_OLD", "")
	ct, nonce, err := EncryptSecret("hello")
	if err != nil {
		t.Fatal(err)
	}
	got, err := DecryptSecret(ct, nonce)
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello" {
		t.Fatalf("got=%q", got)
	}
}
