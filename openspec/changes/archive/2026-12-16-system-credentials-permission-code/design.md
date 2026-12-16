# Design

## Context

认证管理页面已归入系统管理（`/system/credentials`），但权限码仍为 `release.auth`，后端鉴权、前端菜单/路由、RBAC 种子与 spec 均硬编码该值。权限管理页与后端 `UpdatePermission` 也不支持编辑 `code`。

## Goals / Non-Goals

**Goals:**
- 将凭证权限码统一为 `system.credentials`，语义归属系统管理，后续 AI 助手可复用同一凭据权限。
- 兼容已有库：启动迁移时把旧 `release.auth` 迁移为 `system.credentials`，保留 permission id 与角色绑定。
- 权限管理支持编辑 code（B1：允许编辑，UI 提示风险），后端校验唯一/格式。

**Non-Goals:**
- 不拆分发布凭据与 AI 凭据为两套权限模型。
- 不改变凭证 API 路径与数据结构。
- 不引入新的权限类型体系。

## Decisions

- **迁移策略**：seed 中将 `release.auth` 定义改为 `system.credentials`（父级 `system`）；`EnsurePermissionSeed`/初始化时若存在旧 `release.auth` 且不存在 `system.credentials`，则更新 code/name/parent；若两者都存在则合并绑定后保留 `system.credentials`（按实际表结构选最小安全路径）。
- **鉴权**：所有 `release.auth` 字符串检查替换为 `system.credentials`（`internal/httpapi/release.go`、前端菜单/路由）。
- **可编辑 code**：`UpdatePermission` 增加 `code` 参数与唯一性校验（排除自身）；`PUT /api/permissions/{id}` 接收 code；前端权限表单编辑态允许修改 code，并对内置/已知敏感权限显示风险提示（不阻断）。
- **绑定安全**：`role_permission` 绑定 permission_id，改 code 不影响既有角色绑定。

## Risks / Trade-offs

- [内置 code 被改错导致鉴权失效] → UI 风险提示；实现时保留格式/唯一校验，文档/测试覆盖 `system.credentials`。
- [旧库迁移冲突] → 迁移按“旧存在/新不存在”优先改名，避免重复 code 冲突。
- [外部集成依赖旧 code] → 属破坏性语义变更，但仓库内无外部契约；发布说明需注明权限码变更。
