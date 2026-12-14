# Tasks

## 1. 前端交互

- [x] 1.1 调整 `web/src/views/Roles.vue`：权限按父权限组折叠，默认收起，标题显示已选/总数与展开状态；保留现有勾选与保存逻辑。验证：`npm -C web run build` 通过。
- [x] 1.2 调整 `web/src/views/Users.vue`：角色选择改为折叠面板，默认收起显示已选摘要，展开后可勾选；保留现有勾选与保存逻辑。验证：`npm -C web run build` 通过。
- [x] 1.3 在 `web/src/style.css` 补充两处折叠选择器的最小样式（不引入新依赖）。验证：桌面与窄屏不溢出。

## 2. 验证

- [x] 2.1 更新 `e2e/specs.spec.js` 中创建/编辑用户、角色的勾选步骤：先展开再勾选。验证：`npm -C e2e test` 通过。
- [x] 2.2 运行 `make fmt vet test web`，确认无回归。

## Workflow follow-up

- 归档时把“RBAC 管理选择器折叠展示”需求同步到主 `web-frontend` spec。
