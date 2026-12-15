package store

import (
	"strings"
	"testing"
)

func TestPasswordLengthLimit(t *testing.T) {
	long := strings.Repeat("a", maxPasswordBytes+1)
	if _, err := HashPassword(long); err == nil {
		t.Fatal("expected error")
	}
	okPw := strings.Repeat("a", maxPasswordBytes)
	hash, err := HashPassword(okPw)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(okPw, hash) {
		t.Fatal("expected verify ok")
	}
	if VerifyPassword(long, hash) {
		t.Fatal("expected verify false for long password")
	}
}
