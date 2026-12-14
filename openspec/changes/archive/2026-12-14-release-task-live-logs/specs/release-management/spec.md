# Spec Delta

## ADDED Requirements

### Requirement: 发布任务实时状态与日志

系统 SHALL 在发布任务执行期间更新运行状态并持续追加日志，使用户可在执行中查看进度。

#### Scenario: 执行中显示运行状态

- **WHEN** 用户触发发布任务执行
- **THEN** 任务状态进入 `running`，前端可在任务列表/详情中看到运行中状态

#### Scenario: 执行中查看实时日志

- **WHEN** 用户查看正在执行的发布任务
- **THEN** 系统返回已产生的日志内容，前端可轮询刷新并看到新增输出

#### Scenario: 执行完成更新最终状态

- **WHEN** 发布任务执行结束
- **THEN** 系统记录最终状态（success/failed）与完整日志

### Requirement: 发布任务运行记录保留

系统 SHALL 为每次发布任务执行保存运行记录，并按配置保留最近 N 次。

#### Scenario: 保存运行记录

- **WHEN** 发布任务被执行
- **THEN** 系统创建一条运行记录，包含状态、开始/结束时间和日志

#### Scenario: 保留最近 N 次

- **WHEN** 某任务的运行记录超过 `OMNIX_RELEASE_KEEP_RUNS`（默认 10）
- **THEN** 系统仅保留最近 N 次记录，删除更早记录

#### Scenario: 查看历史运行记录

- **WHEN** 用户查看发布任务详情
- **THEN** 系统展示最近 N 次运行记录并可查看某次记录日志
