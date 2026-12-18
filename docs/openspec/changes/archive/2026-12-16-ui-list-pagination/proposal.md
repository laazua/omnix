# Proposal

## Why

系统中列表表格无分页，数据增多后页面过长、定位困难。

## What Changes

- 新增通用前端分页组件（页码/每页条数/总数）。
- 为所有列表表格接入分页（本地 slice，不改后端 API）：Users/Roles/Permissions/Resources/Tickets/CloudAccounts/ReleaseAuth/ReleaseTasks/ReleaseLogs/DiagnosisLogs/Assistant 连接表/ResourceDetail 日志表/TicketDetail 日志表。
- 搜索/筛选变化时回到第 1 页。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-frontend`: 列表表格统一支持分页。

## Impact

- 前端：`web/src/components/Pager.vue` 及各列表/详情视图。
- 无后端/API 变更。
