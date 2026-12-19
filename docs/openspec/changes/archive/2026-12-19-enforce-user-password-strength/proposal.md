# Proposal

## Why

当前新增用户、管理员重置密码与 `init-admin` 仅校验“非空”和最大长度（256 字节），未校验弱口令，存在可被设置弱密码的安全缺口。需要统一后端强制的密码强度规则，降低账号被猜测/撞库的风险。

## What Changes

- 为用户密码设置统一强度校验（规则 A）：长度 >= 8；至少包含大写/小写/数字/符号中的 3 类；不得与用户名相同或包含用户名（忽略大小写）。
- 校验在后端强制生效，覆盖三处密码写入点：新增用户、编辑用户重置密码、`init-admin` CLI；弱密码被拒绝并返回明确错误。
- 前端用户管理新增/编辑表单同步同一规则提示与提交前校验（后端仍为最终边界）。
- 不改变 API 路径/请求形状，不引入弱口令字典或密码策略配置项。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `rbac-access-control`: “用户账号管理”要求拒绝弱密码，并覆盖新增、编辑重置密码与 `init-admin` 的密码设置场景。
- `web-frontend`: 用户管理新增/编辑表单展示密码规则并阻止弱密码提交（与后端规则一致）。

## Impact

- 后端：`internal/store`（密码校验函数；`CreateUserWithRoles` / `UpdateUser` / `InitAdmin` / `HashPassword` 调用链）、`internal/httpapi` 用户创建/更新接口错误返回（复用既有 400 错误路径）。
- 前端：`web/src/views/Users.vue`（表单规则/提示/提交校验）。
- 测试：store 与 httpapi 单测补充弱密码拒绝/合法密码通过；前端按需补充表单校验测试；回归既有用户管理用例。
- 规范/安全：不涉及会话、CSRF、权限模型或密钥处理变更；密码仍按现有哈希方式存储，不记录明文。
