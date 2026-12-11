# Tasks

## 1. 同步核心

- [x] 1.1 重构 upsert 为按 `(cloud_account_id, external_id)` 写入，保留本地字段并设置 cloud_account_id
- [x] 1.2 重构 Syncer：遍历启用云账号+区域，通过 provider registry 拉取并汇总结果；移除 `ALIBABA_CLOUD_*` env 同步路径

## 2. 接口与调度

- [x] 2.1 保持 `/api/sync/aliyun-ecs` 兼容入口，语义改为同步全部启用云账号
- [x] 2.2 定时调度改为 `OMNIX_CLOUD_SYNC_INTERVAL_MINUTES`（兼容旧变量，0 关闭）；前端按钮文案改为“同步云资源”

## 3. 测试与验证

- [x] 3.1 更新同步单测（账号模型、upsert 保留本地字段、汇总、权限）
- [x] 3.2 运行 `make fmt vet test web e2e` 通过

## Workflow follow-up

- 按项目流程人工审核 proposal/spec/design/tasks 后再 apply。
- 实现合并后归档本 change，同步主 spec。
