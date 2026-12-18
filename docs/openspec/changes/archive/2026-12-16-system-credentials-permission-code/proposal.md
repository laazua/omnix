# Proposal

## Why

认证管理已迁移到系统管理，但权限码仍为 `release.auth`，语义与未来复用（发布/AI 助手）不匹配；同时权限管理不支持编辑已有权限码，导致无法修正命名。

## What Changes

- 将内置权限码 `release.auth` 统一迁移为 `system.credentials`（系统管理分组），并同步更新后端鉴权、前端菜单/路由、RBAC 种子与初始化迁移（兼容已有库中的旧 code）。
- 权限管理支持编辑权限码（后端 `UpdatePermission`/API 接收 code，前端编辑表单允许修改），角色绑定按 permission_id 不受影响；UI 对内置/敏感权限码编辑给出风险提示（B1）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `rbac-access-control`: 权限码可编辑；`release.auth` 语义迁移为 `system.credentials`。
- `release-management`: 发布凭证相关鉴权码由 `release.auth` 调整为 `system.credentials`。
- `web-frontend`: 认证管理页面与权限管理编辑行为更新。

## Impact

- 后端：`internal/store/rbac.go`、`internal/store/rbac_crud.go`、`internal/httpapi/rbac_api.go`、`internal/httpapi/release.go`、相关测试。
- 前端：`web/src/views/Permissions.vue`、`web/src/App.vue`、`web/src/router/index.ts`。
- OpenSpec specs：`rbac-access-control`、`release-management`、`web-frontend`。
