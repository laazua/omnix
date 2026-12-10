# aliyun-ecs-sync Specification

## Purpose

将阿里云 ECS 实例只读同步到本地资源台账，使台账反映云上资产现状，并为后续统一运维操作提供可信数据基础。

## Requirements

### Requirement: 手动触发 ECS 同步

系统 SHALL 允许管理员或运维在页面触发一次阿里云 ECS 同步，并展示同步结果摘要。

#### Scenario: 管理员触发同步

- **WHEN** 管理员在页面点击同步且同步配置有效
- **THEN** 系统执行一次 ECS 拉取与入库，并展示新增、更新、失败等结果摘要

#### Scenario: 无权限用户触发

- **WHEN** 申请人尝试触发同步
- **THEN** 系统拒绝请求，不执行同步

### Requirement: 定时 ECS 同步

系统 SHALL 支持按配置间隔自动执行 ECS 同步；间隔为 0 时 MUST 不启动定时同步。

#### Scenario: 启用定时同步

- **WHEN** 服务启动且同步间隔配置为大于 0 的分钟数
- **THEN** 系统按该间隔周期执行同步

#### Scenario: 关闭定时同步

- **WHEN** 同步间隔配置为 0
- **THEN** 系统不自动执行同步，但手动触发仍可用（若凭证有效）

### Requirement: ECS 资源按云身份 upsert

系统 SHALL 以 `provider + external_id` 识别同一 ECS 实例；已存在时更新云侧字段，不存在时创建资源。

#### Scenario: 新实例入库

- **WHEN** 同步发现一个本地不存在的 ECS 实例
- **THEN** 系统创建 `provider=阿里云`、`type=云主机` 的资源，并写入实例 ID、名称、规格、IP、地域、状态等云侧字段

#### Scenario: 已有实例更新

- **WHEN** 同步发现一个已存在的 ECS 实例且云侧字段发生变化
- **THEN** 系统更新该资源的云侧字段，并保留 owner、department、business_system、cost_center、tags、notes 等人工字段

### Requirement: 同步失败可见且不破坏现有数据

系统 SHALL 在凭证缺失或云 API 调用失败时返回可理解错误，并 MUST NOT 清空或损坏已有资源数据。

#### Scenario: 凭证缺失

- **WHEN** 触发同步但缺少 AccessKey、Secret 或 Region 配置
- **THEN** 系统拒绝执行并提示缺少的配置

#### Scenario: 云 API 失败

- **WHEN** 阿里云 API 返回错误或请求超时
- **THEN** 系统结束本次同步并报告失败原因，已存在资源保持不变

### Requirement: 展示最近一次同步状态

系统 SHALL 记录并向管理员或运维展示最近一次 ECS 同步状态，状态 MUST 包含时间、成功或失败结果，以及摘要或错误原因。

#### Scenario: 手动同步后查看状态

- **WHEN** 管理员或运维触发一次同步并返回资源列表页
- **THEN** 页面展示该次同步的时间、结果与摘要或错误原因

#### Scenario: 定时同步后查看状态

- **WHEN** 定时同步执行完成后管理员或运维打开资源列表页
- **THEN** 页面展示最近一次定时同步的时间、结果与摘要或错误原因

#### Scenario: 尚未执行同步

- **WHEN** 进程启动后尚未执行过同步
- **THEN** 页面展示暂无同步记录，不影响资源列表正常显示
