# Spec Delta

## MODIFIED Requirements

### Requirement: 发布凭证管理

系统 SHALL 支持管理发布所需凭证，包括 SSH 用户名/密码、SSH 私钥、SSH CA 签发代理（`ssh_ca_agent`，由内网 CA agent 出站签发短期证书）、手工粘贴的 SSH CA 证书（`ssh_cert`）、Kubernetes kubeconfig/token，以及三方接口凭证（`external`，支持 `token`/`basic`/`ssh_key` 认证，用于代码仓库等外部接口认证）。凭证明文/敏感字段 MUST 加密存储，前端与列表接口 MUST NOT 返回明文。`ssh_ca_agent` 凭据 MUST 仅保存签发元数据（模式、主体、TTL 等），MUST NOT 要求或保存 CA 私钥。

#### Scenario: 创建 SSH 凭证

- **WHEN** 管理员创建类型为 `ssh` 的凭证并提交名称、用户名、密码或私钥
- **THEN** 系统保存凭证，敏感字段加密存储，列表仅显示脱敏信息

#### Scenario: 创建 SSH CA 签发代理凭证

- **WHEN** 管理员创建类型为 `ssh`、认证方式为 `ssh_ca_agent` 的凭证并提交名称、用户名、签发模式（user/host）、主体与 TTL 等元数据
- **THEN** 系统保存凭证元数据，不要求 CA 私钥或证书内容，列表仅显示非敏感信息

#### Scenario: 创建 Kubernetes 凭证

- **WHEN** 管理员创建类型为 `kubernetes` 的凭证并提交名称、kubeconfig 或集群地址与 token
- **THEN** 系统保存凭证，敏感字段加密存储，列表仅显示脱敏信息

#### Scenario: 创建三方接口凭证

- **WHEN** 管理员创建类型为 `external` 的凭证并提交名称、认证方式（`token`/`basic`/`ssh_key`）及对应敏感字段
- **THEN** 系统保存凭证，敏感字段加密存储，列表仅显示脱敏信息

#### Scenario: 无权限访问

- **WHEN** 不具备 `system.credentials` 权限的用户访问凭证接口
- **THEN** 系统拒绝并返回权限不足

## ADDED Requirements

### Requirement: Ansible Role 发布任务
系统 SHALL 支持创建并执行 `ansible_role` 类型发布任务，从指定 Git 仓库的指定 ref 拉取 role 并在所选主机上执行。任务 MUST 关联目标主机与 SSH 主机凭证，并 MAY 关联 `external` 仓库凭证用于私有仓库拉取。

#### Scenario: 创建 Ansible Role 发布任务
- **WHEN** 具备发布任务权限的用户提交 `ansible_role` 任务，且 `repo_url`、`ref`、`role_name`、目标主机与主机凭证合法
- **THEN** 系统保存任务配置并在任务列表展示（仓库凭证为可选）

#### Scenario: 执行 Ansible Role 发布任务
- **WHEN** 用户触发执行 `ansible_role` 任务
- **THEN** 系统使用仓库凭证（如配置）拉取指定仓库 ref 到临时目录，生成仅调用所选 role 的临时 playbook，复用现有 inventory/SSH 认证执行并记录日志与状态

#### Scenario: 私有仓库认证失败
- **WHEN** 仓库拉取因凭证缺失、无效或权限不足失败
- **THEN** 系统将任务标记为失败并记录可理解错误，不泄露凭证明文

#### Scenario: repo_url/ref/role_name 非法
- **WHEN** 用户提交的 `repo_url`、`ref` 或 `role_name` 包含非法字符或非法形态
- **THEN** 系统拒绝保存或执行并返回明确错误，不执行外部命令

#### Scenario: 无凭据授权的任务执行被拒绝
- **WHEN** 仅具备 `release.tasks` 但不具备 `system.credentials` 的用户尝试创建、更新或执行引用已存凭证的 Ansible Role 发布任务
- **THEN** 系统拒绝请求并返回权限不足，且不泄露凭证明文、不执行任务
