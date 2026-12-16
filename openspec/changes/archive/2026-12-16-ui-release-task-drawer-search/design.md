# Design

## Context

见 proposal.md - Why。任务表单复杂但逻辑已在单组件内；主机选择/Playbook 编辑弹层已为 fixed overlay。

## Goals / Non-Goals

**Goals:**
- 表单改为右侧抽屉；任务列表本地搜索。

**Non-Goals:**
- 不改后端/API/任务字段。

## Decisions

- **选择**：复用 `Drawer.vue`；搜索为前端本地过滤。
- **理由**：最小改动，复用现有模式。

## Risks / Trade-offs

- [弹层层级] → 主机/Playbook 弹层保持 fixed 独立渲染，覆盖在抽屉之上。
