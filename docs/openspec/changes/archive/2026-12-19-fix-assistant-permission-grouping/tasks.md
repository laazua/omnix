# Tasks

## 1. 修复与验证

- [x] 1.1 在 `internal/store/rbac.go` 修正 AI 助手权限种子（`assistant` 为 group，三个子权限 parent=assistant）；补充 store 测试验证 parent_id 分组正确，`go test ./internal/store -run Assistant -count=1` 通过。
- [x] 1.2 运行 `make fmt vet test`；按门禁运行 `make e2e`（若需要）并记录结果；`openspec validate fix-assistant-permission-grouping --strict` 通过。
