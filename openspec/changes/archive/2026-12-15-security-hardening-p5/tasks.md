# Tasks

## 1. CI 门禁

- [x] 1.1 移除/禁用 `.github/workflows/pr-automation.yml` 中的自动合并行为（不再仅凭 CI 成功合并）；保留最小必要流程并更新说明，验证 workflow 内容符合“无自动合并”。
- [x] 1.2 将 `.github/workflows/ci.yml` 与 `.github/workflows/auto-pr.yml` 的 actions 固定到 commit SHA（带版本注释），验证文件中无可变 tag 引用。

## 2. Cloud sandbox 加固

- [x] 2.1 在 `cmd/cloud-sandbox/main.go`/`internal/cloudsandbox/server.go`：默认监听 `127.0.0.1:8793`、拒绝已知不安全默认密码、`rand.Read` 失败 fail-closed、HTTP server 超时；补测试，验证 `go test ./internal/cloudsandbox -count=1` 通过。
- [x] 2.2 更新 README/.env.example（如有）说明 sandbox 安全默认值；验证 `make fmt vet test` 通过。

## 3. 集成验证

- [x] 3.1 运行并通过项目门禁：`make fmt vet test`；对受影响包运行 `go test -race ./internal/cloudsandbox ./internal/app`；记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change security-hardening-p5`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
