# cloud-resource-sync Specification

## Purpose

基于系统内已配置的云账号，对阿里云/腾讯云/AWS 等多厂商资源执行手动与定时同步，将实例归一化后写入资源台账，并保持本地维护字段不被覆盖。

## Requirements

### Requirement: 基于云账号的资源同步

系统 SHALL 对所有已启用的云账号执行资源发现，并将发现的实例 upsert 到资源台账。同步身份键 MUST 为 `(cloud_account_id, external_id)`；同步 MUST 仅覆盖云侧字段，不得覆盖本地维护字段。

#### Scenario: 多账号多区域同步

- **WHEN** 系统存在多个已启用云账号且账号配置了多个区域
- **THEN** 系统按账号×区域拉取实例并合并同步结果，单个区域失败不阻断其他区域/账号

#### Scenario: 新实例创建

- **WHEN** 同步发现一个当前账号下不存在的 external_id
- **THEN** 系统创建资源记录，写入云字段，owner/department 使用默认值（待分配/未分配），cloud_account_id 关联到该账号

#### Scenario: 已有实例更新保留本地字段

- **WHEN** 同步发现一个已存在的 `(cloud_account_id, external_id)` 且云字段有变化
- **THEN** 系统仅更新云侧字段并记录变更日志，保留 owner/department/业务系统/成本中心/到期/成本/标签/备注/回收时间等本地字段

#### Scenario: 停用账号不参与同步

- **WHEN** 云账号被停用
- **THEN** 手动/定时同步均跳过该账号

### Requirement: 同步触发与状态

系统 SHALL 提供手动同步入口并支持按间隔自动同步。手动同步接口 MUST 仅允许 admin/ops 触发。

#### Scenario: 手动同步

- **WHEN** admin 或 ops 触发同步
- **THEN** 系统执行一次全量云账号同步并返回汇总（总数/新增/更新/失败）

#### Scenario: 非 staff 禁止同步

- **WHEN** requester 触发同步
- **THEN** 系统拒绝并返回权限不足

#### Scenario: 定时同步

- **WHEN** `OMNIX_CLOUD_SYNC_INTERVAL_MINUTES`（或兼容旧变量）配置为大于 0 的分钟数
- **THEN** 系统按该间隔自动执行同步；配置为 0 时不启动定时同步
