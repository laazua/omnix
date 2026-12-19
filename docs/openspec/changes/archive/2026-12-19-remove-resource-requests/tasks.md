# Tasks

## 1. 后端移除工单能力

- [x] 1.1 删除工单 domain/store/httpapi 实现与路由（`/api/tickets*`）、相关 DTO/模型；移除资源删除前工单保护逻辑；移除/调整受影响测试（ticket_* 测试、app_test/delete_resource_guard_test/dev_reset 等中的工单断言）。
- [x] 1.2 从 RBAC 默认权限种子与默认角色绑定中移除 `resource.tickets` / `resource.tickets.approve` / `resource.tickets.manage`；调整 RBAC 相关测试/断言（如有）。
- [x] 1.3 更新 dev-resource-reset：不再清理 `ticket`/`ticket_log`，调整代码与测试。

## 2. 前端移除工单入口

- [x] 2.1 删除 `Tickets.vue`/`TicketForm.vue`/`TicketDetail.vue`、`/tickets*` 路由、App 导航入口、Home/ResourceDetail 中工单入口与操作；移除 `api/client.ts` 工单方法与相关类型引用。
- [x] 2.2 清理前端残留引用（图标/文案/权限判断）并确保构建通过。

## 3. 规范与验证

- [x] 3.1 按 delta 更新主规范（resource-requests 退役、web-frontend/resource-ledger/dev-resource-reset/code-quality-gates 同步），`openspec validate remove-resource-requests --strict` 及 `openspec validate --all --strict` 通过。
- [x] 3.2 运行 `make fmt vet test`、`cd web && npm run -s build`、`make e2e`（按门禁）并记录结果；确认 `rg` 无残留工单路由/入口引用（历史数据表名除外）。
