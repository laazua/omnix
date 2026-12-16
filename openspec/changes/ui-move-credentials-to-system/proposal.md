# Proposal

## Why

认证管理当前挂在发版管理下，但后续发布与 AI 助手都需要复用认证信息，入口应归属系统管理。

## What Changes

- 将“认证管理”从发版管理菜单移动到系统管理菜单。
- 新增系统路径 `/system/credentials`，保留 `/pipeline-auth` 重定向兼容。
- 不改变权限键（仍 `release.auth`）、不改变后端 API 与数据结构。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-frontend`: 认证管理入口与路由归属调整到系统管理（权限/API 语义不变）。

## Impact

- 前端：`web/src/App.vue`、`web/src/router/index.ts`。
- 无后端变更。
