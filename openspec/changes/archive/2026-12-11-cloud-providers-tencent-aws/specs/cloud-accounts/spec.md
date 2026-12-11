# Spec Delta

## MODIFIED Requirements

### Requirement: Provider 适配器注册

系统 SHALL 定义统一的云厂商实例发现接口，并通过 provider 注册表按账号 provider 选择适配器。内置适配器至少包含阿里云 ECS、腾讯云 CVM、AWS EC2；未知 provider MUST 被明确拒绝。

#### Scenario: 阿里云适配器可用

- **WHEN** 系统为 provider=`aliyun` 的账号执行实例发现
- **THEN** 适配器返回归一化的实例列表（至少包含 external_id、名称、规格、IP、区域、状态、创建时间）

#### Scenario: 腾讯云适配器可用

- **WHEN** 系统为 provider=`tencent` 的账号执行实例发现
- **THEN** 适配器使用账号 SecretId/SecretKey 与指定区域查询 CVM，并返回归一化实例列表

#### Scenario: AWS 适配器可用

- **WHEN** 系统为 provider=`aws` 的账号执行实例发现
- **THEN** 适配器使用账号长期 AK/SK 与指定区域查询 EC2，并返回归一化实例列表

#### Scenario: 未实现的 provider

- **WHEN** 系统遇到注册表中不存在的 provider
- **THEN** 系统返回明确错误（不 panic、不误报成功）

#### Scenario: 区域列表生效

- **WHEN** 账号配置了多个区域
- **THEN** 实例发现按所配置区域逐一查询并合并结果；单个区域失败不影响其他区域的已成功结果，但整体结果需标记失败原因
