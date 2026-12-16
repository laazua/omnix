# Spec Delta

## ADDED Requirements

### Requirement: 发布任务删除

系统 SHALL 允许具备 `release.tasks` 权限的用户删除非运行中的发布任务，并一并清理该任务的运行记录。

#### Scenario: 删除空闲任务

- **WHEN** 具备 `release.tasks` 权限的用户删除一个非运行中的发布任务
- **THEN** 系统删除该任务及其运行记录，任务列表不再显示该任务

#### Scenario: 拒绝删除运行中任务

- **WHEN** 用户尝试删除状态为运行中的发布任务
- **THEN** 系统拒绝删除并返回可理解错误
