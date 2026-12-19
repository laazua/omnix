# release-management Specification

## Purpose

提供发版管理能力：维护发布凭证、创建并执行主机/容器发布任务、记录发布日志，支持将版本发布到云主机（Ansible）或 Kubernetes 集群。

## Requirements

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

### Requirement: Ansible 主机发布任务

系统 SHALL 支持创建并执行 Ansible 主机发布任务。任务 MUST 关联一个或多个目标云主机与一个 SSH 凭证（同一任务共用同一凭据），并记录执行状态与日志。Playbook MUST 来自受限目录 `OMNIX_PLAYBOOK_DIR`（默认 `./playbooks`）内的 `.yml`/`.yaml` 文件：用户可从目录已有文件中选择，也可通过页面编辑器以自定义文件名保存到该目录后再选择。选择已有文件时界面 MUST 支持按名称搜索过滤。新建 playbook 时界面 MUST 支持从已有 playbook 导入内容作为模板，且 MUST NOT 自动复用原文件名。系统 MUST 拒绝路径穿越或目录外文件。创建、更新或执行引用凭证的任务时，系统 MUST 校验调用者具备该凭证的使用授权（`system.credentials`），不得仅凭 `release.tasks` 使用任意已存凭证。凭证为 `ssh_ca_agent` 时，系统 MUST 通过内网 CA agent 出站拉取/回传机制获取短期证书后再执行，且不得降级为其他认证方式。

#### Scenario: 创建单主机 Ansible 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Ansible 发布任务（单个目标主机、凭证、所选 playbook、版本变量）
- **THEN** 系统创建任务记录，初始状态为待执行，任务目标主机包含所选主机

#### Scenario: 创建多主机 Ansible 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Ansible 发布任务并选择多个目标主机（同一凭证、同一 playbook、版本变量）
- **THEN** 系统创建任务记录，初始状态为待执行，任务目标主机包含全部所选主机

#### Scenario: 选择目录内已有 Playbook 创建任务

- **WHEN** 具备 `release.tasks` 权限的用户从受限目录下拉列表选择一个已有 `.yml/.yaml` playbook 并提交 Ansible 发布任务
- **THEN** 系统保存任务配置中的 playbook 文件名/引用，任务可被正常执行

#### Scenario: 搜索过滤 Playbook

- **WHEN** 用户在 Playbook 选择框输入关键字
- **THEN** 列表仅显示名称匹配的 playbook，用户可从过滤结果中选择

#### Scenario: 导入已有 Playbook 作为新建模板

- **WHEN** 用户在 Playbook 编辑弹窗选择一个已有 playbook 进行导入
- **THEN** 系统将该 playbook 内容载入编辑器但不自动填充文件名，用户可填写新文件名后保存为新文件

#### Scenario: 新建自定义文件名 Playbook

- **WHEN** 用户在 Playbook 编辑弹窗中输入合法自定义文件名与合法 YAML 内容并保存
- **THEN** 系统将文件保存到 `OMNIX_PLAYBOOK_DIR` 目录内，文件名可被后续下拉选择

#### Scenario: 拒绝非法 Playbook 文件名或路径

- **WHEN** 用户尝试保存或选择包含路径分隔、越界路径、非 `.yml/.yaml` 后缀或空名称的 playbook
- **THEN** 系统拒绝请求并返回可理解的校验错误

#### Scenario: 执行选中目录 Playbook 的任务（多主机一次执行）

- **WHEN** 用户触发执行引用目录内 playbook 的 Ansible 发布任务（一个或多个目标主机）
- **THEN** 系统在受限目录内解析所选 playbook，生成包含全部目标主机的 inventory 并执行一次 ansible-playbook，将输出写入日志并更新最终状态

#### Scenario: 使用 SSH CA 签发代理凭证执行任务

- **WHEN** 用户触发执行引用 `ssh_ca_agent` 凭证的 Ansible 发布任务
- **THEN** 系统生成临时密钥对并创建签发请求，等待内网 CA agent 回传签名证书后使用临时证书执行；任务结束清理临时密钥材料

#### Scenario: SSH CA 签发超时或被拒绝

- **WHEN** `ssh_ca_agent` 签发请求超时、被拒绝或返回无效证书
- **THEN** 系统将任务标记为失败并记录可理解错误，不使用其他凭证方式降级执行

#### Scenario: 目标主机缺少地址

- **WHEN** 任一目标主机没有可用 IP
- **THEN** 系统拒绝执行并返回可理解错误，错误信息标识缺少地址的主机

#### Scenario: 无凭据授权的任务执行被拒绝

- **WHEN** 仅具备 `release.tasks` 但不具备 `system.credentials` 的用户尝试创建、更新或执行引用已存凭证的 Ansible 发布任务
- **THEN** 系统拒绝请求并返回权限不足，且不泄露凭证明文、不执行任务

#### Scenario: 兼容旧单主机任务

