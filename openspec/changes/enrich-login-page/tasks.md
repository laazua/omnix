# Tasks

## 1. 登录页布局与内容

- [x] 1.1 重写 `web/src/views/Login.vue` 为左右分栏：左侧产品介绍（Omnix 资源台账定位 + 4 个能力要点），右侧登录卡片表单；验证页面包含介绍区与表单区且登录表单字段/提交可用
- [x] 1.2 在 `web/src/style.css` 增加登录页样式（双栏、卡片、响应式窄屏堆叠），复用现有 CSS 变量；验证桌面为左右分栏、窄屏为上下布局且不影响其他页面样式

## 2. 交互与导航细节

- [x] 2.1 为登录提交增加 `loading` 状态（禁用按钮/文案切换），保留现有错误提示与登录成功跳转逻辑；验证失败时可重试、成功后仍跳转 `/resources`
- [x] 2.2 调整 `web/src/App.vue` 在登录页（`/login` 或未登录路由）隐藏顶部业务导航/简化头部展示；验证登录页不显示资源/工单/用户入口，登录后页面导航正常

## 3. 验证

- [x] 3.1 运行前端构建/检查（按项目现有命令，如 `make web` 或 `npm -C web run build`）并手工冒烟：登录成功/失败、回车提交、移动端宽度布局；确认无接口/鉴权逻辑变更

## Workflow follow-up

- 人工审核 proposal/design/tasks 后再执行 `/openspec-apply-change enrich-login-page`。
- 实现合并后归档本 change（本 change `skip_specs: true`，无主 spec delta 同步）。
