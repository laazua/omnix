# Proposal

## Why

审计剩余可收口项：密码校验对超长输入无上限，PBKDF2 会被放大为 CPU/内存消耗（#36）；删除资源时未阻断关联的进行中回收工单，导致工单卡死（#33）；`init-admin` 通过命令行参数接收密码，存在本机进程参数/历史泄露风险（#24）。#31（并发重复回收工单）经代码确认已由现有 pending-release 唯一索引与冲突处理覆盖，本次不重复实现。

## What Changes

- 为登录/密码处理增加输入长度上限（请求体与密码字节长度），超限拒绝并返回明确错误。
- 资源删除前检查未完成工单引用；存在引用时拒绝删除并提示（避免回收工单卡死）。
- `init-admin` 改为从 `OMNIX_ADMIN_PASSWORD` 或 stdin 读取密码；拒绝/弃用 argv 明文密码形式。
- 补齐单测/回归测试与文档。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `resource-ledger`: 删除资源时必须保护未完成工单引用完整性。
- `web-security`: 认证输入必须有大小边界，防止密码哈希放大 DoS。

## Impact

- 后端：`internal/httpapi/api.go`（JSON body limit）、`internal/store/store.go`（密码长度校验、删除资源保护）、`cmd/omnix/main.go`/`internal/app/*`（init-admin 密码来源）。
- 测试：`internal/httpapi/*_test.go`、`internal/store/*_test.go`、`internal/app/*_test.go`。
- 文档：README/.env.example（init-admin 用法）。
