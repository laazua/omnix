# Design

## Context

见 proposal.md - Why。当前认证管理路由为 `/pipeline-auth`，菜单在发版管理下。

## Goals / Non-Goals

**Goals:**
- 菜单与路由归属系统管理；旧路径兼容跳转。

**Non-Goals:**
- 不改 `release.auth` 权限键、不改 `/api/release/credentials`、不改凭据模型。

## Decisions

- **选择**：新增 `/system/credentials`，`/pipeline-auth` redirect；侧边栏移动菜单项。
- **理由**：最小改动，无权限/数据迁移风险。

## Risks / Trade-offs

- [权限名仍为 release.auth] → 语义略偏发版，但兼容现有角色；后续统一凭据中心再迁移。
