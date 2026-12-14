# Spec Delta

## ADDED Requirements

### Requirement: 展示最近一次手动同步状态

系统 SHALL 记录并向管理员或运维展示最近一次手动 ECS 同步状态，状态 MUST 包含时间、成功或失败结果，以及摘要或错误原因。

#### Scenario: 手动同步后查看状态

- **WHEN** 管理员或运维触发一次同步并返回资源列表页
- **THEN** 页面展示该次同步的时间、结果与摘要或错误原因

#### Scenario: 尚未执行同步

- **WHEN** 进程启动后尚未执行过同步
- **THEN** 页面展示暂无同步记录，不影响资源列表正常显示

## REMOVED Requirements

### Requirement: 定时 ECS 同步

**Reason**：云资源同步改为仅由管理员显式触发，避免后台无人值守改写资源台账。

**Migration**：删除定时同步配置（`OMNIX_CLOUD_SYNC_INTERVAL_MINUTES` / `OMNIX_ALIYUN_SYNC_INTERVAL_MINUTES`），改由资源列表页“同步云资源”按钮手动执行。

### Requirement: 展示最近一次同步状态

**Reason**：同步触发仅保留手动方式，状态展示需求改为明确只反映手动同步。

**Migration**：状态字段与页面展示不变，定时同步场景不再存在。
