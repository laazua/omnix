# Spec Delta

## MODIFIED Requirements

### Requirement: Ansible 主机发布任务

系统 SHALL 支持创建并执行 Ansible 主机发布任务。任务 MUST 关联目标云主机与 SSH 凭证，并记录执行状态与日志。创建、更新或执行引用凭证的任务时，系统 MUST 校验调用者具备该凭证的使用授权（`release.auth`），不得仅凭 `release.tasks` 使用任意已存凭证。

#### Scenario: 创建 Ansible 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Ansible 发布任务（目标主机、凭证、playbook/role、版本变量）
- **THEN** 系统创建任务记录，初始状态为待执行

#### Scenario: 执行 Ansible 发布任务

- **WHEN** 用户触发执行 Ansible 发布任务
- **THEN** 系统后台执行 ansible-playbook，将输出写入日志，并将任务状态更新为成功或失败

#### Scenario: 目标主机缺少地址

- **WHEN** 目标主机没有可用 IP
- **THEN** 系统拒绝执行并返回可理解错误

#### Scenario: 无凭据授权的任务执行被拒绝

- **WHEN** 仅具备 `release.tasks` 但不具备 `release.auth` 的用户尝试创建、更新或执行引用已存凭证的 Ansible 发布任务
- **THEN** 系统拒绝请求并返回权限不足，且不泄露凭证明文、不执行任务

### Requirement: Kubernetes 发布任务

系统 SHALL 支持创建并执行 Kubernetes 发布任务。任务 MUST 关联 Kubernetes 凭证，并记录执行状态与日志。创建、更新或执行引用凭证的任务时，系统 MUST 校验调用者具备该凭证的使用授权（`release.auth`），不得仅凭 `release.tasks` 使用任意已存凭证。

#### Scenario: 创建 Kubernetes 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Kubernetes 发布任务（集群凭证、namespace、deployment、container、image tag）
- **THEN** 系统创建任务记录，初始状态为待执行

#### Scenario: 执行 Kubernetes 发布任务

- **WHEN** 用户触发执行 Kubernetes 发布任务
- **THEN** 系统后台执行 kubectl 更新镜像（或 apply），将输出写入日志，并将任务状态更新为成功或失败

#### Scenario: 无凭据授权的任务执行被拒绝

- **WHEN** 仅具备 `release.tasks` 但不具备 `release.auth` 的用户尝试创建、更新或执行引用已存凭证的 Kubernetes 发布任务
- **THEN** 系统拒绝请求并返回权限不足，且不泄露凭证明文、不执行任务
