# Design

## Context

见 `proposal.md`（Why）。当前会话在 `internal/httpapi/session.go` 中为 `base64(username).hmac` 的无状态 cookie，无 TTL、无用户状态绑定、无 Secure 策略。P2 已引入可信代理地址解析，可复用。

## Goals / Non-Goals

**Goals:**
- 为会话增加 TTL 与过期校验。
- 使密码/角色/用户删除等安全敏感变更后旧会话失效。
- 在可信 HTTPS 上下文设置 cookie `Secure`，本地 HTTP 不阻断。
- 保持实现简单（无会话存储服务）。

**Non-Goals:**
- 会话管理 UI/多端踢下线列表。
- 密钥 KDF/轮换（P4）。
- CI/沙盒工程加固（P5）。

## Decisions

### 1) 有状态版本号 + 签名令牌
- **选择**：会话 payload 包含 `username|issuedAt|expiresAt|sessionVersion`，HMAC-SHA256 签名；`sessionVersion` 存于 `user` 表（新增列，默认 1）。校验时验证签名、过期时间、用户存在且版本匹配。
- **原因**：满足 TTL 与失效要求，改动小于引入服务端会话存储。
- **备选**：纯 JWT 库——引入依赖且无必要；服务端 session 表——更重。

### 2) 失效触发点
- **选择**：密码变更、用户角色变更、用户删除时递增/清除会话版本（删除即用户不存在，天然失效）；创建用户初始版本为 1。
- **原因**：覆盖 #13/#14 主要场景。
- **备选**：仅密码变更失效——遗漏角色提权/降权场景。

### 3) TTL
- **选择**：默认 12 小时，可通过 `OMNIX_SESSION_TTL`（Go duration，如 `12h`）覆盖；非法值回退默认。
- **原因**：简单可配置。

### 4) Secure Cookie
- **选择**：`r.TLS != nil` 或（请求来自可信代理且 `X-Forwarded-Proto=https`）时设置 `Secure`；复用 `OMNIX_TRUSTED_PROXIES` 判定。
- **原因**：兼容直连 TLS 与反代部署，不破坏本地 HTTP。
- **备选**：总是 Secure——本地 HTTP 登录失败。

## Risks / Trade-offs

- [无状态令牌在 TTL 内仍可短暂使用] → 通过版本号在敏感变更时失效；TTL 限制窗口。
- [新增 user 列需迁移] → SQLite/PG `ALTER TABLE ADD COLUMN` 兼容处理。
- [角色变更 bump 版本会踢掉当前正常会话] → 安全优先，可接受。

## Migration Plan

- 启动时迁移 `user.session_version`（默认 1）。
- 旧格式会话签名不匹配将被拒绝（用户需重新登录）。
- 验证：`make fmt vet test`、`go test -race ./internal/httpapi ./internal/store`、`make e2e`。

## Open Questions

- 无。
