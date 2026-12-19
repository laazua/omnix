# Design

## Context

见 `proposal.md`。当前凭证类型为 `ssh/kubernetes`（`internal/domain/release.go`），任务类型为 `ansible_host/kubernetes/helm`，Ansible 执行复用 inventory/SSH 认证并从受限 playbook 目录选文件（`internal/releaseexec/exec.go`、`internal/store/release.go`）。无仓库拉取能力。

## Goals / Non-Goals

**Goals:**
- 新增 `external` 凭证类型（`token/basic/ssh_key`）用于仓库等三方认证，复用现有加密/脱敏存储。
- 新增 `ansible_role` 任务类型：从 Git 仓库指定 ref 拉取 role，生成临时 playbook 执行。
- 凭证不入日志/响应；URL/ref/role_name 严格校验；复用现有超时/日志截断。

**Non-Goals:**
- 不做仓库 role 自动发现/浏览（v1 手填 `role_name`）。
- 不做仓库缓存/镜像、不做 webhook 自动选 role、不支持非 Git 源。
- 不改变现有 `ansible_host`/`kubernetes`/`helm` 行为。

## Decisions

- **凭证模型**：`ReleaseCredentialTypes` 增加 `external`；`auth_type` 支持 `token|basic|ssh_key`。字段复用现有 `username/secret/meta_json`，`port` 对 external 无意义（固定 0）。校验按 auth_type 要求 secret/username。
  - 备选：单独建 `external_credential` 表。放弃：现有表与加密/脱敏/API 已具备，新增类型更小。

- **任务模型**：新增 `ansible_role`（不是 `ansible_host` 子模式），保持 type->executor 分发一致。配置：`repo_url`(必填)、`ref`(必填)、`role_name`(必填)、`repo_credential_id`(可选)、`extra_vars`(可选 JSON)、`ansible_bin`/`pythonpath`(可选)。主机与 SSH 凭证复用现有 `resource_ids + credential_id`。
  - 备选：扩展 `ansible_host` mode。放弃：会让 playbook/role 两套配置互斥分叉，校验复杂。

- **执行流程**：
  1. 校验参数与凭证类型（主机凭证=ssh；仓库凭证若有=external）。
  2. 临时目录 clone：`git clone --depth 1 --branch <ref> <repo_url> <dir>/repo`（超时限制）。
  3. 生成临时 playbook（`hosts: all`，`roles: [role_name]`，vars 来自 extra_vars 对象）+ inventory。
  4. 复用现有 ansible auth/执行路径运行。

- **git 认证（GoF：Strategy）**：按 external `auth_type` 选择认证准备器（map[string]func，沿用现有 `ansibleAuthPreparer` 的策略分发表达），仅通过临时文件/环境变量注入秘密，不拼入 argv。
  - `ssh_key`：写临时 key 文件（0600），设置 `GIT_SSH_COMMAND`（禁用交互）。
  - `basic/token`：使用 `GIT_ASKPASS` 临时脚本回传 username/secret（或等价的临时 helper），设置 `GIT_TERMINAL_PROMPT=0`；不把 token 写入 URL。
  - 备选：把 token 拼进 https URL。放弃：易泄露到进程参数/错误输出。

- **校验**：`repo_url` 允许 `https://`、`http://`、`ssh://`、`git@host:...` 常见形态但禁止空白/控制字符/`-` 开头；`ref`/`role_name` 使用严格白名单（字母数字/`._-`/`/` 限定）；`extra_vars` 必须为 JSON object。沿用 safeName 约束 ansible_bin/pythonpath。

## Risks / Trade-offs

- [git/仓库凭证泄露到日志或 argv] → 秘密仅走临时文件/env；命令参数记录不含 secret；复用脱敏规则。
- [repo_url 过宽导致 SSRF/内网探测] → v1 仅做格式/字符校验与超时；不放宽到任意 shell。后续可加 allowlist（非本次）。
- [role_name 手填错误] → 执行期 ansible 报错并记录日志；v1 不做远程发现。
- [外部凭证类型被误用于主机登录] → 任务执行校验主机凭证必须为 `ssh`，仓库凭证必须为 `external`。

## Migration Plan

- 无 DB 结构变更（凭证/任务表已通用）；仅代码+前端+规范。
- 回滚：回退代码；已创建的 external/ansible_role 记录保留但旧版不可识别（预期）。

## Open Questions

<!-- None. -->
