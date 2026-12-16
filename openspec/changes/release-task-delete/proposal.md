# Proposal

## Why

发布任务列表缺少删除操作，误创建或废弃任务无法清理。

## What Changes

- 新增发布任务删除能力：`DELETE /api/release/tasks/{id}`（`release.tasks` 权限），运行中任务拒绝删除；删除时一并清理运行记录。
- 发布任务列表操作列新增“删除”按钮（确认后执行，运行中禁用）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: 支持删除非运行中的发布任务（含运行记录清理）。

## Impact

- 后端：`internal/store/release.go`、`internal/httpapi/release.go`、`internal/httpapi/handlers.go`、store 测试。
- 前端：`web/src/api/client.ts`、`web/src/views/ReleaseTasks.vue`。
