package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"omnix/internal/cloudsandbox"
)

func main() {
	addr := cloudsandbox.EnvOr("CLOUD_SANDBOX_ADDR", ":8793")
	dbPath := cloudsandbox.EnvOr("CLOUD_SANDBOX_DB", "cloud-sandbox.db")
	user := cloudsandbox.EnvOr("CLOUD_SANDBOX_USER", "admin")
	pass := cloudsandbox.EnvOr("CLOUD_SANDBOX_PASSWORD", "admin123")
	if user == "" || pass == "" {
		fmt.Fprintln(os.Stderr, "CLOUD_SANDBOX_USER/CLOUD_SANDBOX_PASSWORD 不能为空")
		os.Exit(1)
	}

	st, err := cloudsandbox.Open(dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer st.Close()
	srv := cloudsandbox.NewServer(st, user, pass)
	log.Printf("Cloud Sandbox 监听 %s (user=%s)", addr, user)
	log.Fatal(http.ListenAndServe(addr, srv.Routes()))
}
