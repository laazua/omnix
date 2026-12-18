# Design

## Context

`Syncer.Sync(source)` 当前拉取所有云账号并跳过停用账号。HTTP handler `apiSyncAliyun` 不读取请求体参数。前端 `api.syncAliyun()` 无参数，资源页“同步云资源”按钮直接触发。

## Goals / Non-Goals

**Goals:**

- 支持按 `cloud_account_id` 同步单个账号。
- 未指定时保持全量同步兼容。
- 前端提供选择入口，但不强依赖云账号管理权限。

**Non-Goals:**

- 不支持多选账号批量同步（一次选一个或全部）。
- 不新增同步任务队列/异步状态。
- 不修改 upsert、字段映射和权限码。

## Decisions

- **API 参数用可选 `cloud_account_id`（number）**：`0/缺省` 表示全部启用账号；正整数表示指定账号。保持 JSON body 兼容，空 body 仍可用。
- **Syncer 新增 `SyncAccount(source, cloudAccountID)` 或让 `Sync` 接受可选参数**：为减少调用面，新增 `SyncAccount` 并让 handler 调用；内部复用同一锁与状态记录。指定账号时若不存在/停用，返回错误且记录失败状态。
- **前端用同步弹窗**：与导入弹窗一致，避免在菜单里塞复杂表单。弹窗内下拉：`全部启用账号` + 账号列表（名称+provider）。账号列表仅在 `auth.can('resource.cloud_accounts')` 时加载。
- **无账号列表权限时退化**：不请求 `/api/cloud-accounts`，弹窗只显示“将同步全部启用账号”并允许确认；保证 `resource.manage` 用户可用。

## Risks / Trade-offs

- [指定账号不存在/停用] → 明确返回 400，避免静默“同步 0 条”。
- [最近同步状态是全局一条] → 保持现状；消息中已包含汇总，本次不拆分按账号状态。
- [前端无 cloud_accounts 权限看不到账号名] → 仍可全量同步；如需指定账号需同时具备账号查看权限（由现有权限体系决定）。
