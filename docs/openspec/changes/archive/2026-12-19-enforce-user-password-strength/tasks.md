# Tasks

## 1. 后端密码强度校验

- [x] 1.1 在 `internal/store` 增加统一密码强度校验（规则 A：长度>=8、>=3 类、不得与用户名相同/包含用户名忽略大小写），并在 `CreateUserWithRoles`、`UpdateUser`（传入新密码时）、`InitAdmin` 调用；补充 store 单测覆盖通过/拒绝边界（长度 7/8、2/3 类、用户名同名/包含大小写变体、init-admin 弱密码），`go test ./internal/store -run Password -count=1` 通过。
- [x] 1.2 补充/调整 `internal/httpapi` 用户创建与编辑密码相关测试，验证弱密码返回明确 400 错误且不创建/不改密（会话版本不变）；`go test ./internal/httpapi -run User -count=1` 通过。

## 2. 前端用户表单

- [x] 2.1 在 `web/src/views/Users.vue` 新增密码强度规则提示与提交前校验（与后端规则一致）；新增弱密码阻止提交，编辑留空密码不触发强度校验；`cd web && npm run -s build` 通过。

## 3. 集成验证

- [x] 3.1 运行 `make fmt vet test` 并确认通过；涉及本次改动范围再运行 `make e2e`（提交前门禁）并记录结果。
- [x] 3.2 运行 `cd docs/openspec && openspec validate --all --strict` 通过，确认 change/spec delta 格式正确。
