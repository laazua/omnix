# Tasks

## 1. 会话密钥与登录 CSRF

- [x] 1.1 在 `internal/httpapi/session.go`（及必要的 app 启动路径）实现会话密钥加载校验：`OMNIX_SECRET` 缺失或为已知默认值时返回明确错误；启动路径 fail-fast。补单测覆盖默认值/空值拒绝、显式密钥通过，并验证 `go test ./internal/httpapi ./internal/app` 通过。
- [x] 1.2 移除 `csrfGuard` 对 `/api/login` 的豁免，确保登录与其他写请求同等校验；为登录前提供 CSRF 引导（`/api/me` 未登录时返回 401 但携带 csrf，或等价最小方案）并更新 `web/src` 登录流程先获取 token。补接口测试与前端构建验证（`go test ./internal/httpapi`、`cd web && npm run build`）。

## 2. 资源导出鉴权

- [x] 2.1 在 `internal/httpapi/handlers.go` 为 `exportCSV`（`/api/export`、`/export`）增加登录与 `resource.list` 权限校验，未授权不返回数据。补回归测试覆盖未登录 401/拒绝、无权限 403、有权限导出成功，并验证 `go test ./internal/httpapi` 通过。

## 3. RBAC 授权作用域防自提权

- [x] 3.1 在 `internal/httpapi/rbac_api.go`/`internal/store` 增加统一的权限作用域校验：创建/更新用户分配角色、更新角色绑定权限时，目标权限集必须是调用者有效权限子集。补单测/接口测试覆盖 #4/#5（自提权被拒绝、合法子集允许、管理员正常操作），并验证 `go test ./internal/httpapi ./internal/store` 通过。
- [x] 3.2 为关键权限比较/校验逻辑补充边界回归（含空角色/空权限集）与必要的 fuzz/bench（若引入新纯函数），并验证 `go test -run TestRBAC -count=1 ./...`（或等价定向测试）通过。

## 4. 发布凭据使用授权边界

- [x] 4.1 在 `internal/httpapi/release.go`（及必要的 store 校验）对引用 `credential_id` 的任务创建/更新/运行强制要求 `release.auth`；不满足返回 403 且不执行/不泄露密文。补接口测试覆盖仅 `release.tasks` 被拒绝、具备 `release.auth` 成功路径，并验证 `go test ./internal/httpapi ./internal/store` 通过。

## 5. 管理员引导安全语义

- [x] 5.1 在 `internal/store/store.go`/`internal/app/run.go` 收敛 `InitAdmin`：拒绝空用户名/密码；启动引导仅在管理员不存在时创建，已存在则跳过且记录日志（不覆盖密码/角色）。补单测覆盖空密码拒绝、已存在不覆盖、首次创建成功，并验证 `go test ./internal/store ./internal/app ./cmd/...` 通过。

## 6. 文档与门禁验证

- [x] 6.1 更新 `.env.example`/README 说明 `OMNIX_SECRET` 必填（非默认）与管理员引导语义；确认变更说明与 specs 一致并验证文档命令可执行。
- [x] 6.2 运行并通过项目门禁：`make fmt vet test`；涉及并发路径按 AGENTS 补充 `go test -race`（至少覆盖修改包）；记录结果。若前端有改动则运行 `make e2e`（或说明未改动前端运行时的最小验证）。

## Workflow follow-up

- 归档前确认 proposal/design/specs/tasks 与实现一致，按 openspec-archive 流程归档 change。
