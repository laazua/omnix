# Design

## Context

见 proposal.md - Why。四个页面均为“顶部表单 + 下方列表”结构，逻辑已独立。

## Goals / Non-Goals

**Goals:**
- 右侧抽屉承载新增/编辑；复用现有 save/reset/startEdit 逻辑。

**Non-Goals:**
- 不改后端/API/字段/校验规则。

## Decisions

- **选择**：新增轻量 `Drawer.vue`（Teleport + 遮罩 + 右侧面板）供四页复用。
- **理由**：一致、最小改动、不引入依赖。

## Risks / Trade-offs

- [窄屏布局] → 抽屉宽度响应式（max calc(100vw-24px)），表单在抽屉内单列展示。
