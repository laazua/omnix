# Proposal

## Why

当前系统只有固定的 `admin/ops/requester` 三种角色，鉴权在后端硬编码（`apiRequireAdmin/apiRequireStaff`），前端菜单仅按 `role==='admin'` 隐藏，路由没有权限守卫。随着系统管理/发版管理/AI助手等模块增加，需要可配置的 RBAC（用户-角色-权限）来按父/子路由控制可见性与访问，并支持后台管理用户、角色、权限。

## What Changes

- 新增 RBAC 数据模型：`role`、`permission`、`user_role`（多对多）、`role_permission`（多对多）；从现有 `user.role` 字段迁移到角色绑定并保留兼容。
- 新增权限点模型：权限以稳定 `code` 标识（父路由/子路由均可单独控制），支持权限/角色/用户的增删改查。
- 新增/调整后端 API：
  - `GET /api/me` 返回用户角色与权限集合（权限并集）。
  - 新增角色管理 API（CRUD）与权限管理 API（CRUD）及角色-权限绑定。
  - 扩展用户管理 API：支持分配多个角色、编辑、删除（含防锁死校验）。
  - 业务 API 从硬编码角色判断改为按权限码鉴权（后端强制拦截）。
- 前端接入权限：登录后按权限过滤侧边栏（父/子路由）；路由 `meta.permission` + `beforeEach` 守卫阻止无权限直访；“角色管理/权限管理”从占位页改为真实管理页；用户管理页支持角色分配。
- 预置默认角色与权限并迁移现有用户：`admin/ops/requester` 行为保持兼容。

## Capabilities

### New Capabilities

- `rbac-access-control`: 基于角色与权限码的访问控制能力，覆盖用户-角色-权限模型、权限点定义、鉴权判定、管理接口与默认迁移规则。

### Modified Capabilities

- `web-frontend`: 前端路由与菜单从“登录态/硬编码 admin”升级为按权限码控制可见与可访问（含父/子路由）。

## Impact

- 后端：`internal/domain`（模型/校验）、`internal/store`（表结构迁移、RBAC CRUD、用户-角色查询）、`internal/httpapi`（me/用户/角色/权限 API、权限中间件/检查、现有接口鉴权替换）。
- 前端：`web/src/api/client.ts`、`web/src/store/auth.ts`、`web/src/router/index.ts`、`web/src/App.vue`、`web/src/views/Users.vue`、新增/改造角色与权限管理视图、样式。
- 数据：SQLite 新表与数据迁移（旧 `user.role` -> 角色绑定）；需要兼容已有库。
- 测试：store/httpapi 单测与回归（含鉴权矩阵）、前端构建；按需补 race/fuzz（解析/校验逻辑）。
