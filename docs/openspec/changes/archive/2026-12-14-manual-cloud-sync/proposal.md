# Proposal

## Why

当前云资源同步会在进程启动后按间隔在后台自动执行，无人值守时批量改写资源台账，出问题时难以定位触发来源，也不符合“由管理员显式决定何时同步”的运维习惯。改为仅手动同步，让每次台账变更都有明确的操作人触发点。

## What Changes

- 移除进程启动时的云资源定时同步调度器，不再读取同步间隔环境变量。
- 保留现有手动同步接口与资源列表页“同步云资源”按钮，行为不变。
- 保留最近一次同步状态展示，仅由手动同步更新。
- **BREAKING**：`OMNIX_CLOUD_SYNC_INTERVAL_MINUTES`、`OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES` 不再生效；配置了也不会自动同步。
- 同步规格中删除定时同步需求与场景，手动同步权限对齐现有 `resource.manage` 权限码。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `cloud-resource-sync`：同步触发方式改为仅手动，移除按间隔自动同步要求；手动同步权限改为 `resource.manage` 权限码。
- `aliyun-ecs-sync`：移除“定时 ECS 同步”需求，并从同步状态需求中删除定时同步场景。

## Impact

- 代码：`internal/app/run.go`（移除调度器启动）、`internal/cloud/sync_aliyun.go`（删除调度与间隔解析）。
- 配置：两个同步间隔环境变量失效，需在部署文档/环境配置中清理。
- API/数据库/前端：无接口或数据结构变更；手动同步入口与状态展示继续可用。
