package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"omnix/internal/cloudsandbox"
)

func isInsecureSandboxPassword(v string) bool {
	v = strings.TrimSpace(v)
	return v == "" || v == "admin123"
}

func main() {
	addr := cloudsandbox.EnvOr("CLOUD_SANDBOX_ADDR", "127.0.0.1:8793")
	dbPath := cloudsandbox.EnvOr("CLOUD_SANDBOX_DB", "cloud-sandbox.db")
	user := strings.TrimSpace(cloudsandbox.EnvOr("CLOUD_SANDBOX_USER", "admin"))
	pass := cloudsandbox.EnvOr("CLOUD_SANDBOX_PASSWORD", "")
	if user == "" || pass == "" {
		fmt.Fprintln(os.Stderr, "CLOUD_SANDBOX_USER/CLOUD_SANDBOX_PASSWORD 不能为空")
		os.Exit(1)
	}
	if isInsecureSandboxPassword(pass) {
		fmt.Fprintln(os.Stderr, "CLOUD_SANDBOX_PASSWORD 不安全，请设置非默认强密码")
		os.Exit(1)
	}

	st, err := cloudsandbox.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer st.Close()
	srv := cloudsandbox.NewServer(st, user, pass)
	s := &http.Server{
		Addr:              addr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Cloud Sandbox 监听 %s (user=%s)", addr, user)
	log.Fatal(s.ListenAndServe())
}
