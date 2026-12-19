# Tasks

## 1. 凭证类型扩展（external）

- [x] 1.1 在 `internal/domain/release.go`/`internal/store/release.go` 增加 `external` 凭证类型与 `token/basic/ssh_key` 校验（含必填字段/脱敏），补充 store 测试。
- [x] 1.2 在 `internal/httpapi/release.go` 与 `web/src/views/ReleaseAuth.vue` 支持 external 凭证创建/编辑/展示，补充 API 测试。

## 2. ansible_role 任务模型与校验

- [x] 2.1 在 domain/store 增加 `ansible_role` 任务类型与配置校验（repo_url/ref/role_name/repo_credential_id/extra_vars/资源与凭证约束），补充测试。
- [x] 2.2 在 `internal/httpapi/release.go` 支持创建/更新/详情返回 ansible_role 配置，校验 repo_credential 为 external、主机凭证为 ssh，补充 API 测试。

## 3. 执行器（git clone + role playbook）

- [x] 3.1 在 `internal/releaseexec/exec.go` 实现 ansible_role 执行：按 auth_type 选择 git 认证策略（Strategy map）准备临时凭证/env，clone 指定 ref，生成 role playbook，复用现有 ansible 执行；补充执行器测试（参数校验/命令构造/失败路径）。

## 4. 前端与验证

- [x] 4.1 在 `web/src/views/ReleaseTasks.vue`（及 client 如需）增加 ansible_role 类型表单（repo_url/ref/role_name/repo_credential/extra_vars）与回显。
- [x] 4.2 运行 `make fmt vet test`、`cd web && npm run -s build`、`make e2e`；`openspec validate ansible-role-release --strict` 通过。
