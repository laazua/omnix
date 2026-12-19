package app

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"omnix/internal/cloud"
	"omnix/internal/httpapi"
	"omnix/internal/notify"
	"omnix/internal/store"
)

func envOr(key, fallback string) string { return store.EnvOr(key, fallback) }

func Run() error {
	if err := LoadDotEnv(envOr("OMNIX_ENV_FILE", ".env")); err != nil {
		return err
	}
	httpapi.LoadSessionSecretFromEnv()
	if err := httpapi.ValidateSessionSecret(); err != nil {
		return err
	}
	if err := store.ValidateEncryptionKey(); err != nil {
		return err
	}
	if err := store.InitDB(); err != nil {
		return err
	}
	if u := os.Getenv("OMNIX_ADMIN_USER"); u != "" {
		p, err := store.InitAdmin(u, os.Getenv("OMNIX_ADMIN_PASSWORD"))
		if err != nil {
			return err
		}
		switch p {
		case "created":
			log.Printf("管理员 %s 已创建", u)
		case "exists":
			log.Printf("管理员 %s 已存在，跳过启动引导（不会覆盖密码/角色）", u)
		default:
			log.Printf("管理员引导结果: %s", p)
		}
	}
	addr := envOr("OMNIX_ADDR", ":8000")
	log.Printf("Omnix 资源台账监听 %s", addr)
	actions, err := httpapi.LoadActions(envOr("OMNIX_ACTIONS", "config/actions.json"))
	if err != nil {
		return err
	}
	syncer := cloud.NewSyncer()
	if cloud.SandboxModeEnabled() {
		syncer = cloud.NewSyncerWithRegistry(cloud.NewSandboxProviderRegistry())
		log.Printf("Omnix cloud sandbox mode enabled")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	notify.StartScheduler(ctx)
	srv := newHTTPServer(addr, httpapi.NewApp(actions, syncer))
	if err := configureServerTLS(srv); err != nil {
		return err
	}
	certFile := os.Getenv("OMNIX_TLS_CERT_FILE")
	keyFile := os.Getenv("OMNIX_TLS_KEY_FILE")
	if certFile != "" || keyFile != "" {
		if certFile == "" || keyFile == "" {
			return fmt.Errorf("OMNIX_TLS_CERT_FILE 与 OMNIX_TLS_KEY_FILE 必须同时配置")
		}
		return srv.ListenAndServeTLS(certFile, keyFile)
	}
	return srv.ListenAndServe()
}

func configureServerTLS(srv *http.Server) error {
	caFile := os.Getenv("OMNIX_CA_CLIENT_CA_FILE")
	if caFile == "" {
		return nil
	}
	b, err := os.ReadFile(caFile)
	if err != nil {
		return fmt.Errorf("read OMNIX_CA_CLIENT_CA_FILE: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(b) {
		return fmt.Errorf("invalid OMNIX_CA_CLIENT_CA_FILE")
	}
	if srv.TLSConfig == nil {
		srv.TLSConfig = &tls.Config{}
	}
	srv.TLSConfig.ClientCAs = pool
	srv.TLSConfig.ClientAuth = tls.VerifyClientCertIfGiven
	return nil
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

func InitAdminCmd(username, password string) (string, error) {
	if err := LoadDotEnv(envOr("OMNIX_ENV_FILE", ".env")); err != nil {
		return "", err
	}
	if err := store.InitDB(); err != nil {
		return "", err
	}
	return store.InitAdmin(username, password)
}
