# cloud-resource-sync Specification

## Purpose

基于系统内已配置的云账号，对阿里云/腾讯云/AWS 等多厂商资源执行手动同步，将实例归一化后写入资源台账，并保持本地维护字段不被覆盖。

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
- **THEN** 手动同步跳过该账号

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

### Requirement: 沙盒模式复用同步语义

系统 SHALL 在沙盒模式下复用现有手动同步语义，包括权限校验、指定账号同步、停用账号跳过和最近同步状态展示。

#### Scenario: 沙盒模式下全量同步

- **WHEN** 用户在沙盒模式下触发未指定账号的手动同步
- **THEN** 系统同步所有启用云账号的 mock 实例并返回汇总

#### Scenario: 沙盒模式下停用账号跳过

- **WHEN** 沙盒模式中某云账号被停用
- **THEN** 手动全量同步跳过该账号，指定该账号同步时返回可理解错误

### Requirement: endpoint 云账号同步

系统 SHALL 在云账号配置 endpoint 时，通过 endpoint 拉取实例数据；未配置 endpoint 时保持原真实 provider 行为。

#### Scenario: 通过沙盒 endpoint 同步

- **WHEN** 用户同步配置了 endpoint 的云账号
- **THEN** 系统从 endpoint 拉取该 provider/region 的实例并按现有 upsert 规则写入资源台账

#### Scenario: 未配置 endpoint 保持真实同步

- **WHEN** 用户同步未配置 endpoint 的云账号
- **THEN** 系统按原有真实云 provider 执行同步
