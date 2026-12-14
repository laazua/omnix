# Proposal

## Why

项目支持阿里云/腾讯云/AWS 资源同步，但同步依赖真实云 SDK 与真实凭证，本地无法完整演示“云账号配置 → 三家云同步 → 资源台账/工单/动作”全链路。需要一个本机可运行的沙盒环境，用假云数据模拟三家云，覆盖资源管理组主要操作。

## What Changes

- 新增沙盒云模式：通过环境变量启用后，云同步使用内置 mock provider（aliyun/tencent/aws），返回固定样例实例，不调用真实云 SDK。
- 沙盒模式下可创建三家云账号并执行手动同步（全部/指定账号），同步结果按现有 upsert 规则写入资源台账。
- 新增 `make sandbox`（或等效脚本）启动隔离沙盒：独立 DB/端口/secret/actions 配置，不影响现有数据。
- 沙盒预置最小演示数据：管理员账号、三家云账号、示例资源/工单（可选但推荐）、本地 webhook/deeplink 动作配置。
- 不改变生产模式默认行为；未启用沙盒时仍使用真实 provider。

## Capabilities

### New Capabilities

- `local-cloud-sandbox`：本地沙盒环境可模拟阿里云/腾讯云/AWS 资源发现与同步，并提供可演示资源管理操作的隔离运行方式。

### Modified Capabilities

- `cloud-resource-sync`：在沙盒模式下同步来源改为 mock provider，触发/权限/upsert 语义不变。

## Impact

- 后端：`internal/cloud`（sandbox registry/mock providers）、`internal/app/run.go` 或 syncer 构造、可选 seed。
- 脚本/构建：`Makefile`、`scripts/` 或 e2e 风格启动脚本。
- 配置：沙盒 actions.json。
- 文档：README 增加沙盒启动说明。
- API/数据库结构：无新增表结构；复用现有云账号/资源/工单。
