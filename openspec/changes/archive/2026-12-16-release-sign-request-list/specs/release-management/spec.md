# Spec Delta

## ADDED Requirements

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
