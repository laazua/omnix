# release-management Specification

## Purpose

提供发版管理能力：维护发布凭证、创建并执行主机/容器发布任务、记录发布日志，支持将版本发布到云主机（Ansible）或 Kubernetes 集群。

## Requirements

### Requirement: 发布凭证管理

系统 SHALL 支持管理发布凭证，用于连接云主机或 Kubernetes 集群。凭证敏感字段 MUST 加密存储，接口 MUST NOT 返回明文密钥。

#### Scenario: 创建主机 SSH 凭证

- **WHEN** 管理员创建类型为 `ssh` 的凭证并提交名称、用户名、私钥/密码
- **THEN** 系统保存凭证，敏感字段加密存储，列表仅显示脱敏信息

#### Scenario: 创建 Kubernetes 凭证

- **WHEN** 管理员创建类型为 `kubernetes` 的凭证并提交名称、kubeconfig 或集群地址与 token
- **THEN** 系统保存凭证，敏感字段加密存储，列表仅显示脱敏信息

#### Scenario: 无权限访问

- **WHEN** 不具备 `release.auth` 权限的用户访问凭证接口
- **THEN** 系统拒绝并返回权限不足

### Requirement: Ansible 主机发布任务

系统 SHALL 支持创建并执行 Ansible 主机发布任务。任务 MUST 关联目标云主机与 SSH 凭证，并记录执行状态与日志。

#### Scenario: 创建 Ansible 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Ansible 发布任务（目标主机、凭证、playbook/role、版本变量）
- **THEN** 系统创建任务记录，初始状态为待执行

#### Scenario: 执行 Ansible 发布任务

- **WHEN** 用户触发执行 Ansible 发布任务
- **THEN** 系统后台执行 ansible-playbook，将输出写入日志，并将任务状态更新为成功或失败

#### Scenario: 目标主机缺少地址

- **WHEN** 目标主机没有可用 IP
- **THEN** 系统拒绝执行并返回可理解错误

### Requirement: Kubernetes 发布任务

系统 SHALL 支持创建并执行 Kubernetes 发布任务。任务 MUST 关联 Kubernetes 凭证，并记录执行状态与日志。

#### Scenario: 创建 Kubernetes 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Kubernetes 发布任务（集群凭证、namespace、deployment、container、image tag）
- **THEN** 系统创建任务记录，初始状态为待执行

#### Scenario: 执行 Kubernetes 发布任务

- **WHEN** 用户触发执行 Kubernetes 发布任务
- **THEN** 系统后台执行 kubectl 更新镜像（或 apply），将输出写入日志，并将任务状态更新为成功或失败

### Requirement: 发布日志查看

系统 SHALL 记录发布任务执行日志，并允许具备权限的用户查看。

#### Scenario: 查看任务日志

- **WHEN** 具备 `release.logs` 权限的用户查看任务日志
- **THEN** 系统展示任务状态、时间、执行输出与错误信息

#### Scenario: 无权限查看日志

- **WHEN** 不具备 `release.logs` 权限的用户访问日志接口
- **THEN** 系统拒绝并返回权限不足
