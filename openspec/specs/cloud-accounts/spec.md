# cloud-accounts Specification

## Purpose

提供云账号的集中管理能力：管理员可维护多厂商、多账号的访问凭证与区域配置，凭证加密存储并脱敏展示，为后续多云资源同步提供统一的账号来源与 Provider 适配入口。

## Requirements

### Requirement: 云账号管理

系统 SHALL 允许管理员创建、查看、编辑、启用/停用和删除云账号。云账号至少包含名称、provider（`aliyun`/`tencent`/`aws`）、`access_key_id`、区域列表（一个或多个）、启用状态。非管理员 MUST NOT 访问云账号管理接口与页面。

#### Scenario: 管理员创建云账号

- **WHEN** 管理员提交名称、provider、access_key_id、secret、区域列表均合法的云账号
- **THEN** 系统保存该账号并在账号列表中可见，secret 不以明文返回

#### Scenario: 非管理员访问

- **WHEN** 非 admin 用户访问云账号列表或创建/编辑/删除接口
- **THEN** 系统拒绝并返回权限不足

#### Scenario: 编辑账号不回显密钥

- **WHEN** 管理员打开已有云账号的编辑页
- **THEN** 页面显示名称/provider/access_key_id 掩码/区域/启用状态，但不显示已保存的 secret；仅当管理员填写新 secret 时才更新密钥

#### Scenario: 停用账号

- **WHEN** 管理员将账号设为停用
- **THEN** 账号保留在系统中但标记为停用，后续同步流程不得使用该账号

### Requirement: 云凭证加密与脱敏

系统 SHALL 使用 `OMNIX_ENCRYPTION_KEY` 对云账号 secret 做对称加密后存储；系统 MUST NOT 在 API 响应、日志或错误信息中暴露明文 secret 或完整 access key。

#### Scenario: 密钥加密存储

- **WHEN** 管理员保存云账号 secret
- **THEN** 数据库中仅存储密文与必要的加密元数据，不存储明文 secret

#### Scenario: 列表脱敏

- **WHEN** 系统返回云账号信息
- **THEN** `access_key_id` 仅显示掩码（保留末 4 位），secret 不出现在响应中

#### Scenario: 未配置加密密钥

- **WHEN** `OMNIX_ENCRYPTION_KEY` 未配置且管理员尝试创建或更新含 secret 的云账号
- **THEN** 系统拒绝保存并提示需要配置 `OMNIX_ENCRYPTION_KEY`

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
