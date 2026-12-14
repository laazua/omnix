# Design

## Context

见 `proposal.md` / `specs/rbac-access-control/spec.md` / `specs/web-frontend/spec.md`。

现状：`user.role` 为固定枚举（admin/ops/requester），后端以 `apiRequireAdmin/apiRequireStaff` 硬编码鉴权；前端 `App.vue` 按角色隐藏菜单，`router.beforeEach` 仅校验登录。用户/角色/权限管理页中后两者为占位页，用户管理仅支持创建与列表。

约束：Go1.24+ / Vue3+TS / SQLite；不引入新依赖；保持现有会话/CSRF 机制；遵守 AGENTS 代码/测试约束。

## Goals / Non-Goals

**Goals:**
- 落地 RBAC：用户-角色多对多、角色-权限多对多、权限并集鉴权。
- 父/子路由权限码单独控制；前端菜单隐藏 + 路由守卫 + 后端接口拦截一致。
- 用户/角色/权限提供可用的增删改查管理界面与 API。
- 平滑迁移旧 `user.role` 数据，默认行为兼容。

**Non-Goals:**
- 不引入 OAuth/外部 IdP/按钮级细粒度权限体系。
- 不引入新的 UI 组件库。
- 不做复杂审计报表（沿用现有日志能力，不新增审计模块）。

## Decisions

### 1) 数据模型与迁移
- 新表：
  - `role(id,name,code UNIQUE,description,created_at,updated_at)`
  - `permission(id,code UNIQUE,name,type,parent_id,sort,created_at,updated_at)`，`type in ('group','page')`，`parent_id` 可空。
  - `user_role(user_id,role_id,PRIMARY KEY(user_id,role_id))`
  - `role_permission(role_id,permission_id,PRIMARY KEY(role_id,permission_id))`
- `user` 表保留原字段用于迁移兼容；新增迁移逻辑：创建表、种子默认角色/权限/绑定、按旧 `user.role` 回填 `user_role`。迁移幂等。
- 备选：废弃 `user.role` 并重建 user 表。未选：SQLite 重建表风险/改动更大。

### 2) 权限码与路由映射
- `code` 创建后不可改（API 拒绝修改 code）；name/type/parent/sort 可改；可删除非受保护项（删除时清理绑定）。
- 预置权限码（与当前菜单对应）：
  - `home`(page)
  - `system`(group) -> `system.users` `system.roles` `system.permissions`
  - `resource`(group) -> `resource.list` `resource.tickets` `resource.cloud_accounts`
  - `release`(group) -> `release.tasks` `release.logs` `release.auth`
  - `assistant`(group/page)
- 前端菜单项/路由声明 `permission` 元信息；父分组显示规则：拥有父组权限或拥有任一子权限。子项按自身权限显示。路由守卫按目标路由所需权限校验（详情/编辑继承对应列表权限，如 `/resources/:id` 归 `resource.list`）。
- 备选：每个 API/按钮单独权限码。未选：超出本次范围。

### 3) 鉴权实现
- 后端：
  - `GetUser`/会话用户加载时附带有效权限（按角色并集查询，SQL 去重）。
  - 新增 `apiRequirePermission(w,r,codes...)`（任一满足或全满足按场景选用；本次按“具备该路由权限即可”用单码）。
  - 接口映射（示例）：用户/角色/权限管理 -> `system.users`/`system.roles`/`system.permissions`；资源读取/导入导出/同步/动作 -> `resource.list`（写操作仍要求权限且保留必要业务校验）；工单 -> `resource.tickets`；云账号 -> `resource.cloud_accounts`；发版占位页后续按对应 code。
  - `/api/me` 返回 `{user:{username,roles,permissions}, csrf}`。
- 前端：
  - `auth` 存 `permissions`；`App.vue` 菜单定义带 `perm`，过滤后渲染；组无可见子项则隐藏。
  - `router.beforeEach`：未登录跳登录；已登录但缺 `meta.permission` 对应权限则跳转首个有权限路由（兜底 `/home` 或提示页）。
- 备选：仅前端隐藏。未选：不安全。

### 4) 管理接口与页面
- 角色 API：`GET/POST /api/roles`、`GET/PUT/DELETE /api/roles/{id}`，PUT 支持绑定权限 ID 集合。
- 权限 API：`GET/POST /api/permissions`、`GET/PUT/DELETE /api/permissions/{id}`。
- 用户 API：扩展 `GET /api/users` 返回角色；`POST /api/users` 支持 role_ids；新增 `PUT/DELETE /api/users/{id}`（或 `PUT` 改角色/密码重置按最小实现）。
- 页面：`Roles.vue`（列表+新增/编辑+权限勾选）、`Permissions.vue`（列表+新增/编辑/删除）；`Users.vue` 增加角色多选与编辑/删除。
- 备选：一步做树形拖拽权限编辑。未选：超出最小需求。

### 5) 防锁死与校验
- 删除/改绑前校验：系统中至少保留一个拥有 `system.permissions`（或 `system.users`+`system.permissions`）管理能力的用户；禁止删除当前登录用户自身（可选但推荐）。
- 角色/权限删除为受限删除：有引用时返回冲突或先清理绑定（按实现选一种，保持明确）。
- 输入校验：code 非空/格式受限（字母数字`.` `_` `-`），名称非空。

## Risks / Trade-offs

- [权限码与路由映射漂移] → 权限码集中定义为常量/种子，前后端各自用同名 code；补测试覆盖关键矩阵。
- [迁移破坏既有登录] → 迁移幂等、保留旧 role 字段读取兜底、为迁移写回归测试。
- [管理员误操作锁死] → 后端强制防锁死校验。
- [多角色并集放大权限] → UI 明确展示用户角色与生效权限；按最小权限分配。

## Migration Plan

1. 启动时执行 RBAC 表迁移与默认种子（幂等）。
2. 回填旧用户角色绑定；未匹配角色按最小权限或拒绝登录前修复（默认仅 admin/ops/requester）。
3. 部署前后端一体版本（`/api/me` 契约变更与前端同步发布）。
4. 回滚：回滚到旧版本代码；新表保留不影响旧版（旧版仍读 `user.role`）。若已使用新 RBAC 管理，回滚后以旧 role 字段为准。

## Open Questions

- 无（关键决策已确认：子路由单控、用户-角色多对多、全 CRUD、code 创建后不可改）。
