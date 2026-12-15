# Design

## Context

见 `proposal.md`（Why）。#31 经确认已有 `idx_ticket_pending_release` 唯一索引与冲突处理，本批不改。

## Goals / Non-Goals

**Goals:**
- 限制认证请求体与密码长度，阻断 PBKDF2 放大。
- 删除资源时阻断未完成工单引用，避免工单卡死。
- init-admin 不再通过 argv 接收密码。

**Non-Goals:**
- 全局所有 API 的细粒度 body limit 调优（先统一 JSON 入口上限）。
- 工单生命周期重构。

## Decisions

### 1) JSON body 上限 + 密码长度上限
- **选择**：`readJSON` 使用 `http.MaxBytesReader`（默认 1MiB）；`HashPassword`/`VerifyPassword` 在 KDF 前拒绝超过 256 字节的密码。
- **原因**：两层防护：入口限流 + 核心函数兜底。
- **备选**：只在 login handler 检查——漏其他密码路径。

### 2) 删除资源引用检查
- **选择**：`DeleteResource` 在事务内检查 `ticket` 中引用该 `resource_id` 且状态为未完成（`待处理`/`处理中`）的记录；存在则返回校验错误。
- **原因**：简单、与现有工单状态模型一致。

### 3) init-admin 密码来源
- **选择**：仅接受 `OMNIX_ADMIN_PASSWORD` 环境变量或 stdin（非空）；若检测到 argv 旧形式（`init-admin <user> <password>`）则报错提示新用法。
- **原因**：避免进程参数泄露。
- **备选**：继续兼容 argv——保留泄露面。

## Risks / Trade-offs

- [init-admin CLI 行为变化] → 文档/错误提示明确；CI/脚本需改用 env/stdin。
- [body limit 影响极端大请求] → 1MiB 对现有 API 足够。

## Migration Plan

- 更新 README/.env.example 的 init-admin 示例。
- 验证：`make fmt vet test`、`go test -race ./internal/store ./internal/httpapi ./internal/app`。

## Open Questions

- 无。
