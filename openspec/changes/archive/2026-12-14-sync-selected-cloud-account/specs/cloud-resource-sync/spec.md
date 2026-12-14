# Spec Delta

## ADDED Requirements

### Requirement: 手动同步支持选择云账号

系统 SHALL 提供手动同步入口，仅允许具备 `resource.manage` 权限码的用户显式触发，并记录最近一次同步状态。系统 MUST NOT 自动执行云资源同步。手动同步 MAY 指定单个云账号；指定时仅同步该账号，未指定时同步所有启用云账号。

#### Scenario: 手动同步全部启用账号

- **WHEN** 具备 `resource.manage` 权限的用户触发同步且未指定云账号
- **THEN** 系统执行一次全量云账号同步并返回汇总（总数/新增/更新/失败）

#### Scenario: 手动同步指定云账号

- **WHEN** 具备 `resource.manage` 权限的用户触发同步并指定一个云账号
- **THEN** 系统仅同步该云账号下的资源并返回汇总（总数/新增/更新/失败）

#### Scenario: 指定不存在或停用账号

- **WHEN** 用户指定的云账号不存在或已停用
- **THEN** 系统拒绝同步并返回可理解错误

#### Scenario: 无权限用户禁止同步

- **WHEN** 不具备 `resource.manage` 权限的用户触发同步
- **THEN** 系统拒绝并返回权限不足

#### Scenario: 不自动同步

- **WHEN** 服务启动并持续运行
- **THEN** 系统不按任何时间间隔自动执行云资源同步

## REMOVED Requirements

### Requirement: 手动同步触发与状态

**Reason**：补充指定云账号同步能力，需求扩展为“手动同步支持选择云账号”。

**Migration**：不传 `cloud_account_id` 时保持原全量同步行为；传入账号 ID 时仅同步该账号。
