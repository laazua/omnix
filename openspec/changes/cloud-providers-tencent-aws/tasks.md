# Tasks

## 1. 腾讯云适配器

- [x] 1.1 引入腾讯云 CVM SDK 依赖并实现 `TencentProvider`（SecretId/SecretKey + region 查询 + 分页/字段映射）
- [x] 1.2 单元测试：归一化字段、状态映射、错误包装（不含 secret）

## 2. AWS 适配器

- [x] 2.1 引入 AWS SDK v2 EC2 依赖并实现 `AWSProvider`（静态 AK/SK + region 查询 + 分页/Tag 名称）
- [x] 2.2 单元测试：归一化字段、状态映射、错误包装（不含 secret）

## 3. 注册与验证

- [x] 3.1 注册 tencent/aws 到 `defaultProviderRegistry()`；更新云账号前端 provider 提示文案
- [x] 3.2 运行 `go test ./...`、`make fmt vet test`、`make web`、`make e2e` 确认回归

## Workflow follow-up

- 按项目流程人工审核 proposal/spec/design/tasks 后再 apply。
- 实现合并后归档本 change，同步主 spec。
