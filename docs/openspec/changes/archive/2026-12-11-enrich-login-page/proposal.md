# Proposal

## Why

当前登录页（`web/src/views/Login.vue`）仅有标题与用户名/密码表单，缺少产品说明与视觉层次，首次使用者难以快速理解系统用途，也与资源台账产品的定位不匹配。

## What Changes

- 重构登录页布局为左右分栏：左侧产品介绍区，右侧登录卡片。
- 左侧展示产品名（Omnix 资源台账）、定位说明与核心能力要点（资源台账/云同步/到期提醒/工单流转）。
- 右侧保留现有用户名+密码登录表单与错误提示，使用卡片样式承载。
- 登录页未登录态隐藏顶部业务导航，保持页面简洁；已登录访问 `/login` 的跳转行为不变。
- 登录提交时增加按钮禁用/loading 反馈，避免重复提交。
- 不改登录 API、鉴权/CSRF 逻辑、路由守卫规则；不引入新前端依赖。

## Capabilities

### New Capabilities

<!-- none -->

### Modified Capabilities

<!-- none: no spec-level behavior change (UI layout/content only) -->

## Impact

- 前端：`web/src/views/Login.vue`（主要）、`web/src/App.vue`（登录页隐藏导航的条件渲染）、`web/src/style.css`（登录页布局样式）
- 后端/API：无
- 依赖：无新增
- 测试：补充/更新前端相关验证（按现有前端测试方式）；现有登录 E2E/接口行为不变
