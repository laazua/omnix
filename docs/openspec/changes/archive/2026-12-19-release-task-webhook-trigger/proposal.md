# Proposal

## Why

发布任务目前只能在 Omnix 页面手动触发，无法与代码仓库联动。需要为每个发布任务提供可配置到代码仓库的 webhook，使仓库在代码相关操作后能自动触发任务执行，减少手工发版步骤。

## What Changes

- 为发布任务新增 per-task webhook 配置：每个任务自动生成独立、高熵 webhook token 与对应 webhook URL（`POST /api/release/webhooks/{token}`，URL 不暴露任务 ID）。
- 新增公开 webhook 接收端点：校验 token 后触发对应任务执行；不依赖用户会话/CSRF，不解析 Git 平台特定事件/分支（通用触发，由仓库端决定何时调用）。
- 任务已处于 `running` 或当前状态不可执行时，webhook 返回 `409`，不排队；成功触发时创建运行并异步执行，响应不泄露内部细节。
- 支持 webhook token 生命周期管理：查看/复制 webhook URL、重新生成 token（旧 URL 立即失效）、禁用/启用 webhook。
- 运行记录/任务日志标记触发来源为 `webhook`（与手动触发区分），便于审计。
- 前端发布任务页面展示 webhook URL 与管理操作；后端补充存储、API、测试与 OpenSpec 规范。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: 新增发布任务 webhook 触发与 token 生命周期管理要求（per-task webhook URL/token、通用触发、不可执行时 409、触发来源审计、权限与安全约束）。

## Impact

- 后端：`internal/domain`（任务/webhook 字段）、`internal/store`（迁移、token 生成/轮换/查询、按 token 查任务）、`internal/httpapi`（webhook 端点免 CSRF/会话、任务管理 API 响应/轮换接口、路由注册）、`internal/releaseexec`（记录触发来源）。
- 前端：`web/src/views/ReleaseTasks.vue`、`web/src/api/*`（展示/复制 webhook URL、轮换/启停操作）。
- API：新增 `POST /api/release/webhooks/{token}`；发布任务详情/列表增加 webhook 相关安全字段（不返回明文 token 以外的必要信息需按设计收敛）；新增轮换/启停管理接口（具体路径在 design 定稿）。
- 数据：`release_task` 增加 webhook token/启用状态等字段（兼容既有数据，存量任务补齐 token）。
- 安全：webhook token 视为密钥（不入日志、不在错误中回显）；端点限暴露信息；保持现有发布权限边界。
