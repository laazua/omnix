# Design

## Context

见 `proposal.md` / `specs/web-frontend/spec.md`。当前前端为 Vue3+TS SPA，样式集中在 `web/src/style.css`，页面直接复用 `.card/.filters/.btn/.flash` 等全局 class；`App.vue` 承载壳层，视图各自实现页头/反馈。现有路由、RBAC、API 契约不变。

## Goals / Non-Goals

**Goals:**
- 建立可复用的 UI 基础（token、基础组件样式、页面状态模式），降低后续页面迁移成本。
- 统一壳层与通用交互反馈（页头、加载/空/错误/成功、危险操作确认、焦点可见）。
- 保持业务逻辑与 API 不变，渐进迁移。

**Non-Goals:**
- 不引入新 UI 框架/组件库（本 slice）。
- 不重写所有业务页面视觉（仅壳层 + 公共模式 + 少量示范页迁移）。
- 不改后端、权限、接口。

## Decisions

### 1) 样式分层，保留 class 兼容
- **选择**：将 `style.css` 拆为 `styles/tokens.css`、`styles/base.css`、`styles/components.css`、`styles/layout.css`（按需），由 `style.css` 或 `main.ts` 统一引入；保留现有 class 名（`.btn/.card/.flash/.filters` 等）作为兼容层。
- **原因**：降低回归风险，页面可渐进迁移。
- **备选**：一次性重命名所有 class / 引入 Tailwind——改动面过大，不选。

### 2) 通用交互用轻量 Vue 组件
- **选择**：新增小组件（如 `PageHeader.vue`、`ToastHost.vue`、`ConfirmDialog.vue`）+ 组合式 `useToast/useConfirm`（或简单 store）提供统一反馈；危险操作替换 `confirm()`。
- **原因**：行为一致、可测试、无需新依赖。
- **备选**：继续用原生 `alert/confirm`——样式与可达性不可控。

### 3) 壳层小步增强
- **选择**：`App.vue` 增加页面上下文区（面包屑/标题描述位）与统一内容边距；侧栏/顶栏仅做一致性与 focus-visible/响应式修正，不改权限与路由语义。
- **原因**：满足 spec 的页面头/状态一致性，风险可控。

### 4) 状态模式统一
- **选择**：定义并复用 loading（skeleton/spinner）、empty（说明+可选动作）、error（可重试）、success toast 规则；首批应用到壳层和示范页面（如资源列表/AI 诊断页）。
- **原因**：先立模式再铺开。

## Risks / Trade-offs

- [样式回归/覆盖冲突] → 保留旧 class 兼容；按模块拆分；`make web` + 关键页面手动冒烟。
- [迁移范围膨胀] → 本 slice 只做基础层与壳层/示范页；其余页面留 Slice 2。
- [Dialog/Toast 可达性遗漏] → 实现基础焦点管理（打开聚焦、Esc 关闭、focus-visible）；后续增强。

## Migration Plan

- 新增样式分层与组件，不改路由/API。
- 页面按“壳层 -> 公共组件 -> 示例页”迁移；旧 class 保留一版兼容期。
- 回滚：回退前端提交即可，无数据迁移。

## Open Questions

- 无（后续页面迁移顺序在 Slice 2 规划中确定）。
