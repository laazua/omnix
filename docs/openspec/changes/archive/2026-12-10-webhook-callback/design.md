# Design

## Context

见 `proposal.md`。当前 webhook 在 `handlers.go` 内同步调用 `executeWebhook` 并写入一条 `action_log`（`db.go`）。`action_log` 无 token/更新时间。全局 `csrfGuard` 保护所有 POST。

## Goals / Non-Goals

**Goals:**
- webhook 触发异步化：先 `running`、后台执行、更新最终状态。
- 提供 token 保护的回调接口供外部系统回写最终状态/摘要。
- 详情页可见更新后的状态。

**Non-Goals:**
- 不做重试队列/任务编排/签名回调。
- 不做通用事件总线。

## Decisions

### 1) action_log 扩展

- 决定：`action_log` 增加 `callback_token TEXT NOT NULL DEFAULT ''`、`updated_at TEXT NOT NULL DEFAULT ''`；`initDB` 自动 ALTER。新增 `insertActionLog`（返回 id）与 `updateActionLogStatus(id,status,reason)`。
- 原因：最小 schema 变更，复用现有表。

### 2) 异步执行

- 决定：webhook 触发时先校验/渲染目标；非法则按现有方式记录 failed 并报错。合法则插入 `running` 记录（含 token），立即 302 回资源页提示“已触发（执行中）”；启动 goroutine 执行 HTTP 请求并 `updateActionLogStatus` 为 `success/failed`。
- 原因：不阻塞用户；HTTP 结果仍自动落库。
- 备选：全同步+仅回写。否决：长任务会卡请求。

### 3) 回调接口

- 决定：`POST /action-callbacks/{id}`，表单字段 `token`、`status`（success/failed）、`reason`。按 id+token 查记录并更新。token 用 `crypto/rand` 生成 32 字节 hex；比较用常量时间。
- 原因：简单、可被外部系统直接调用。
- 备选：Authorization header。也可支持，但 v1 表单字段足够。

### 4) CSRF/登录豁免

- 决定：`csrfGuard` 与 `authGuard` 对 `/action-callbacks/` 路径豁免（该路径不依赖会话，凭 callback token 鉴权）。
- 原因：外部系统无浏览器会话/CSRF token。
- 风险：豁免面最小（仅该前缀），且必须 token 匹配才更新。

### 5) 可见性

- 决定：操作审计列表继续展示 status/reason；补充更新时间列（有值时展示）。不新增独立页面。

## Risks / Trade-offs

- [进程重启丢失进行中 goroutine] → 记录保持 `running`，可由外部回写或人工识别；v1 可接受。
- [回调 token 泄露] → per-record 随机 token、仅能更新单条状态；建议 HTTPS。
- [CSRF 豁免] → 仅 `/action-callbacks/` 前缀，且必须 token 匹配。

## Migration Plan

- 启动时自动加列；旧记录 token/updated_at 为空。
- 回滚：回退版本；新增列不影响旧代码读取（旧代码不选这些列）。

## Open Questions

（无）
