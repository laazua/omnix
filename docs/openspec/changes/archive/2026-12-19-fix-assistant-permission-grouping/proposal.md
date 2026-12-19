# Proposal

## Why

角色管理中 AI 助手相关权限（诊断连接、模型配置、AI诊断）未挂到“AI助手”父级，导致编辑角色时它们不折叠在 AI 助手分组下，权限结构与导航分组不一致。

## What Changes

- 修正默认 RBAC 权限种子：`assistant` 作为分组，`assistant.connection/model/run` 设为其子权限。
- 依赖现有 seed/migration 的 parent_id 同步逻辑，使已有数据库启动后自动修正父子关系。
- 补充回归测试覆盖该分组关系。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

<!-- None (seed consistency fix; no spec-level behavior change). -->

## Impact

- 后端：`internal/store/rbac.go`（默认权限种子），必要时补充 store 测试。
- 无 API/前端/数据契约变更。
