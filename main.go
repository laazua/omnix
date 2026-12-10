package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	if len(os.Args) >= 4 && os.Args[1] == "init-admin" {
		if err := initDB(); err != nil {
			log.Fatal(err)
		}
		result, err := initAdmin(os.Args[2], os.Args[3])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("admin %s: %s\n", os.Args[2], result)
		return
	}

	if err := initDB(); err != nil {
		log.Fatal(err)
	}
	addr := envOr("OMNIX_ADDR", ":8000")
	log.Printf("Omnix 资源台账监听 %s", addr)
	actions, err := loadActions(envOr("OMNIX_ACTIONS", "config/actions.json"))
	if err != nil {
		log.Fatal(err)
	}
	syncer := NewSyncerFromEnv()
	startAliyunSyncScheduler(syncer, aliyunSyncInterval())
	if err := http.ListenAndServe(addr, newApp(actions, syncer)); err != nil {
		log.Fatal(err)
	}
}
