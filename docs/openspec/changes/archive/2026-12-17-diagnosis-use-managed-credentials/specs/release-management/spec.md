# Spec Delta

## ADDED Requirements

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