- **WHEN** 系统读取或执行仅包含旧 `resource_id`（无 `resource_ids`）的历史 Ansible 任务
- **THEN** 系统按单目标主机正常展示与执行，行为与升级前一致

#### Scenario: 兼容旧路径模式任务

- **WHEN** 系统读取或执行仅包含历史 `playbook` 路径且无 inline 内容的旧 Ansible 任务
- **THEN** 系统按原路径模式正常展示与执行，行为与升级前一致

#### Scenario: 兼容旧 inline Playbook 任务

- **WHEN** 系统读取或执行历史 `playbook_mode=inline` 且包含 `playbook_content` 的旧 Ansible 任务
- **THEN** 系统按 inline 内容正常展示与执行，行为与升级前一致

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

### Requirement: Kubernetes 发布任务

系统 SHALL 支持创建并执行 Kubernetes 发布任务。任务 MUST 关联 Kubernetes 凭证，并记录执行状态与日志。创建、更新或执行引用凭证的任务时，系统 MUST 校验调用者具备该凭证的使用授权（`system.credentials`），不得仅凭 `release.tasks` 使用任意已存凭证。

#### Scenario: 创建 Kubernetes 发布任务

- **WHEN** 具备 `release.tasks` 权限的用户提交 Kubernetes 发布任务（集群凭证、namespace、deployment、container、image tag）
- **THEN** 系统创建任务记录，初始状态为待执行

#### Scenario: 执行 Kubernetes 发布任务

- **WHEN** 用户触发执行 Kubernetes 发布任务
- **THEN** 系统后台执行 kubectl 更新镜像（或 apply），将输出写入日志，并将任务状态更新为成功或失败

#### Scenario: 无凭据授权的任务执行被拒绝

- **WHEN** 仅具备 `release.tasks` 但不具备 `system.credentials` 的用户尝试创建、更新或执行引用已存凭证的 Kubernetes 发布任务
- **THEN** 系统拒绝请求并返回权限不足，且不泄露凭证明文、不执行任务

### Requirement: Helm Chart 发布任务
系统 SHALL 支持创建并执行 `helm` 类型发布任务，使用已配置的 `kubernetes` 凭证（kubeconfig）在目标集群执行 Helm 发布。

#### Scenario: 创建 Helm 发布任务
- **WHEN** 具备发布任务权限的用户提交 `helm` 任务，且 `release_name`、`chart`、凭证等必填字段合法
- **THEN** 系统保存任务配置（含可选 `namespace`/`chart_version`/`values_yaml`/`helm_bin`）并在任务列表展示

#### Scenario: 执行 Helm 发布
- **WHEN** 用户触发执行 `helm` 任务
- **THEN** 系统使用任务关联的 kubeconfig 调用 `helm upgrade --install` 发布指定 chart，并记录执行日志与成功/失败状态

#### Scenario: chart 或 release_name 非法
- **WHEN** 用户提交的 `chart`、`release_name`、`namespace`、`chart_version` 或 `helm_bin` 包含非法字符/非法形态
- **THEN** 系统拒绝保存或执行并返回明确错误，不执行外部命令

#### Scenario: values_yaml 参与发布
- **WHEN** 任务配置了 `values_yaml`
- **THEN** 系统将 values 内容作为临时文件传递给 Helm（不在日志中回显敏感凭证），按配置完成发布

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

### Requirement: SSH CA 签发请求与内网 Agent 接口

系统 SHALL 为 `ssh_ca_agent` 凭证提供签发请求记录与内网 agent 出站接口。agent 接口 MUST 使用独立鉴权（非用户会话），且请求/结果处理 MUST 幂等。

#### Scenario: agent 拉取待签请求

- **WHEN** 已鉴权的内网 CA agent 出站调用 pull 接口
- **THEN** 系统返回待处理签发请求（含 request_id、公钥、模式、主体、TTL、任务上下文），无待处理时返回空结果

#### Scenario: agent 回传签名证书

- **WHEN** 已鉴权的内网 CA agent 回传与待处理请求匹配的签名结果
- **THEN** 系统记录证书结果并使对应执行流程继续，重复回传同一 request_id 不产生重复生效结果

#### Scenario: agent 回传失败结果

- **WHEN** 已鉴权的内网 CA agent 回传拒绝或错误结果
- **THEN** 系统记录失败原因并使对应执行流程失败

#### Scenario: 未鉴权访问 agent 接口

- **WHEN** 未提供有效 agent 鉴权的调用方访问 pull/result 接口
- **THEN** 系统拒绝请求且不泄露签发请求内容

### Requirement: 内部签发接口 mTLS 与限流

系统 SHALL 对内部 CA 签发接口（pull/result）提供可配置的 mTLS 客户端证书校验与按 agent 身份限流。

#### Scenario: 启用 mTLS 后校验客户端证书

