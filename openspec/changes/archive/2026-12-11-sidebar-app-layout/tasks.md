# Tasks

## 1. 路由与占位页

- [x] {k} 新增 `web/src/views/Placeholder.vue`（标题+说明）并在 `web/src/router/index.ts` 注册 `/roles`、`/permissions`、`/pipelines`、`/assistant` 占位路由；验证路由可访问且不影响现有路由
- [x] {k} 为路由/菜单提供标题元信息（用于 Header 显示）；验证各页面标题可正确映射

## 2. 侧边栏+Header+Main 布局

- [x] {k} 重构 `web/src/App.vue`：登录后渲染可折叠侧边栏（分组菜单：系统管理/资源管理/流水线管理/AI助手）+ Header（当前页标题、用户、退出）+ Main；登录页保持原布局；验证角色菜单过滤与折叠可用
- [x] {k} 在 `web/src/style.css` 增加 app-shell 布局样式（侧边栏、折叠态、header、main、移动端堆叠）；验证桌面为侧边布局、窄屏可用且登录页不受影响

## 3. 验证

- [x] 3.1 运行 `make web`（或 `npm -C web run build`）并手工冒烟：登录、菜单跳转、折叠、占位页、已有资源/工单/用户/云账号页面；确认无 API/鉴权改动

## Workflow follow-up

- 人工审核 proposal/design/tasks 后再执行 `/openspec-apply-change sidebar-app-layout`。
- 实现合并后归档本 change（本 change `skip_specs: true`，无主 spec delta 同步）。
