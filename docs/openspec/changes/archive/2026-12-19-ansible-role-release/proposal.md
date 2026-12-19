# Proposal

## Why

当前 Ansible 发布仅支持选择受限目录中的 playbook，无法直接复用保存在 Git 仓库中的 Ansible Role。需要支持按仓库中的 role 发起发布，并补齐可复用的三方接口凭证类型以安全拉取私有仓库。

## What Changes

- 新增发布凭证类型 `external`（三方接口凭证），支持 `token` / `basic` / `ssh_key` 三种认证形态，用于代码仓库及其他三方接口认证凭证的存储与引用（敏感信息加密存储、脱敏展示）。
- 新增发布任务类型 `ansible_role`：可选择目标主机、主机 SSH 凭证、可选仓库凭证，配置 `repo_url`/`ref`/`role_name`/`extra_vars` 等参数执行发布。
- 执行 `ansible_role` 时，系统使用仓库凭证（如配置）克隆指定 ref 的仓库到临时目录，生成仅调用所选 role 的临时 playbook，复用现有 inventory/SSH 认证执行 ansible-playbook；不回显凭证，不在日志中泄露密钥/token。
- 前端发布凭证与发布任务表单支持新类型的创建、编辑与执行配置（role 名称 v1 手动填写）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: 新增 external 三方接口凭证类型与 `ansible_role` 发布任务（含仓库凭证引用、role/参数配置、执行与校验要求）。

## Impact

- 后端：`internal/domain/release.go`、`internal/store/release.go`（凭证/任务校验与存储）、`internal/httpapi/release.go`、`internal/releaseexec/exec.go`（git clone + role playbook 执行）、相关测试。
- 前端：`web/src/views/ReleaseAuth.vue`、`web/src/views/ReleaseTasks.vue`、`web/src/api/client.ts`（如需）。
- 规范：`docs/openspec/specs/release-management/spec.md`（delta）。
