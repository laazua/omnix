# Proposal

## Why

系统管理各子页面（用户/角色/权限/认证管理）的新建与编辑表单常驻页面顶部，占用空间且与列表割裂。

## What Changes

- 新增/编辑表单改为右侧抽屉（Drawer）承载；列表页顶部仅保留标题与“新增”按钮。
- 行为不变：保存/取消/删除/校验/错误提示逻辑保持原样。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-frontend`: 系统管理子页面创建/编辑交互改为右侧抽屉。

## Impact

- 前端：`web/src/components/Drawer.vue`（新增）、`web/src/views/Users.vue`、`web/src/views/Roles.vue`、`web/src/views/Permissions.vue`、`web/src/views/ReleaseAuth.vue`。
- 无后端/API 变更。