- **WHEN** Omnix 配置了受信 CA 且 agent 访问内部签发接口
- **THEN** 系统仅接受具备受信 client 证书的请求，未提供或不受信证书的请求被拒绝

#### Scenario: mTLS 与 token 叠加

- **WHEN** 部署同时启用 client 证书校验与 agent token 校验
- **THEN** 系统要求两者同时满足才允许访问内部签发接口

#### Scenario: 超限返回 429

- **WHEN** 同一 agent 身份在限流窗口内超过 pull/result 请求配额
- **THEN** 系统返回 429 并不泄露签发请求内容

### Requirement: SSH CA 签发请求只读查询

系统 SHALL 提供 SSH CA 签发请求的只读查询接口供授权用户排障查看，响应 MUST 不包含证书内容或 SSH 公钥材料。

#### Scenario: 查询签发请求列表

- **WHEN** 具备发布凭证管理权限的用户查询签发请求列表
- **THEN** 系统返回请求记录（至少包含 request_id、关联任务/执行/凭证标识、模式、主体信息摘要、TTL、状态、请求人、错误原因、时间字段），不返回 `certificate` 与 `public_key`

#### Scenario: 按状态筛选

- **WHEN** 用户按状态筛选签发请求
- **THEN** 系统仅返回匹配状态的记录

#### Scenario: 无权限拒绝

- **WHEN** 不具备发布凭证管理权限的用户查询签发请求
- **THEN** 系统拒绝请求

### Requirement: 诊断连接凭证选项查询

系统 SHALL 提供供诊断连接引用的凭证选项只读查询，响应 MUST 不包含凭证密钥。

#### Scenario: 查询凭证选项

- **WHEN** 具备诊断连接管理权限的用户查询凭证选项
- **THEN** 系统返回可引用凭证的元数据（至少包含 id、名称、类型、认证方式、用户名、端口），不返回 `secret`/`secret_masked` 等敏感内容

#### Scenario: 按类型筛选

- **WHEN** 用户按凭证类型查询选项
- **THEN** 系统仅返回匹配类型的凭证选项；按 `ssh` 查询包含 `password`、`private_key`、`ssh_cert`、`ssh_ca_agent`，按 `kubernetes` 查询包含 Kubernetes 凭证

#### Scenario: 无权限拒绝

- **WHEN** 不具备诊断连接管理权限的用户查询凭证选项
- **THEN** 系统拒绝请求


### Requirement: 发布任务 Webhook 触发

系统 SHALL 为每个发布任务提供独立的 webhook URL 与高熵 token，供代码仓库配置后触发任务自动执行。webhook 接口 MUST 不依赖用户会话与 CSRF，且仅通过 token 校验触发；系统 MUST NOT 解析 Git 平台特定事件或分支规则。

#### Scenario: 合法 webhook 触发任务执行

- **WHEN** 外部系统向某任务的 webhook URL 发送 POST 请求且 token 有效、任务当前可执行
- **THEN** 系统创建一次触发来源为 `webhook` 的运行记录并异步执行任务，返回成功响应且不泄露内部细节

#### Scenario: 任务不可执行时拒绝触发

- **WHEN** 外部系统调用有效 webhook URL，但目标任务处于 `running` 或其他不可执行状态
- **THEN** 系统返回 `409` 冲突错误，不排队、不创建新的执行

#### Scenario: 无效 token 被拒绝

- **WHEN** 外部系统调用 webhook 接口但 token 缺失、无效或已停用
- **THEN** 系统拒绝请求且不泄露任务是否存在或 token 校验细节

### Requirement: 发布任务 Webhook 生命周期管理

系统 SHALL 为发布任务自动生成 webhook token，并允许具备发布任务管理权限的用户查看/复制 webhook URL、重新生成 token、禁用或启用 webhook。重新生成后旧 token MUST 立即失效。webhook token MUST 按敏感信息处理，不得写入日志或错误响应。

#### Scenario: 新建任务自动生成 webhook

- **WHEN** 用户创建发布任务
- **THEN** 系统为该任务生成可用的 webhook token 与 URL，任务可被仓库配置调用

#### Scenario: 重新生成 token

- **WHEN** 具备发布任务管理权限的用户对任务重新生成 webhook token
- **THEN** 系统生成新 token 并使旧 webhook URL 立即失效

#### Scenario: 禁用与启用 webhook

- **WHEN** 具备发布任务管理权限的用户禁用或启用任务 webhook
- **THEN** 禁用后该任务 webhook 请求被拒绝；启用后使用当前有效 token 的请求可正常触发

#### Scenario: 存量任务具备 webhook 能力

- **WHEN** 系统升级后读取历史发布任务
- **THEN** 历史任务具备可用的 webhook token/URL（或按迁移策略补齐），不影响原有手动执行与查看行为

#### Scenario: 无权限管理 webhook

- **WHEN** 不具备发布任务管理权限的用户尝试查看或管理任务 webhook
- **THEN** 系统拒绝请求并返回权限不足
