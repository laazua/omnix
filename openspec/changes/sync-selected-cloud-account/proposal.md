# Proposal

## Why

当前云资源同步只能一次性同步所有启用云账号，无法针对单个云账号执行同步。多账号场景下排障或补同步时会触发不必要的全量拉取，也无法确认某个账号的同步结果。

## What Changes

- 手动同步 API 支持可选 `cloud_account_id` 参数：传入时仅同步该启用账号；不传时保持现有“同步所有启用账号”行为。
- 同步返回的摘要/错误信息保持现有结构，仍记录最近一次手动同步状态。
- 资源台账页“同步云资源”改为弹窗：可选择“全部启用账号”或指定账号后再执行同步。
- 无 `resource.cloud_accounts` 读取能力时，前端仍可发起全量同步（不传账号）；有权限时展示账号下拉。
- 不改变自动同步（已移除）、同步 upsert 规则、权限码（仍为 `resource.manage`）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `cloud-resource-sync`：手动同步支持按指定云账号触发，未指定时同步全部启用账号。
- `web-frontend`：资源台账同步入口提供账号选择。

## Impact

- 后端：`internal/cloud/sync_aliyun.go`（按账号过滤）、`internal/httpapi/api.go`（读取参数）、`internal/httpapi/sync_aliyun_test.go`/相关测试。
- 前端：`web/src/views/Resources.vue`、`web/src/api/client.ts`。
- API：`POST /api/sync/aliyun-ecs` 请求体新增可选 `cloud_account_id`。
- 数据库/权限模型：无变更。
