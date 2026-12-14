# Design

## Context

云同步调度入口只有 `internal/app/run.go` 的启动调用与 `internal/cloud/sync_aliyun.go` 中的 ticker 实现；手动同步 API 与页面按钮已经存在，且按 RBAC 权限码鉴权。

## Goals / Non-Goals

**Goals:**

- 彻底关闭自动同步，保留手动同步与最近一次状态展示。
- 删除不再使用的调度代码和配置解析，避免“配置了却不生效”的歧义。

**Non-Goals:**

- 不新增“同步开关”设置项，也不做按账号/按时间窗口的调度。
- 不改动手动同步接口、同步 upsert 规则或前端交互。
- 不改动到期提醒等其它后台任务。

## Decisions

- **直接删除调度器，而非保留 env 并默认关闭**：需求是改为手动同步；保留 `OMNIX_CLOUD_SYNC_INTERVAL_MINUTES` 会继续暴露一个看似可开启自动同步的入口。删除 `StartCloudSyncScheduler`、`CloudSyncInterval` 及启动调用，部署配置中的旧变量被忽略。
- **保留 `Syncer.Sync` 的 `source` 参数**：手动同步仍传 `manual`，接口与状态结构不变，减少无谓改动。
- **规格层面用 REMOVED/MODIFIED delta**：`aliyun-ecs-sync` 删除定时同步需求，`cloud-resource-sync` 明确“仅手动、MUST NOT 自动同步”。

## Risks / Trade-offs

- [依赖定时同步保持台账新鲜的部署] → 升级说明中明确旧变量失效，需改用页面按钮或外部调度调用手动接口。
- [误删与同步无关的后台任务] → 仅删除云同步调度调用，`notify.StartScheduler` 保持不变。
- [规格 Purpose 仍提到“定时同步”] → 归档时同步修正 `cloud-resource-sync` 主 spec 的 Purpose。
