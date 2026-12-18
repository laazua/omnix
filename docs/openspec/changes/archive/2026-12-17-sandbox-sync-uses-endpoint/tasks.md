# Tasks

## 1. 沙盒 provider 支持 endpoint

- [x] 1.1 修改 `internal/cloud/sandbox_provider.go`：当云账号配置 endpoint 时通过现有 endpoint mock API 拉取实例，未配置 endpoint 时保留内置样例；验证新增测试覆盖 endpoint 优先与无 endpoint 回退
- [x] 1.2 补充 `internal/cloud` 回归测试：sandbox 模式下配置 endpoint 的账号同步返回 cloud-sandbox 数据、未配置 endpoint 仍返回内置样例、指定账号同步不受影响；验证 `go test ./internal/cloud -count=1` 通过

## 2. 整体验证

- [x] 2.1 运行 `make fmt vet test`，并用本地 cloud-sandbox + Omnix sandbox 模式手工冒烟确认可同步新建实例；记录未覆盖的手工步骤风险

## Workflow follow-up

- 验收后归档 change 并同步主 specs。
