# Tasks

## 1. 加密密钥校验与轮换

- [x] 1.1 在 `internal/store/cloud_account.go` 实现密钥校验（拒绝空/默认占位）、主/旧密钥加载、解密回退与加密仅用主密钥；补单测覆盖默认值拒绝、轮换回退、旧格式兼容，验证 `go test ./internal/store -run Encrypt -count=1` 通过。
- [x] 1.2 在 `internal/app/run.go`（或启动路径）增加加密密钥配置校验并更新 README/.env.example 轮换说明；补/调整相关测试，验证 `go test ./internal/app ./internal/store -count=1` 通过。

## 2. 集成验证

- [x] 2.1 运行并通过项目门禁：`make fmt vet test`；对受影响包运行 `go test -race ./internal/store ./internal/httpapi`；必要时运行 `make e2e`，记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change security-hardening-p4`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
