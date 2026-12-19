# Tasks

## 1. 实现与验证

- [x] 1.1 在 `cmd/ca-agent/main.go` 增加顶层 help 处理并输出子命令 usage；补充/执行验证（`go run ./cmd/ca-agent -h`、`go test ./cmd/ca-agent/... ./internal/caagent/... -count=1`）。
- [x] 1.2 运行 `make fmt vet test`；按门禁执行 `make e2e`（若需提交）；`openspec validate ca-agent-cli-help --strict` 通过。
