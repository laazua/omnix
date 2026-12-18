# Spec Delta

## ADDED Requirements

### Requirement: 手动同步触发与状态

系统 SHALL 提供手动同步入口，仅允许具备 `resource.manage` 权限码的用户显式触发，并记录最近一次同步状态。系统 MUST NOT 自动执行云资源同步。

#### Scenario: 手动同步

- **WHEN** 具备 `resource.manage` 权限的用户触发同步
- **THEN** 系统执行一次全量云账号同步并返回汇总（总数/新增/更新/失败）

#### Scenario: 无权限用户禁止同步

- **WHEN** 不具备 `resource.manage` 权限的用户触发同步
- **THEN** 系统拒绝并返回权限不足

#### Scenario: 不自动同步

- **WHEN** 服务启动并持续运行
- **THEN** 系统不按任何时间间隔自动执行云资源同步

## MODIFIED Requirements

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
- **THEN** 手动同步跳过该账号

## REMOVED Requirements

### Requirement: 同步触发与状态

**Reason**：移除定时同步，触发方式改为仅手动，鉴权改为 RBAC 权限码。

**Migration**：删除同步间隔环境变量；使用具备 `resource.manage` 权限的账号在资源列表页手动触发同步。
