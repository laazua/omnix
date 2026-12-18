# Tasks

## 1. 资源动作 URL SSRF 防护

- [x] 1.1 在 `internal/httpapi/actions.go` 复用安全 endpoint 校验动作目标 URL（加载/渲染/执行前），并禁止 webhook 跟随重定向；补单测覆盖内网/元数据/重定向目标被拒绝，验证 `go test ./internal/httpapi -run Action -count=1` 通过。
- [x] 1.2 为资源动作触发路径补功能回归测试（合法外部 URL 仍可生成/触发，非法目标被拒绝且记录失败审计），验证 `go test ./internal/httpapi -run ResourceAction -count=1` 通过。

## 2. 云沙盒认证 fail-closed

- [x] 2.1 在 `cmd/cloud-sandbox/main.go` 与 `internal/cloudsandbox/server.go` 对空用户名/密码做 fail-closed（启动或认证拒绝）；补单测验证空凭据/错误凭据被拒绝、正确凭据可登录，验证 `go test ./internal/cloudsandbox -count=1` 通过。

## 3. 登录限速与可信代理

- [x] 3.1 在 `internal/httpapi` 实现登录失败限速（IP+用户名窗口/冷却，内存实现）并补单测/并发安全测试（`-race`），验证 `go test -race ./internal/httpapi -run Login -count=1` 通过。
- [x] 3.2 实现可信代理下客户端地址解析（`OMNIX_TRUSTED_PROXIES` + XFF 规则），补测试覆盖伪造 XFF 与可信代理场景；更新 README/.env.example 说明，验证 `go test ./internal/httpapi -run TrustedProxy -count=1` 通过。

## 4. 集成验证

- [x] 4.1 运行并通过项目门禁：`make fmt vet test`；对受影响包运行 `go test -race ./internal/httpapi ./internal/cloudsandbox ./internal/store`；必要时运行 `make e2e`，记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change security-hardening-p2`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
