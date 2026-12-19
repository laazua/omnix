# Spec Delta

## MODIFIED Requirements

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
