# Spec Delta

## ADDED Requirements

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
