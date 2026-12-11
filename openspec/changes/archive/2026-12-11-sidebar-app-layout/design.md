# Design

## Context

见 `proposal.md`。当前 `web/src/App.vue` 为顶部导航 + `main` 单列内容；登录页已通过路由条件渲染独立布局。现有业务页面与路由（资源/工单/用户/云账号）保持不变。

## Goals / Non-Goals

**Goals:**
- 登录后采用侧边栏 + Header + Main 布局。
- 侧边栏可折叠，按分组展示菜单；已有页面可达，未实现功能使用占位页。
- 不影响登录页与现有业务逻辑。

**Non-Goals:**
- 不实现角色/权限/流水线/AI助手后端能力。
- 不引入 UI/图标库，不改 API/鉴权规则。
- 不做多级复杂权限体系（仅复用现有 `role` 显示控制）。

## Decisions

### 1) 布局结构
- `App.vue`：`/login` 继续渲染现有登录布局；其他路由渲染 `app-shell`（`aside.sidebar` + `div.app-body` > `header.app-header` + `main.app-main`）。
- 备选：单独 Layout 组件。未选：当前结构简单，`App.vue` 内条件渲染改动最小。

### 2) 菜单与路由
- 菜单配置放在 `App.vue` 本地常量（小而稳定），按角色过滤。
- 分组/项：
  - 系统管理：`/users`（已有，admin）、`/roles`（占位，admin）、`/permissions`（占位，admin）
  - 资源管理：`/resources`（已有）、`/cloud-accounts`（已有，admin）
  - 流水线管理：`/pipelines`（占位）
  - AI助手：`/assistant`（占位）
- 占位页统一复用一个简单 `Placeholder.vue`（显示标题+说明），避免重复。
- 备选：每个占位页单独文件。未选：冗余。

### 3) 折叠
- 侧边栏折叠状态用本地 `ref`；可选持久化到 `localStorage`（键固定）。折叠时仅显示短标签/首字（无图标库）。
- 备选：不持久化。可接受，但持久化成本很低。

### 4) Header
- 左侧显示当前路由标题（由路由 meta/title 或菜单映射得到）；右侧显示用户与退出。
- 保持现有退出逻辑不变。

## Risks / Trade-offs

- [占位菜单引起预期误解] → 占位页明确标注“即将上线/未实现”。
- [布局改动影响现有页面样式] → 仅调整 shell/main 容器样式，页面内部样式尽量不动；手工冒烟主要页面。
- [移动端体验一般] → 小屏下侧边栏折叠/堆叠为顶部可滚动区域，保证可用。

## Migration Plan

- 纯前端变更，无数据迁移；回滚即回退提交。

## Open Questions

- 无（范围已确认为方案 A）。
