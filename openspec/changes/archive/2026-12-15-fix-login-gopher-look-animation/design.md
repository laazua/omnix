# Design

## Context

见 `proposal.md`（Why）。登录页模板与 `lookAtForm` 逻辑仍在（`web/src/views/Login.vue`），但 `web/src/style.css` 中 Gopher 的 idle/looking 动画规则在前端样式重构（c925076）后丢失，仅剩基础定位与 transition。

## Goals / Non-Goals

**Goals:**
- 恢复聚焦/悬停登录表单时 Gopher 注视动画（伸脖子/看向表单）。
- 恢复同一块被移除的 Gopher idle 动画，保持原有动效一致。

**Non-Goals:**
- 不改登录逻辑、接口、路由或权限。
- 不重做 Gopher 视觉设计。

## Decisions

### 1) 恢复原有 CSS 动画块
- **选择**：从 c925076 前的 `web/src/style.css` 恢复 Gopher 动画规则（idle + `.looking` 覆盖 + keyframes）。
- **原因**：与现有 DOM/class 名完全匹配，风险最小，行为与原实现一致。
- **备选**：重写一套新动画——不必要，且可能与“恢复原效果”不一致。

## Risks / Trade-offs

- [选择器与当前 DOM 不匹配] → 恢复的是同一套 class 选择器（`.gopher-wrap.looking ...`），与当前 `Login.vue` 一致；通过手动验证确认。

## Migration Plan

- 仅前端 CSS 变更，随前端构建发布；回滚可还原该 CSS 块。
