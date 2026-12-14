# Design

## Context

前端为 Vue3 + Vite 单页应用，主要样式集中在 `web/src/style.css`，应用壳在 `web/src/App.vue`。现有页面已复用 `.card/.btn/.filters/table/badge/flash` 等基础类。

## Goals / Non-Goals

**Goals:**

- 提升整体美观、层次与一致性。
- 仅做视觉/布局优化，不改变业务逻辑与接口。
- 以全局样式为主，页面改动最小。

**Non-Goals:**

- 不引入 UI 组件库或重写页面逻辑。
- 不调整路由、权限、字段、API 行为。

## Decisions

- **设计令牌**：扩展 CSS 变量（主色、背景、边框、阴影、圆角、文本层级），统一按钮/输入/表格/卡片状态。
- **应用壳**：优化 `App.vue` 侧栏与顶栏样式（高亮态、间距、分组层次、内容背景）。
- **页面策略**：优先全局类覆盖；仅在必要页面补少量 class/容器，不改数据与事件。
- **回归保障**：保持现有 class/DOM 语义关键点（如全屏按钮文本、表格结构）不变，跑 web build + e2e。

## Risks / Trade-offs

- [样式覆盖影响局部页面] → 以现有 class 为基准渐进调整，避免改 JS 逻辑。
- [视觉改动导致 e2e 选择器脆弱] → 不改关键文本/角色；必要时仅补 class。
