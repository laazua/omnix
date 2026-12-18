# Tasks

## 1. 目录迁移

- [x] 1.1 将现有 Go 业务源码与测试迁移到 `internal/app/`（`package app`），新增 `cmd/omnix/main.go` 入口（调用 app.Run/InitAdmin）；`go build ./cmd/omnix` 与 `go test ./...` 通过。

## 2. 脚本与文档

- [x] 2.1 更新 `e2e/start-server.sh`、`.github/workflows/ci.yml`、`README.md` 的构建/运行命令为 `./cmd/omnix`；`cd e2e && npm test` 通过。

## 3. 验证

- [x] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 通过，并确认根目录无散落业务 `.go` 源码。

## Workflow follow-up

- 人工审核方案，确认后再实现。
- 归档 go-project-layout（无行为契约变更，按 spec 记录结构约束）。
