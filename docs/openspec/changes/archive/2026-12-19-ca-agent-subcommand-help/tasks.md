# Tasks

## 1. 实现与验证

- [x] 1.1 实现 `ca-agent help <command>` 分发并为各子命令补充说明/示例 usage；手工验证 `-h`/`help <command>` 输出，`go test ./internal/caagent/... -count=1` 通过。
- [x] 1.2 运行 `make fmt vet test`；按门禁执行 `make e2e`（若需提交）；`openspec validate ca-agent-subcommand-help --strict` 通过。
