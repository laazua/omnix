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

### Requirement: 发布日志查看

系统 SHALL 记录发布任务执行日志，并允许具备权限的用户查看。

#### Scenario: 查看任务日志

- **WHEN** 具备 `release.logs` 权限的用户查看任务日志
- **THEN** 系统展示任务状态、时间、执行输出与错误信息

#### Scenario: 无权限查看日志

- **WHEN** 不具备 `release.logs` 权限的用户访问日志接口
- **THEN** 系统拒绝并返回权限不足

### Requirement: 发布任务实时状态与日志

系统 SHALL 在发布任务执行期间更新运行状态并持续追加日志，使用户可在执行中查看进度。

#### Scenario: 执行中显示运行状态

- **WHEN** 用户触发发布任务执行
- **THEN** 任务状态进入 `running`，前端可在任务列表/详情中看到运行中状态

#### Scenario: 执行中查看实时日志

- **WHEN** 用户查看正在执行的发布任务
- **THEN** 系统返回已产生的日志内容，前端可轮询刷新并看到新增输出

#### Scenario: 执行完成更新最终状态

- **WHEN** 发布任务执行结束
- **THEN** 系统记录最终状态（success/failed）与完整日志

### Requirement: 发布任务运行记录保留

系统 SHALL 为每次发布任务执行保存运行记录，并按配置保留最近 N 次。读取或应用保留策略时，系统 MUST NOT 关闭或破坏全局数据库连接，且 MUST NOT 影响后续发布任务与其他接口的数据库操作。

#### Scenario: 保存运行记录

- **WHEN** 发布任务被执行
- **THEN** 系统创建一条运行记录，包含状态、开始/结束时间和日志

#### Scenario: 保留最近 N 次

- **WHEN** 某任务的运行记录超过 `OMNIX_RELEASE_KEEP_RUNS`（默认 10）
- **THEN** 系统仅保留最近 N 次记录，删除更早记录

#### Scenario: 查看历史运行记录

- **WHEN** 用户查看发布任务详情
- **THEN** 系统展示最近 N 次运行记录并可查看某次记录日志

#### Scenario: 保留策略不影响后续操作

- **WHEN** 系统在执行发布任务后读取或清理运行记录保留数量
- **THEN** 后续的发布任务查询、创建与状态更新仍可正常访问数据库
