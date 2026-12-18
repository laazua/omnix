# Proposal

## Why

系统已具备云账号管理与阿里云适配器（`cloud-accounts`），但 provider 注册表尚未接入腾讯云与 AWS，无法满足“多厂商”纳管需求。需要在不改变账号模型与同步主流程的前提下补齐两家适配器。

## What Changes

- 新增腾讯云 CVM 适配器：使用账号 AK/SK（SecretId/SecretKey）与手填区域查询实例，输出归一化 `CloudInstance`
- 新增 AWS EC2 适配器：使用账号长期 AK/SK 与手填区域查询实例，输出归一化 `CloudInstance`（本期不支持 IAM Role/STS）
- 将两家适配器注册进默认 provider 注册表；`tencent`/`aws` 账号可被同步链路识别
- 统一错误处理：认证失败、区域无效、限流/超时返回明确错误，不 panic
- 本变更**不**修改云账号表结构、不改同步调度、不做自动发现区域、不支持 STS

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `cloud-accounts`: Provider 适配器从“仅阿里云”扩展到“阿里云 + 腾讯云 + AWS”（实例发现能力）

## Impact

- 修改：`internal/app/cloud_provider.go`（或拆分 provider 文件）、`go.mod/go.sum`（新增腾讯云/AWS SDK）
- 测试：适配器归一化/错误映射单元测试（fake client，不依赖真实云）
- 风险：依赖体积增大；真实连通性需凭证手工验证
