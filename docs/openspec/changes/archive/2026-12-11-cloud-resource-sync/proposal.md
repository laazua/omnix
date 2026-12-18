# Proposal

## Why

云账号与多厂商适配器已就绪，但同步仍是旧的 `ALIBABA_CLOUD_*` 单账号阿里云 env 路径，无法纳管多账号/腾讯云/AWS，也不把资源关联到 `cloud_account_id`。

## What Changes

- 云资源同步改为按系统内“已启用云账号”执行：遍历账号配置的区域，调用对应 provider 适配器拉取实例
- upsert 键改为 `(cloud_account_id, external_id)`；同步写入/更新云字段（name/type/provider/external_id/spec/ip/private_ip/region/status/cloud_account_id），保留本地字段（owner/department/业务/成本/到期/标签/备注等）
- 手动同步接口保持 `POST /api/sync/aliyun-ecs`（兼容）但语义升级为“同步全部已启用云账号”；前端按钮文案改为“同步云资源”
- 定时同步改为 `OMNIX_CLOUD_SYNC_INTERVAL_MINUTES`（兼容旧 `OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES`），默认 30 分钟；0 表示关闭
- 停用旧 `ALIBABA_CLOUD_*` 单账号 env 同步路径（不再读取 AK/SK/Region env）
- 不做：自动发现区域、删除云端已消失资源、同步非 ECS/EC2/CVM 资源类型、通知

## Capabilities

### New Capabilities

- `cloud-resource-sync`: 基于云账号的多厂商资源同步与调度

### Modified Capabilities

（无）

## Impact

- 修改：`internal/app/sync_aliyun.go`（重构为云账号同步）、`internal/app/db.go`（account-aware upsert）、`internal/app/run.go`、`web/src/views/Resources.vue`
- 测试：同步 upsert/汇总/接口权限用例更新为账号模型
- 兼容：旧同步接口路径保留；旧 env AK/SK 同步不再生效（按路线图要求）
