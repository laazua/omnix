package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"omnix/internal/store"

	_ "modernc.org/sqlite"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("omnix-devtool", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dbPath := fs.String("db", "", "本地 SQLite 数据库文件路径（必填）")
	yes := fs.Bool("yes", false, "确认执行清理；不传时仅预演")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "用法: omnix-devtool --db <本地 SQLite 文件> [--yes]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "不支持位置参数")
		fs.Usage()
		return 2
	}
	path := strings.TrimSpace(*dbPath)
	if path == "" {
		fmt.Fprintln(stderr, "缺少必填参数: --db <本地 SQLite 文件>")
		fs.Usage()
		return 2
	}
	info, err := os.Stat(path)
	if err != nil {
		fmt.Fprintf(stderr, "无法访问数据库文件 %s: %v\n", path, err)
		return 1
	}
	if !info.Mode().IsRegular() {
		fmt.Fprintf(stderr, "目标不是本地 SQLite 文件: %s\n", path)
		return 1
	}
	db, err := openSQLite(path)
	if err != nil {
		fmt.Fprintf(stderr, "打开数据库失败: %v\n", err)
		return 1
	}
	defer db.Close()

	counts, err := store.ResetResourceDomain(db, *yes)
	if err != nil {
		fmt.Fprintf(stderr, "执行失败，数据库未修改: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "数据库: %s\n", path)
	if *yes {
		fmt.Fprintln(stdout, "模式: 执行")
	} else {
		fmt.Fprintln(stdout, "模式: 预演（未修改数据库）")
	}
	for _, item := range counts.Tables {
		fmt.Fprintf(stdout, "%s: %d\n", item.Table, item.Rows)
	}
	fmt.Fprintf(stdout, "合计: %d\n", counts.Total)
	if !*yes {
		fmt.Fprintln(stdout, "未执行清理；确认后追加 --yes 执行")
	}
	return 0
}

func openSQLite(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
