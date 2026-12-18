# Proposal

## Why

系统管理各子页面列表缺少搜索，条目增多后定位慢。

## What Changes

- 用户/角色/权限/认证管理列表增加本地搜索框（按名称/编码/角色/类型等关键字段过滤）。
- 搜索变化时分页回到第 1 页。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-frontend`: 系统管理列表支持搜索过滤。

## Impact

- 前端：`web/src/views/Users.vue`、`web/src/views/Roles.vue`、`web/src/views/Permissions.vue`、`web/src/views/ReleaseAuth.vue`。
- 无后端/API 变更。
