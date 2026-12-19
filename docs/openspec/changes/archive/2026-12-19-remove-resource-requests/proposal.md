# Proposal

## Why

Omnix 当前不再需要工单/资源申请审批流程；保留该功能会增加维护面（路由、页面、API、权限、测试、规范）。需要按确认范围整体移除工单功能入口与实现。

## What Changes

- 移除工单前端路由与页面：`/tickets`、`/tickets/new`、`/tickets/:id` 及对应 Vue 页面/导航入口/首页与资源详情中的工单入口。
- 移除工单后端 API 与实现：`/api/tickets*` handler、store、domain、相关测试。
- 移除工单相关 RBAC 权限种子与默认角色授权（`resource.tickets` / `resource.tickets.approve` / `resource.tickets.manage`）及前端权限引用。
- 移除 `resource-requests` 主规范能力，并更新引用工单的现有规范（web-frontend/resource-ledger/dev-resource-reset/code-quality-gates）为不含工单的行为。
- **不做破坏性数据迁移**：保留现有 `ticket` / `ticket_log` 表与历史数据（按确认的方案 A）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `resource-requests`: 移除工单/资源申请审批能力（能力退役）。
- `web-frontend`: 移除工单页面/API/UI 入口要求。
- `resource-ledger`: 移除与工单相关的删除保护/角色描述要求。
- `dev-resource-reset`: 移除与工单表/引用相关的重置要求（保留现有表数据不做破坏性迁移）。
- `code-quality-gates`: 移除工单相关并发/守卫测试要求（如适用）。

> 说明：RBAC 默认权限种子/默认角色绑定也会移除工单权限码（实现层），但 `rbac-access-control` 主规范无工单专属条款，故不做 spec delta。

## Impact

- 前端：`web/src/router/index.ts`、`web/src/App.vue`、`web/src/views/Tickets.vue`/`TicketForm.vue`/`TicketDetail.vue`、`web/src/views/Home.vue`/`ResourceDetail.vue`、`web/src/api/client.ts`、相关组件/测试。
- 后端：`internal/httpapi/handlers.go`/`api.go` 工单 handler、`internal/store` 工单存储与迁移引用、`internal/domain` 工单模型、相关测试。
- RBAC：`internal/store/rbac.go` 默认权限与角色映射、前端权限判断。
- OpenSpec：`docs/openspec/specs/resource-requests/spec.md` 及引用工单的规范 delta。
- 数据：保留 `ticket` / `ticket_log` 表与数据；不删除历史数据。
