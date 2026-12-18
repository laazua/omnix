# Proposal

## Why

当前 webhook 连接器在请求内同步执行并立即写入结果，无法支撑长耗时任务，也无法让外部系统回写最终执行状态。需要让 webhook 操作具备可追踪的执行状态与回写能力，使 Omnix 作为编排入口能看到“已触发/执行中/成功/失败”的闭环。

## What Changes

- webhook 触发改为异步执行：先记录 `running` 审计并立即返回页面反馈，再后台调用目标 webhook，完成后更新同一条审计为 `success/failed`。
- 为每次 webhook 触发生成回调 token；提供回调接口供受信外部系统按 token 回写最终状态与结果摘要。
- 资源详情操作审计展示更新时间/最终状态（复用现有审计区块）。
- v1 不做重试队列、不做通用任务编排、不做回调签名体系（先用 per-record 随机 token）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `resource-actions`: webhook 执行改为可追踪（异步执行状态更新 + 回调回写）。

## Impact

- 代码：`internal/app/actions.go`（异步执行/回调 token）、`internal/app/handlers.go`（回调路由、触发流程）、`internal/app/db.go`（action_log 增加字段与更新接口）、模板/测试。
- 数据：`action_log` 增加回调 token/更新时间字段（自动迁移）。
- 安全：回调接口凭随机 token 鉴权；不暴露管理权限；仍限制 webhook 目标 http/https。
- 依赖：无。

## Assumptions

- v1 回调鉴权使用 per-action 随机 token（通过请求头或表单字段传入），不引入额外密钥系统。
- 外部系统回写为幂等更新同一条记录状态/原因。
- 若外部系统不回调，则以实际 HTTP 请求结果为准（异步执行完成后自动落库）。
