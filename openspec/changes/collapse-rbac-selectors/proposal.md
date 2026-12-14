# Proposal

## Why

角色管理页权限列表和用户管理页角色列表默认全部展开，在权限/角色数量增多后占据大量表单空间，影响新建与编辑时的可读性。将两处选择器改为折叠方式，默认收起，仅在需要时展开。

## What Changes

- 角色管理页“权限”选择：按父权限组折叠。每个组可展开/收起，默认收起；组标题显示已选数量/总数；勾选逻辑与保存行为不变。
- 用户管理页“角色”选择：改为折叠面板。默认收起显示已选角色摘要，展开后按原有 checkbox 勾选；勾选逻辑与保存行为不变。
- 不新增后端接口，不改变权限/角色数据结构与保存语义。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `web-frontend`：补充 RBAC 管理页选择器的折叠交互要求（角色页权限分组折叠、用户页角色面板折叠）。

## Impact

- 前端：`web/src/views/Roles.vue`、`web/src/views/Users.vue`、必要时 `web/src/style.css`。
- 测试：如有覆盖这两页的 e2e，用例需适配展开后再勾选。
- API/数据库/权限模型：无变更。
