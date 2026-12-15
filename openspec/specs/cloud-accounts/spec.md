# cloud-accounts Specification

## Purpose

提供云账号的集中管理能力：管理员可维护多厂商、多账号的访问凭证与区域配置，凭证加密存储并脱敏展示，为后续多云资源同步提供统一的账号来源与 Provider 适配入口。

## Requirements

### Requirement: 云账号管理（支持 endpoint）

系统 SHALL 允许管理员创建、查看、编辑、删除云账号。云账号 MUST 包含名称、provider（aliyun/tencent/aws）、AK、SK、regions、启用状态；MAY 包含可选 endpoint（用于沙盒/mock API）。AK/SK MUST 加密存储，列表与详情接口 MUST NOT 返回明文 SK。配置 endpoint 时，系统 MUST 仅接受显式的 `http` 或 `https` 地址，并 MUST 拒绝指向本地、环回、链路本地、内网或云元数据等非预期目标的地址；使用 endpoint 同步时，系统 MUST 限制响应体大小并拒绝超限响应。

#### Scenario: 管理员创建云账号

- **WHEN** 管理员提交合法的云账号信息
- **THEN** 系统保存账号，AK/SK 加密存储，SK 仅显示掩码

#### Scenario: 创建带 endpoint 的沙盒云账号

- **WHEN** 管理员提交包含 endpoint 的合法云账号信息
- **THEN** 系统保存 endpoint，后续同步使用该 endpoint

#### Scenario: 拒绝不安全的 endpoint

- **WHEN** 管理员提交的 endpoint 不是 http/https，或其目标属于本地/环回/内网/链路本地/元数据地址
- **THEN** 系统拒绝保存或拒绝使用该 endpoint，并返回可理解错误，不发起对该目标的同步请求

#### Scenario: endpoint 响应超限被拒绝

- **WHEN** endpoint 同步返回的响应体超过系统允许的大小上限
- **THEN** 系统终止该次读取并将同步结果标记为失败，不将超限内容写入资源数据

#### Scenario: 编辑账号不回显密钥

- **WHEN** 管理员打开编辑页
- **THEN** 系统展示名称/provider/regions/endpoint/启用状态与 AK/SK 掩码，不返回明文 SK；未填写新 SK 时保持原值

#### Scenario: 停用账号

- **WHEN** 管理员停用云账号
- **THEN** 账号保留但不再参与资源同步

#### Scenario: 非管理员访问

- **WHEN** 非 admin 用户访问云账号页面或 API
- **THEN** 系统拒绝并返回权限不足

### Requirement: 云凭证加密与脱敏

系统 SHALL 使用 `OMNIX_ENCRYPTION_KEY` 对云账号 secret 做对称加密后存储；系统 MUST NOT 在 API 响应、日志或错误信息中暴露明文 secret 或完整 access key。系统 MUST 拒绝缺失或已知不安全占位值的加密密钥。系统 SHALL 支持通过可选旧密钥解密存量密文以完成平滑轮换，新写入 MUST 使用当前主密钥。

#### Scenario: 密钥加密存储

- **WHEN** 管理员保存云账号 secret
- **THEN** 数据库中仅存储密文与必要的加密元数据，不存储明文 secret

#### Scenario: 列表脱敏

- **WHEN** 系统返回云账号信息
- **THEN** `access_key_id` 仅显示掩码（保留末 4 位），secret 不出现在响应中

#### Scenario: 未配置加密密钥

- **WHEN** `OMNIX_ENCRYPTION_KEY` 未配置或为已知占位默认值，且系统尝试加解密云账号 secret
- **THEN** 系统拒绝该操作并提示需要配置安全的 `OMNIX_ENCRYPTION_KEY`

#### Scenario: 密钥轮换后可读取旧密文

- **WHEN** 管理员配置新的 `OMNIX_ENCRYPTION_KEY` 并将旧密钥配置为 `OMNIX_ENCRYPTION_KEY_OLD`
- **THEN** 系统可解密旧密钥加密的存量密文，且新保存的 secret 使用新主密钥加密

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
