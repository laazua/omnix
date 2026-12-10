# Spec Delta

## MODIFIED Requirements

### Requirement: 按资源展示可用操作

系统 SHALL 根据资源的类型与云厂商展示匹配的操作入口；每个操作 MUST 有名称，并声明其适用的资源类型与连接器类型。

#### Scenario: 资源存在匹配操作

- **WHEN** 用户查看一条资源详情，且该资源的类型与 provider 命中已配置的操作
- **THEN** 页面展示该操作入口，入口名称与配置一致

#### Scenario: 资源无匹配操作

- **WHEN** 用户查看一条资源详情，但没有任何操作同时匹配其类型与 provider
- **THEN** 页面不展示可触发的操作入口，且不产生错误

### Requirement: 操作审计

系统 SHALL 在用户触发操作时记录审计日志，日志 MUST 包含操作人、时间、资源标识、操作名称、连接器类型与目标地址或失败原因。

#### Scenario: 成功触发记录日志

- **WHEN** 用户成功触发一个操作
- **THEN** 系统写入一条审计记录，包含操作人、资源、操作名称与目标地址或执行结果摘要

#### Scenario: 被拒绝的触发也可追溯

- **WHEN** 用户触发操作但因字段缺失、目标非法或执行失败而未成功完成
- **THEN** 系统写入一条包含失败原因的审计记录

## ADDED Requirements

### Requirement: Webhook 触发

系统 SHALL 支持 `webhook` 连接器，在用户触发时向配置的 http/https 目标发送请求，并将执行结果反馈给用户。

#### Scenario: webhook 执行成功

- **WHEN** 已登录用户触发一个配置完整的 webhook 操作且目标服务返回 2xx 响应
- **THEN** 系统记录成功审计并向用户展示成功结果

#### Scenario: webhook 执行失败

- **WHEN** 已登录用户触发 webhook 操作但目标服务返回非 2xx 响应或请求失败
- **THEN** 系统记录失败审计并向用户展示失败原因，不声称操作成功

#### Scenario: webhook 目标非法

- **WHEN** webhook 操作的目标 URL 不是 http/https 或缺少必要配置
- **THEN** 系统拒绝执行并提示错误，不发送请求
