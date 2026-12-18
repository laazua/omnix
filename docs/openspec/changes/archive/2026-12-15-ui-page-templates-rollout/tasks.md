# Tasks

## 1. 列表页迁移

- [x] 1.1 迁移资源/工单/用户/云账号列表页到 PageHeader + LoadingBlock + EmptyState + 统一反馈；验证筛选/跳转/操作不变，`make web` 通过。
- [x] 1.2 迁移角色/权限/发布任务/发布日志/发布凭据列表页到统一模板；验证列表加载、空状态、原有操作不变，`make web` 通过。

## 2. 详情与表单页迁移

- [x] 2.1 迁移资源/工单详情与表单页到统一页面头/反馈模式；危险删除/取消等操作使用 ConfirmDialog（至少覆盖关键危险操作）；验证取消不提交、提交反馈正确，`make web` 通过。
- [x] 2.2 迁移用户/角色/权限/云账号/发布相关表单页到统一模板与反馈；验证保存/校验错误展示正常，`make web` 通过。

## 3. 验证与收尾

- [x] 3.1 运行 `make web` 与项目门禁 `make fmt vet test`；按需手动冒烟关键页面（列表空态、表单保存、删除确认），记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change ui-page-templates-rollout`）。
- 实现完成后按项目流程归档 change。
