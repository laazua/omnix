# Design

## Context

见 `proposal.md`。当前发布任务（`release_task`）仅支持手动触发（`POST /api/release/tasks/{id}/run`，会话+CSRF+`release.tasks`），执行由 `MarkReleaseTaskRunning` + `releaseexec.Run` 异步完成；运行记录保存 `created_by`。无 webhook 字段/端点/审计来源。现有敏感字段（凭证/云账号等）走 `EncryptSecret/DecryptSecret`。

## Goals / Non-Goals

**Goals:**
- per-task webhook URL/token（方案 1），合法 POST 触发异步执行。
- 通用触发（不解析平台 payload/分支）；running/不可执行返回 409。
- token 自动生成、可复制、可轮换、可禁用/启用；存量任务迁移补齐。
- 触发来源可审计；不泄露内部错误/敏感信息。

**Non-Goals:**
- 不做 GitHub/GitLab 签名协议适配、事件类型/分支过滤、排队/重试调度。
- 不新增外部消息系统；不改变现有手动执行权限模型。

## Decisions

- **端点形态**：`POST /api/release/webhooks/{token}`（公开路由，不要求会话/CSRF）。备选：`/api/release/tasks/{id}/webhook`+header。选前者：不暴露任务 id、仓库配置最通用。
- **鉴权**：token 为高熵随机值（如 32 bytes base64url）；按 token 查任务并用常量时间比较确认；禁用/缺失/不匹配统一 401/404 类泛化拒绝（不泄露存在性细节）。备选：HMAC 平台签名（与通用触发冲突）。
- **存储**：`release_task` 新增 `webhook_token`（加密存储，`EncryptSecret`）与 `webhook_enabled`（bool/int，默认启用）。展示 URL 时解密 token 仅返回给具备 `release.tasks`（或现有任务管理权限）的用户；token 不写日志/错误。备选：明文存储（更简单但弱于现有密钥处理）。
- **迁移**：InitDB/迁移为存量任务补齐 token 与 enabled 默认值；保持既有字段/行为兼容（SQLite/PG 双库）。
- **触发流程**：webhook handler -> 查 token 对应任务 -> 校验 enabled/可执行 -> 以触发来源 `webhook` 创建 run/标记 running（复用原子状态转换）-> `go releaseexec.Run(taskID)`；不可执行返回 409。Run/记录链路增加可传入 actor/source（默认兼容现有手动触发 createdBy）。
- **管理接口/UI**：任务详情返回 webhook URL（或可拼装字段）；新增管理动作：`POST /api/release/tasks/{id}/webhook/regenerate`、`POST /api/release/tasks/{id}/webhook/enable`（或等价单接口）。前端任务页提供复制 URL/轮换/启停。具体路径实现时保持 REST 风格与现有权限校验一致。
- **响应/安全**：仅 POST；body 忽略或限制大小；成功 200/202 JSON（含 task_id/run_id 等非敏感标识）；错误使用泛化消息；记录最小审计（来源 webhook、任务、时间）。

## Risks / Trade-offs

- [URL 即凭证，泄露即触发] → 高熵 token、支持轮换/禁用、HTTPS 部署；不入日志。
- [通用触发无事件过滤] → 仓库端配置事件；后续可加过滤（不在本次范围）。
- [无队列] → 409 明确失败，调用方可重试；避免引入状态机。
- [存量任务补 token 迁移] → 迁移幂等；SQLite/PG 分支测试覆盖。

## Migration Plan

- 部署含迁移代码：新增列并为存量任务回填 token/enabled。
- 回滚：代码回滚；新增列保留（向前兼容），webhook 端点下线。

## Open Questions

<!-- None. -->
