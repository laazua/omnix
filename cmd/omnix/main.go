package main

import (
	"fmt"
	"log"
	"os"

	"omnix/internal/app"
)

func main() {
	if len(os.Args) >= 4 && os.Args[1] == "init-admin" {
		result, err := app.InitAdminCmd(os.Args[2], os.Args[3])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("admin %s: %s\n", os.Args[2], result)
		return
	}
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
