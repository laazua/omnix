# dev-resource-reset Specification

## Purpose

提供仅开发环境使用的资源域数据重置命令行工具，在单个事务内清理资源及其关联记录，并保留账号、凭证与系统配置。

## Requirements

### Requirement: 开发专用 CLI 入口

系统 SHALL 提供独立的资源域重置 CLI，且 MUST NOT 纳入正常 `make build` 发布产物或提供 HTTP API。工具 MUST 只接受显式传入的本地 SQLite 文件路径，MUST NOT 使用 `OMNIX_DB`、`OMNIX_DB_DRIVER`、`OMNIX_DB_DSN` 等环境变量推断目标库。

#### Scenario: 显式指定数据库路径
- **WHEN** 开发者执行工具并传入 `--db <本地 SQLite 文件>` 且文件存在
- **THEN** 工具针对该文件运行，不读取其他数据库环境变量

#### Scenario: 缺少或无效目标库
- **WHEN** 开发者未传入 `--db`、目标文件不存在或不是可访问的 SQLite 数据库
- **THEN** 工具拒绝运行并返回非零退出状态，不创建新数据库文件

### Requirement: 默认预演与显式确认

工具 SHALL 默认仅预演清理结果，打印目标数据库路径、各表待删除行数及合计，不修改任何数据；只有显式传入 `--yes` 时 MUST 执行实际清理。实际清理 MUST 在单个事务内完成，任一步失败 MUST 整体回滚并返回非零退出状态。

#### Scenario: 默认仅预演
- **WHEN** 开发者执行工具但未传入 `--yes`
- **THEN** 工具输出目标路径和各表待删除行数，数据库内容保持不变

#### Scenario: 显式确认执行
- **WHEN** 开发者传入 `--db <路径> --yes`
- **THEN** 工具在单个事务内完成全部清理并输出各表实际删除行数

#### Scenario: 执行失败回滚
- **WHEN** 清理事务中任一删除操作失败
- **THEN** 工具回滚全部已执行的删除并返回非零退出状态

### Requirement: 资源域清理边界

工具 SHALL 清理资源域数据：删除全部 `resource`、`resource_log`、`action_log`；删除引用资源的 `release_task`、对应 `release_task_run` 及关联 `release_sign_request`；清空 `diagnosis_connection_resource`；删除 `resource_id` 非空的 `diagnosis_run`。工具 MUST NOT 重置自增序列。工具 MUST NOT 删除或修改 `ticket` / `ticket_log` 等非资源域业务表（若存在历史数据则保留）。

#### Scenario: 清理资源及关联记录
- **WHEN** 开发者确认执行清理且数据库中包含资源及其关联的发布任务、签发请求、诊断连接资源关联与诊断记录
- **THEN** 上述资源域记录全部被删除，其他记录不受影响

#### Scenario: 仅删除关联资源的工单与诊断记录
- **WHEN** 数据库中存在工单记录或不关联资源的诊断记录
- **THEN** 工单记录与不关联资源的诊断记录被保留

### Requirement: 保留非资源域数据

工具 SHALL 保留用户、角色权限、云账号、认证凭证、模型配置、发布设置，以及不引用资源的发布任务和诊断记录。

#### Scenario: 保留账号与配置
- **WHEN** 开发者执行清理
- **THEN** 用户与权限、云账号、认证凭证、模型配置、发布设置保持原样，之后仍可重新同步资源并使用既有配置
