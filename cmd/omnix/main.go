package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"omnix/internal/app"
)

func readInitAdminPassword() (string, error) {
	if v := os.Getenv("OMNIX_ADMIN_PASSWORD"); v != "" {
		return v, nil
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	pw := strings.TrimRight(string(b), "\r\n")
	if strings.TrimSpace(pw) == "" {
		return "", fmt.Errorf("未提供管理员密码（请设置 OMNIX_ADMIN_PASSWORD 或通过 stdin 提供）")
	}
	return pw, nil
}

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "init-admin" {
		if len(os.Args) >= 4 {
			log.Fatal("出于安全原因不再支持命令行参数传入密码；请设置 OMNIX_ADMIN_PASSWORD 或通过 stdin 提供")
		}
		if len(os.Args) != 3 {
			log.Fatal("用法: OMNIX_ADMIN_PASSWORD=<pw> omnix init-admin <username>  (或通过 stdin 提供密码)")
		}
		password, err := readInitAdminPassword()
		if err != nil {
			log.Fatal(err)
		}
		result, err := app.InitAdminCmd(os.Args[2], password)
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
