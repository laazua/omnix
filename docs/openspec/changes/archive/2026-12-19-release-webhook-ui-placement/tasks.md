# Tasks

## 1. 前端入口调整

- [x] 1.1 在 `web/src/views/ReleaseTasks.vue` 将 Webhook 配置从日志详情卡片移到独立 Webhook 面板（列表行 `Webhook` 按钮打开），并在编辑已有任务抽屉展示同一配置；手工验证 `release.tasks` 用户可见/可复制/可轮换/可启停，`release.logs` 仅查看日志不受影响。
- [x] 1.2 运行 `cd web && npm run -s build` 通过；按门禁运行 `make e2e`（若受影响则更新）并记录结果。

## Workflow follow-up

- 如需正式跟踪，归档该 change（skip_specs）。
