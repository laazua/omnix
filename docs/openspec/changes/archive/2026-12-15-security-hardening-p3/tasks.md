# Tasks

## 1. 会话令牌 TTL 与用户绑定

- [x] 1.1 在 `internal/store` 增加用户 `session_version`（迁移默认 1）及读取/递增接口；补 store 测试验证迁移与递增，验证 `go test ./internal/store -run SessionVersion -count=1` 通过。
- [x] 1.2 在 `internal/httpapi/session.go` 实现带签发/过期时间与 `session_version` 的签名会话、过期/版本不匹配校验；补单测覆盖过期、篡改、版本不匹配，验证 `go test ./internal/httpapi -run Session -count=1` 通过。

## 2. 敏感变更失效与 Cookie Secure

- [x] 2.1 在密码修改/角色更新/用户删除等路径递增或失效会话版本，并确保旧会话访问返回 401；补 API 回归测试，验证 `go test ./internal/httpapi -run SessionInvalidation -count=1` 通过。
- [x] 2.2 按可信 HTTPS 上下文设置会话/CSRF cookie `Secure`（复用可信代理判断）；补测试覆盖 HTTPS/代理/本地 HTTP；更新 README/.env.example（TTL/Secure 说明），验证 `go test ./internal/httpapi -run SecureCookie -count=1` 通过。

## 3. 集成验证

- [x] 3.1 运行并通过项目门禁：`make fmt vet test`；对受影响包运行 `go test -race ./internal/httpapi ./internal/store`；运行 `make e2e`（登录流程受影响），记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change security-hardening-p3`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
