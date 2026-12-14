# Proposal

## Why

当前沙盒把 mock 云数据直接注入 Omnix，不符合预期。用户需要一个独立的“模拟云平台”环境：在单独 Web 页面登录后，按阿里云/腾讯云/AWS 三个平台自己创建测试数据；再在现有 Omnix 运维管理平台中通过云账号同步这些数据，模拟真实资源操作链路。

## What Changes

- 新增独立云平台沙盒服务（单独页面/端口）：支持登录后切换阿里云/腾讯云/AWS 三个平台，管理实例测试数据（新增/编辑/删除/列表）。
- 沙盒服务提供供 Omnix 同步使用的 mock API（按 provider+region 返回实例）。
- Omnix 云账号新增可选 `endpoint`（沙盒 API 地址）；当 endpoint 配置时，aliyun/tencent/aws provider 从该 endpoint 拉取实例，不调用真实云 SDK。
- Omnix 现有资源管理链路保持不变：云账号配置、手动/指定账号同步、资源台账、工单、RBAC、动作均复用。
- 提供本地启动命令同时/分别启动“云平台沙盒”和 Omnix（隔离数据）。

## Capabilities

### New Capabilities

- `mock-cloud-console`：独立模拟云平台控制台与 mock API，支持三家云测试数据管理。

### Modified Capabilities

- `cloud-accounts`：云账号支持可选 endpoint 配置。
- `cloud-resource-sync`：provider 在配置 endpoint 时从沙盒 endpoint 拉取实例。

## Impact

- 后端：云账号模型/存储/接口增加 endpoint；provider 支持 endpoint 拉取；新增 sandbox console 服务（cmd/internal）。
- 前端：云账号表单增加 endpoint 字段；新增独立沙盒页面（可独立前端或简单内置页面）。
- 数据库：cloud_account 增加 endpoint 列（迁移）。
- 文档/脚本：启动说明。
