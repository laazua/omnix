# Proposal

## Why

开发与联调过程中，数据库会积累大量从云端同步或测试生成的资源及其关联记录，手工逐表删除容易遗漏并留下悬空的工单、发布任务或诊断记录。需要一个仅开发使用的 CLI，在单个事务内安全重置资源域数据，同时保留账号、凭证与系统配置。

## What Changes

- 新增开发专用命令行工具 `cmd/omnix-devtool`，不纳入正常 `make build` 发布产物。
- 支持清理资源域数据：`resource`、`resource_log`、`action_log`、引用资源的 `ticket`/`ticket_log`、`release_task`/`release_task_run` 及其关联 `release_sign_request`、`diagnosis_connection_resource`、引用资源的 `diagnosis_run`。
- 保留用户与权限、云账号、认证凭证、模型配置、发布设置及不关联资源的记录；不重置自增序列。
- 默认仅展示目标 SQLite 数据库路径与各表待删除行数，显式传入 `--yes` 才在事务内执行清理。

## Capabilities

### New Capabilities

- `dev-resource-reset`: 定义开发专用资源域数据重置 CLI 的清理边界、事务性、数据保留、预演确认与仅接受显式 SQLite 路径的行为。

### Modified Capabilities

无。

## Impact

- 新增 `cmd/omnix-devtool/` 入口。
- 在 `internal/store` 新增资源域重置逻辑及测试。
- 不改变现有 HTTP API、前端页面或正常构建产物。
