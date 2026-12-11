# Proposal

## Why

当前阿里云同步只支持通过环境变量注入单组 AK/SK/Region（`ALIBABA_CLOUD_*`），无法管理多个云账号，也无法扩展到其他厂商。要支持“同厂商多账号 + 多厂商”并让凭证可被系统管理，必须先有云账号的存储、加密与管理能力。

## What Changes

- 新增“云账号”能力：管理员可在系统中创建/编辑/启用停用/删除云账号，字段包括 `provider`（阿里云/腾讯云/AWS）、名称、`access_key_id`、密钥（仅写入不回显）、区域列表（手填）、启用状态
- 凭证安全：`secret` 使用 `OMNIX_ENCRYPTION_KEY`（服务端环境变量）做 AES-GCM 加密后落库；API 永不返回明文密钥，只返回掩码（如 `AK****abcd`）；日志/错误信息不包含 AK/SK
- 权限：仅 `admin` 可管理云账号；`ops/requester` 无权访问
- Provider 抽象：定义统一的云厂商适配器接口（列实例所需的最小能力）与注册表；本变更落地**阿里云**适配器（复用现有 ECS 拉取逻辑），腾讯云/AWS 适配器在后续变更实现
- 账号与资源关联预留：`resource.cloud_account_id` 已存在（前序变更已加列）；本变更不迁移旧同步链路，但提供按账号读取配置的基础
- 本变更**不**切换现有 `ALIBABA_CLOUD_*` 环境变量同步路径（由后续 `cloud-resource-sync` 变更处理），也不实现腾讯云/AWS 适配器与到期通知

## Capabilities

### New Capabilities

- `cloud-accounts`: 云账号的管理、加密存储、掩码展示与 Provider 适配器注册

### Modified Capabilities

（无）

## Impact

- 新增：`internal/app/cloud_account*.go`（模型/存储/加密/Provider 接口）、`internal/app/api.go`（/api/cloud-accounts*）、`web/src/`（账号管理页）、测试
- 依赖：Go 标准库 `crypto/aes`、`crypto/cipher`；不新增第三方依赖
- 配置：新增 `OMNIX_ENCRYPTION_KEY`（未设置时账号管理写入接口报错并提示，不影响现有功能）
- 兼容性：现有 `ALIBABA_CLOUD_*` 同步保持不变；未配置加密密钥不影响非云账号功能
