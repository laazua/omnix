# Proposal

## Why

安全审计（`/tmp/omnix-sec-audit/FINAL-REPORT.md`，commit `e338f78`）发现多处可直接导致接管、越权或数据泄露的 P0 问题：默认会话密钥可伪造管理员会话/CSRF、登录 CSRF 豁免回归、资源导出接口无鉴权、RBAC 管理接口可自提权、发布任务可越界使用已存凭据、以及启动管理员引导可被空密码/重启覆盖滥用。需要先以最小改动收口这些可远程利用风险，再进入 P1（超时/竞态/SSRF/密钥派生）治理。

## What Changes

- 会话与请求校验：禁止使用默认/空 `OMNIX_SECRET` 启动（fail-fast）；移除 `/api/login` 的 CSRF 豁免，补齐 SPA 登录前 CSRF 引导。
- 导出鉴权：`GET /api/export` 与兼容 `GET /export` 要求已登录且具备资源读取权限，不再匿名返回台账。
- RBAC 授权边界：用户角色分配、角色权限变更时拒绝“授予超出调用者自身权限”的操作，阻止 `system.users`/`system.roles` 自提权。
- 发布凭据使用边界：发布任务创建/更新/运行在引用凭据时要求具备凭据使用授权（`release.auth`），阻止仅有 `release.tasks` 的主体越界调用已存凭据。
- 管理员引导收敛：`InitAdmin` 拒绝空密码；启动引导不再在每次启动静默覆盖既有管理员密码/角色（保留显式、安全的初始化语义）。
- 补齐回归测试（单测/接口测试/必要的竞态或 fuzz 场景）与文档/示例配置说明。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `web-security`: 写请求 CSRF 校验覆盖登录；会话签名密钥不得回退到已知默认值。
- `rbac-access-control`: 角色/权限管理必须阻止超出调用者权限范围的授权变更。
- `release-management`: 发布任务绑定或执行凭据时必须满足凭据授权边界。
- `resource-ledger`: 资源 CSV 导出必须经过鉴权与权限校验。

## Impact

- 后端：`internal/httpapi/session.go`、`internal/httpapi/handlers.go`、`internal/httpapi/api.go`、`internal/httpapi/rbac_api.go`、`internal/httpapi/release.go`、`internal/app/run.go`、`internal/store/store.go`、`internal/store/rbac_crud.go`、`internal/store/release.go`（按最终方案取舍）。
- 前端：`web/src/api/client.ts`、`web/src/views/Login.vue`（或等价登录引导）以支持登录前 CSRF token 获取。
- 配置/文档：`.env.example`、README（`OMNIX_SECRET` 要求与管理员初始化语义）。
- 测试：`internal/httpapi/*_test.go`、`internal/store/*_test.go`、必要的 `web`/`e2e` 回归。
- 非范围（明确不做）：HTTP 超时、工单/发版竞态修复、云账号 SSRF、加密 KDF/密钥轮换、会话过期/服务端会话重构、CI workflow 加固、sandbox 加固。
