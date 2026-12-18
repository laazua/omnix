# Proposal

## Why

P0 安全加固（#97）后，审计报告（`/tmp/omnix-sec-audit/FINAL-REPORT.md`）仍有可导致服务中断、数据竞争错乱、内网探测与敏感信息泄露的 P1 问题：发版运行记录清理会误关闭全局 DB、HTTP 无超时、云账号 endpoint 可触发 SSRF/大响应读取、工单/管理员守卫存在 TOCTOU 竞态、回收路由绕过工单权限、通知失败会回显 webhook token。需要在不引入会话模型重构与密钥体系迁移的前提下收口这些风险。

## What Changes

- 可用性：修复发版运行记录查询/清理误关闭全局 DB 句柄的问题；为 HTTP 服务增加合理超时。
- 云账号同步安全：校验云账号 endpoint（仅允许明确的 http/https 目标，阻断本地/内网/链路本地/元数据地址）；限制 endpoint 同步响应体大小。
- 并发一致性：为工单状态转换、资源分配/回收、回收工单创建、last-admin 守卫增加原子条件更新/事务保护，避免并发下重复分配、重复回收工单或管理员锁死。
- 权限与敏感信息：资源回收入口与工单创建权限对齐；通知失败日志/接口结果不包含 webhook URL/token 等敏感信息。
- 补齐回归测试（单测/并发竞态/功能测试）与必要文档说明。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `release-management`: 发版运行记录保留/查询不得影响全局数据库可用性。
- `cloud-accounts`: 云账号 endpoint 必须经过安全校验；同步响应读取必须有大小上限。
- `resource-requests`: 工单状态转换与资源分配/回收必须原子防重；回收入口权限与工单权限一致。
- `rbac-access-control`: last-admin 保护必须在并发变更下保持原子有效。
- `expiry-notifications`: 通道发送失败记录/返回结果不得泄露 webhook 密钥或完整敏感 URL。

## Impact

- 后端：`internal/store/release.go`、`internal/store/store.go`、`internal/store/rbac_crud.go`、`internal/httpapi/api.go`、`internal/httpapi/release.go`、`internal/httpapi/handlers.go`、`internal/cloud/endpoint_provider.go`、`internal/cloud/sync_aliyun.go`、`internal/notify/notify.go`、`internal/app/run.go`。
- 测试：`internal/store/*_test.go`、`internal/httpapi/*_test.go`、`internal/cloud/*_test.go`、`internal/notify/*_test.go`（含 race 回归）。
- 文档/配置：README/.env.example（如需补充 endpoint/超时说明）。
- 非范围（明确不做）：会话过期/失效/绑定与 Cookie Secure（#12/#13/#14/#15）、加密 KDF/密钥轮换（#17/#22）、CI workflow/sandbox 加固（#8/#21/#23/#26）、登录限速（#27）。
