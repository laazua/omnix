# Proposal

## Why

当前会话为仅包含用户名的无状态签名 cookie：无过期时间（#12）、改密/角色变更/删除用户后旧会话仍可用（#13/#14）、会话不绑定用户状态，且 cookie 未按 HTTPS/代理场景设置 `Secure`（#15）。P2 已加固登录入口，但会话生命周期仍存在被盗用后长期有效的风险。

## What Changes

- 会话令牌增加签发时间与过期时间（TTL），过期后必须重新登录。
- 会话令牌绑定用户状态（如用户存在性/密码版本或会话版本）；密码修改、用户删除/禁用、角色/权限变更后旧会话失效。
- Cookie 安全属性：`HttpOnly`/`SameSite` 保持，按可信 HTTPS/代理场景设置 `Secure`（不破坏本地 HTTP 开发）。
- 补齐单测/回归/竞态相关验证。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `web-security`: 会话必须具备过期、失效与安全 cookie 策略。
- `rbac-access-control`: 用户凭据/角色等安全敏感变更后，旧会话不得继续获得原有访问能力。

## Impact

- 后端：`internal/httpapi/session.go`、`internal/httpapi/api.go`、`internal/store/*`（用户会话版本/密码版本字段与迁移）、`internal/httpapi/rbac_api.go`/用户管理路径。
- 测试：`internal/httpapi/*_test.go`、`internal/store/*_test.go`。
- 文档：README/.env.example（TTL/Secure 策略说明）。
- 非范围：密钥 KDF/轮换（P4）；CI/沙盒工程（P5）；多端会话管理 UI。
