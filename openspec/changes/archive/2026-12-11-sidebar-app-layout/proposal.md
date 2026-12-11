# Proposal

## Why

当前登录后页面使用顶部导航 + 单列内容布局，功能入口已逐步增多（资源、工单、用户、云账号及后续模块），顶部横向导航扩展性不足。需要切换为更适合后台管理的侧边栏 + 顶栏 + 主内容布局。

## What Changes

- 登录后页面改为 `侧边栏 + Header + Main` 布局；登录页保持现有独立布局不变。
- 侧边栏可折叠，包含分组菜单：
  - 系统管理：用户管理（已有）、角色管理（占位）、权限管理（占位）
  - 资源管理：资源列表（已有）、云账号（已有）
  - 流水线管理：发布任务（占位）
  - AI助手（占位）
- Header 展示品牌/当前区域、当前用户信息与退出操作。
- 已有页面（资源/工单/用户/云账号等）接入新布局，不改业务逻辑与 API。
- 新增占位路由/页面仅用于菜单落位，不实现对应后端功能。
- 不引入新的 UI 组件库/图标库；不改鉴权、权限与 API。

## Capabilities

### New Capabilities

<!-- none -->

### Modified Capabilities

<!-- none: layout/navigation structure change only, no spec-level behavior/API change -->

## Impact

- 前端：`web/src/App.vue`（主布局）、`web/src/router/index.ts`（占位路由）、`web/src/style.css`（布局样式）、新增少量占位视图组件
- 后端/API：无
- 依赖：无新增
- 测试：前端构建与手工冒烟（路由跳转、折叠、角色可见性、登录页不受影响）
