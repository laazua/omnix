package app

import (
	"log"
	"net/http"
	"omnix/internal/cloud"
	"omnix/internal/notify"
)

func InitAdminCmd(username, password string) (string, error) {
	if err := initDB(); err != nil {
		return "", err
	}
	return initAdmin(username, password)
}

func Run() error {
	if err := initDB(); err != nil {
		return err
	}
	addr := envOr("OMNIX_ADDR", ":8000")
	log.Printf("Omnix 资源台账监听 %s", addr)
	actions, err := loadActions(envOr("OMNIX_ACTIONS", "config/actions.json"))
	if err != nil {
		return err
	}
	syncer := cloud.NewSyncer()
	cloud.StartCloudSyncScheduler(syncer, cloud.CloudSyncInterval())
	notify.StartScheduler()
	return http.ListenAndServe(addr, newApp(actions, syncer))
}
