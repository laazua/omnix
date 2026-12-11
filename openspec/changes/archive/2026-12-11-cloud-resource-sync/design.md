# Design

## Context

见 proposal.md。现有同步是阿里云 env 单账号（`sync_aliyun.go` + `NewSyncerFromEnv` + `startAliyunSyncScheduler`），upsert 按 `(provider,external_id)`。现在已有 `cloud_account` 表、`cloud_account_id` 字段、provider registry（aliyun/tencent/aws）。

## Goals / Non-Goals

**Goals:** 多账号/多厂商同步；按 `(cloud_account_id,external_id)` upsert；保留本地字段；兼容手动触发路径与定时开关。

**Non-Goals:** 不删除云端消失资源；不自动发现区域；不做增量/事件驱动同步；不新增非实例资源类型。

## Decisions

1. **身份键**：`IFNULL(cloud_account_id,0)+external_id`（与 DB 唯一索引一致）。`upsertSyncedResourceForAccount(accountID, data, actor)` 设置 `cloud_account_id`。
2. **同步范围**：`listCloudAccounts()` 中 `enabled==true` 的账号；每个账号按 `normalizeRegions` 逐区域调用 `discoverAccountInstances`。
3. **字段覆盖**：仅云字段 `name,type,provider,external_id,spec,ip,private_ip,region,status,cloud_account_id`；本地字段不动；新建时默认 owner=`待分配` department=`未分配`。
4. **调度**：`OMNIX_CLOUD_SYNC_INTERVAL_MINUTES`（回退 `OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES`，默认 30，0 关闭）。旧 env AK/SK 不再读取。
5. **接口兼容**：保留 `POST /api/sync/aliyun-ecs` 路径与 handler 名称，内部调用新 Syncer。前端文案改为“同步云资源”。
6. **错误**：单区域/单实例失败计入失败与错误列表（截断展示），不阻断其他项；整体返回汇总。

## Risks / Trade-offs

- [旧 env 同步失效] → 路线图明确要求；发布时需先配置云账号。
- [云端消失资源不自动回收] → 避免误删；后续可加对账标记。
- [provider 展示名映射] → 代码内固定映射（aliyun/阿里云等）。
