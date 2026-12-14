# Tasks

## 1. 移除定时同步

- [x] 1.1 删除 `internal/cloud/sync_aliyun.go` 中的 `StartCloudSyncScheduler`、`CloudSyncInterval` 及不再使用的 import；在 `internal/app/run.go` 移除调度器启动调用。验证：`go build ./...` 通过，全仓无 `StartCloudSyncScheduler`/`CloudSyncInterval`/`OMNIX_CLOUD_SYNC_INTERVAL_MINUTES`/`OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES` 代码引用。
- [x] 1.2 复核手动同步链路未受影响：资源列表页按钮 → `POST /api/sync/aliyun-ecs` → `Syncer.Sync("manual")` → 状态展示。验证：相关 httpapi/cloud 测试通过。

## 2. 验证

- [x] 2.1 运行 `make fmt vet test`，确认全仓测试通过且没有因删除调度代码产生的编译或行为回归。
- [x] 2.2 启动服务后观察日志，确认不再出现 `cloud sync scheduler enabled` 或周期性 `cloud sync:` 记录；手动触发同步仍返回汇总。验证：日志检查 + 手动同步接口返回 200。

## Workflow follow-up

- 归档时将主 spec `cloud-resource-sync` 的 Purpose 从“手动与定时同步”改为仅手动同步。
