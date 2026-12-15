package main

import (
	"os"
	"strings"
	"testing"
)

func TestReadInitAdminPasswordFromEnv(t *testing.T) {
	t.Setenv("OMNIX_ADMIN_PASSWORD", "secret123")
	got, err := readInitAdminPassword()
	if err != nil {
		t.Fatal(err)
	}
	if got != "secret123" {
		t.Fatalf("got=%q", got)
	}
}

func TestReadInitAdminPasswordFromStdin(t *testing.T) {
	t.Setenv("OMNIX_ADMIN_PASSWORD", "")
	old := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = r
	defer func() { os.Stdin = old }()
	_, _ = w.WriteString("pw-from-stdin\n")
	_ = w.Close()
	got, err := readInitAdminPassword()
	if err != nil {
		t.Fatal(err)
	}
	if got != "pw-from-stdin" {
		t.Fatalf("got=%q", got)
	}
}

func TestReadInitAdminPasswordEmpty(t *testing.T) {
	t.Setenv("OMNIX_ADMIN_PASSWORD", "")
	old := os.Stdin
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin = r
	defer func() { os.Stdin = old }()
	_ = w.Close()
	_, err = readInitAdminPassword()
	if err == nil || !strings.Contains(err.Error(), "未提供管理员密码") {
		t.Fatalf("err=%v", err)
	}
}
