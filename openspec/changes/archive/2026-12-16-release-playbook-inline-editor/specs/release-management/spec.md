# Spec Delta

## MODIFIED Requirements

### Requirement: Ansible 主机发布任务

系统 SHALL 支持创建并执行 Ansible 主机发布任务。任务 MUST 关联一个或多个目标云主机与一个 SSH 凭证（同一任务共用同一凭据），并记录执行状态与日志。任务 MUST 支持 `path` 与 `inline` 两种 Playbook 配置模式：`path` 使用 Omnix 运行主机上的 playbook 路径；`inline` 使用页面提交的单文件 YAML playbook 内容。inline 模式 MUST 校验内容非空、YAML 语法合法且不超过大小上限；执行时系统 MUST 使用该内容生成临时 playbook 文件并传给 ansible-playbook。创建、更新或执行引用凭证的任务时，系统 MUST 校验调用者具备该凭证的使用授权（`release.auth`），不得仅凭 `release.tasks` 使用任意已存凭证。

#### Scenario: 创建单主机 Ansible 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Ansible 发布任务（单个目标主机、凭证、playbook/role、版本变量）
- **THEN** 系统创建任务记录，初始状态为待执行，任务目标主机包含所选主机

#### Scenario: 创建多主机 Ansible 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Ansible 发布任务并选择多个目标主机（同一凭证、同一 playbook/role、版本变量）
- **THEN** 系统创建任务记录，初始状态为待执行，任务目标主机包含全部所选主机

#### Scenario: 创建 inline Playbook 发布任务

- **WHEN** 用户选择 inline 模式并提交合法的 YAML playbook 内容与其他必填配置
- **THEN** 系统保存该任务配置，后续详情可查看该模式与内容

#### Scenario: inline Playbook 内容无效

- **WHEN** 用户在 inline 模式提交空内容、非法 YAML 或超过大小上限的 playbook 内容
- **THEN** 系统拒绝保存并返回可理解的校验错误

#### Scenario: 执行 Ansible 发布任务（多主机一次执行）

- **WHEN** 用户触发执行包含一个或多个目标主机的 Ansible 发布任务
- **THEN** 系统后台生成包含全部目标主机的 inventory 并执行一次 ansible-playbook，将输出写入日志，并将任务状态更新为成功或失败

#### Scenario: 执行 inline Playbook 发布任务

- **WHEN** 用户触发执行 inline 模式的 Ansible 发布任务
- **THEN** 系统将 playbook 内容写入本次执行临时目录中的 YAML 文件并作为 ansible-playbook 输入执行，任务结束后临时目录被清理

#### Scenario: 目标主机缺少地址

- **WHEN** 任一目标主机没有可用 IP
- **THEN** 系统拒绝执行并返回可理解错误，错误信息标识缺少地址的主机

#### Scenario: 无凭据授权的任务执行被拒绝

- **WHEN** 仅具备 `release.tasks` 但不具备 `release.auth` 的用户尝试创建、更新或执行引用已存凭证的 Ansible 发布任务
- **THEN** 系统拒绝请求并返回权限不足，且不泄露凭证明文、不执行任务

#### Scenario: 兼容旧单主机任务

- **WHEN** 系统读取或执行仅包含旧 `resource_id`（无 `resource_ids`）的历史 Ansible 任务
- **THEN** 系统按单目标主机正常展示与执行，行为与升级前一致

#### Scenario: 兼容旧路径模式任务

- **WHEN** 系统读取或执行仅包含 `playbook` 路径且无 inline 内容的历史 Ansible 任务
- **THEN** 系统按路径模式正常展示与执行，行为与升级前一致
