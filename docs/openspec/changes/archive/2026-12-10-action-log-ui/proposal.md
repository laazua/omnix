# Proposal

## Why

资源操作触发后已经写入 `action_log`，但资源详情页只展示字段变更日志，运维无法在页面上确认“谁在何时点了哪个操作、跳转到哪里、是否失败”。需要把操作审计展示出来，形成闭环。

## What Changes

- 资源详情页增加“操作审计”区块，展示该资源的 action_log（时间、操作人、操作名称、状态、目标/原因）。
- 复用已有 `listActionLogs` 查询，不新增写入逻辑。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `resource-actions`: 补充“资源详情可查看操作审计记录”的可见行为要求。

## Impact

- 代码：`handlers.go` 资源详情查询并传入 action logs；`templates/resource_detail.html` 新增展示区块。
- 数据：无（复用已有 `action_log`）。
- 依赖：无。
