# Spec Delta

## MODIFIED Requirements

### Requirement: Webhook 触发

系统 SHALL 支持 `webhook` 连接器，在用户触发时向配置的 http/https 目标发送请求，并将执行结果反馈给用户。

#### Scenario: webhook 触发后异步执行

- **WHEN** 已登录用户触发一个配置完整的 webhook 操作
- **THEN** 系统创建一条 `running` 审计记录并立即向用户展示“已触发”反馈，后台完成请求后将该记录更新为 `success` 或 `failed`

#### Scenario: webhook 执行成功

- **WHEN** 后台执行 webhook 请求且目标服务返回 2xx 响应
- **THEN** 系统将对应审计记录更新为 `success` 并记录响应摘要

#### Scenario: webhook 执行失败

- **WHEN** 后台执行 webhook 请求但目标服务返回非 2xx 响应或请求失败
- **THEN** 系统将对应审计记录更新为 `failed` 并记录失败原因

#### Scenario: webhook 目标非法

- **WHEN** webhook 操作的目标 URL 不是 http/https 或缺少必要配置
- **THEN** 系统拒绝执行并提示错误，不发送请求

## ADDED Requirements

### Requirement: Webhook 回写

系统 SHALL 为 webhook 审计记录提供受 token 保护的回写接口，允许外部系统更新该次执行的最终状态与结果摘要。

#### Scenario: 合法回写

- **WHEN** 外部系统携带与审计记录匹配的 callback token 提交状态与结果摘要
- **THEN** 系统更新该条审计记录的状态与结果摘要，并记录更新时间

#### Scenario: 非法回写

- **WHEN** 回写请求缺少 token、token 不匹配或目标记录不存在
- **THEN** 系统拒绝更新并返回错误

#### Scenario: 回写后可见

- **WHEN** 审计记录被回写更新后用户查看资源详情
- **THEN** 页面展示更新后的状态与结果摘要
