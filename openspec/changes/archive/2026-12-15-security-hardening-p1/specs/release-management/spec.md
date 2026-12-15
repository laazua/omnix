# Spec Delta

## MODIFIED Requirements

### Requirement: 发布任务运行记录保留

系统 SHALL 为每次发布任务执行保存运行记录，并按配置保留最近 N 次。读取或应用保留策略时，系统 MUST NOT 关闭或破坏全局数据库连接，且 MUST NOT 影响后续发布任务与其他接口的数据库操作。

#### Scenario: 保存运行记录

- **WHEN** 发布任务被执行
- **THEN** 系统创建一条运行记录，包含状态、开始/结束时间和日志

#### Scenario: 保留最近 N 次

- **WHEN** 某任务的运行记录超过 `OMNIX_RELEASE_KEEP_RUNS`（默认 10）
- **THEN** 系统仅保留最近 N 次记录，删除更早记录

#### Scenario: 查看历史运行记录

- **WHEN** 用户查看发布任务详情
- **THEN** 系统展示最近 N 次运行记录并可查看某次记录日志

#### Scenario: 保留策略不影响后续操作

- **WHEN** 系统在执行发布任务后读取或清理运行记录保留数量
- **THEN** 后续的发布任务查询、创建与状态更新仍可正常访问数据库
