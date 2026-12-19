# Design

## Context

见 `proposal.md`。`Roles.vue` 按 `parent_id` 折叠权限；`defaultPermissions()` 中 `assistant.connection/model/run` 缺少 `Parent`，且 `assistant` 类型为 `page`（其他分组为 `group`）。

## Goals / Non-Goals

**Goals:**
- 三个 AI 助手子权限折叠在 `AI助手` 下。
- 已有数据库通过 seed 同步自动修正。

**Non-Goals:**
- 不改权限 code/名称/权限语义。

## Decisions

- 将 `assistant` 设为 `Type:"group"`，三个子项设 `Parent:"assistant"`。
- 复用现有 `seedRBAC` parent_id 更新逻辑，无新迁移表。

## Risks / Trade-offs

- [类型从 page 变为 group] → 与现有分组一致；不改变 code 与鉴权。
