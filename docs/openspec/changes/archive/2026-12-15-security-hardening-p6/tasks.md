# Tasks

## 1. 输入边界与资源删除保护

- [x] 1.1 在 `internal/httpapi/api.go` 为 `readJSON` 增加请求体大小上限；在 `internal/store/store.go` 为密码哈希/校验增加长度上限（KDF 前拒绝）；补单测/回归测试，验证 `go test ./internal/httpapi ./internal/store -run 'Password|ReadJSON|Login' -count=1` 通过。
- [x] 1.2 在 `internal/store/store.go` 的 `DeleteResource` 增加未完成工单引用检查（存在待处理/处理中工单时拒绝删除）；补 store/API 回归测试，验证 `go test ./internal/store ./internal/httpapi -run DeleteResource -count=1` 通过。
- [x] 1.3 调整 `cmd/omnix/main.go`（及必要的 app 入口）使 `init-admin` 仅从 `OMNIX_ADMIN_PASSWORD` 或 stdin 读取密码，拒绝 argv 明文密码旧用法；更新 README/.env.example；补测试，验证 `go test ./internal/app -count=1` 通过。

## 2. 集成验证

- [x] 2.1 运行并通过项目门禁：`make fmt vet test`；对受影响包运行 `go test -race ./internal/store ./internal/httpapi ./internal/app`；必要时运行 `make e2e`，记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change security-hardening-p6`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
