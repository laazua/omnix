# Proposal

## Why

阿里云 ECS 同步已支持手动与定时，但同步结果只在手动触发时以 flash 显示一次，定时同步的成功/失败仅写日志。运维无法在页面确认“最近一次是否同步、何时同步、结果如何”，排障也缺少入口。

## What Changes

- 记录最近一次同步状态（时间、触发来源、成功/失败、摘要/错误）。
- 在资源列表页向管理员/运维展示最近同步状态；手动与定时执行都会更新该状态。
- v1 仅内存记录（进程重启后清空），不新增持久化表、不做历史列表。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `aliyun-ecs-sync`: 增加同步状态可见性要求（记录并展示最近一次同步结果）。

## Impact

- 代码：`sync_aliyun.go`（状态记录）、`handlers.go`（传递状态）、`templates/resources.html`（展示）。
- 数据：无。
- 依赖：无。

## Assumptions

- v1 展示“最近一次”状态即可，不做历史记录。
- 状态为进程内内存态，重启后显示为“暂无同步记录”。
