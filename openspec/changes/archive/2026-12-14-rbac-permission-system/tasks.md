# Tasks

## 1. 数据模型与存储层

- [x] 1.1 在 `internal/domain` 增加 Role/Permission/RBAC 相关模型与校验（permission code 格式、type、必填项）；补充/更新 domain 单测并验证 `go test ./internal/domain/...` 通过。
- [x] 1.2 在 `internal/store` 新增 RBAC 表迁移与默认种子（角色 admin/ops/requester、权限码与绑定、旧 `user.role` -> `user_role` 回填，幂等）；编写迁移/回填回归测试并验证 `go test ./internal/store/...` 通过。
- [x] 1.3 在 `internal/store` 实现角色/权限/用户-角色/角色-权限 CRUD 与有效权限查询（并集去重）；编写 store 测试覆盖 CRUD、并集与防锁死数据校验所需查询，并验证 `go test ./internal/store/...` 通过。

## 2. 后端 API 与鉴权

- [x] 2.1 扩展 `/api/me` 返回 roles+permissions，并新增权限鉴权辅助（如 `apiRequirePermission`）；更新/新增 httpapi 测试验证有权限/无权限/未登录响应，并验证 `go test ./internal/httpapi/...` 通过。
- [x] 2.2 实现角色管理 API（`/api/roles` CRUD + 绑定权限）与权限管理 API（`/api/permissions` CRUD，code 创建后不可改）；编写 httpapi 测试覆盖关键场景并验证 `go test ./internal/httpapi/...` 通过。
- [x] 2.3 扩展用户管理 API 支持多角色分配、编辑与删除（含最后管理能力保护/自删保护）；编写 httpapi 测试覆盖分配、编辑、删除与防锁死，并验证 `go test ./internal/httpapi/...` 通过。
- [x] 2.4 将现有业务 API 的硬编码角色校验替换/补充为权限码校验（资源/工单/云账号/同步/用户角色权限接口映射按 design）；更新受影响 httpapi 测试并验证 `go test ./internal/httpapi/...` 通过。

## 3. 前端权限接入

- [x] 3.1 更新 `web/src/api/client.ts` 与 `web/src/store/auth.ts` 类型/状态以支持 roles+permissions；验证 `npm -C web run build` 通过。
- [x] 3.2 更新 `web/src/router/index.ts` 与 `web/src/App.vue`：为路由/菜单声明权限码、按权限过滤父子菜单、无权限路由跳转兜底；验证 `npm -C web run build` 通过且登录页不受影响。

## 4. 管理页面

- [x] 4.1 实现 `web/src/views/Roles.vue`（角色 CRUD + 权限勾选绑定）并接入路由；验证 `npm -C web run build` 通过。
- [x] 4.2 实现 `web/src/views/Permissions.vue`（权限 CRUD，code 创建后不可改）并接入路由；验证 `npm -C web run build` 通过。
- [x] 4.3 改造 `web/src/views/Users.vue` 支持角色多选、编辑与删除；验证 `npm -C web run build` 通过。

## 5. 集成验证

- [x] 5.1 运行 `make fmt vet test web`（或等价命令）验证全仓通过；手工冒烟登录/菜单隐藏/直访拦截/角色权限配置生效，确认无回归。

## Workflow follow-up

- 人工审核 proposal/design/specs/tasks 后再执行 `/openspec-apply-change rbac-permission-system`。
- 实现完成后按需补充 race/fuzz（校验与迁移逻辑）并再验证。
- 审核通过后归档 change 并同步 delta specs 到主 specs。
