# resource-actions Specification

## Purpose

为资源提供可配置的外部操作入口，通过深链把用户带到对应云控制台页面，并记录操作审计，使 Omnix 成为统一运维入口而不直接执行云 API。

## Requirements

### Requirement: 按资源展示可用操作

系统 SHALL 根据资源的类型与云厂商展示匹配的操作入口；每个操作 MUST 有名称，并声明其适用的资源类型与连接器类型。

#### Scenario: 资源存在匹配操作

- **WHEN** 用户查看一条资源详情，且该资源的类型与 provider 命中已配置的 deep-link 操作
- **THEN** 页面展示该操作入口，入口名称与配置一致

#### Scenario: 资源无匹配操作

- **WHEN** 用户查看一条资源详情，但没有任何操作同时匹配其类型与 provider
- **THEN** 页面不展示可触发的操作入口，且不产生错误

### Requirement: 深链跳转

系统 SHALL 在用户触发 deep-link 操作时，根据资源字段生成目标 URL 并跳转；目标 URL MUST 仅允许 `http` 或 `https` 协议。

#### Scenario: 成功跳转

- **WHEN** 已登录用户触发一个模板完整且资源字段齐全的 deep-link 操作
- **THEN** 系统将用户重定向到生成的目标 URL

#### Scenario: 资源缺少模板所需字段

- **WHEN** 用户触发的操作模板引用了资源上为空的字段（如 external_id）
- **THEN** 系统拒绝跳转并提示缺少的字段，不打开外部页面

#### Scenario: 非法跳转目标

- **WHEN** 模板生成的目标 URL 不是 http/https 协议
- **THEN** 系统拒绝跳转并返回错误提示，不执行重定向

### Requirement: 操作审计

系统 SHALL 在用户触发操作时记录审计日志，日志 MUST 包含操作人、时间、资源标识、操作名称、连接器类型与目标 URL（或失败原因）。

#### Scenario: 成功触发记录日志

- **WHEN** 用户成功触发一个 deep-link 操作
- **THEN** 系统写入一条审计记录，包含操作人、资源、操作名称与目标 URL

#### Scenario: 被拒绝的触发也可追溯

- **WHEN** 用户触发操作但因字段缺失或目标非法被拒绝
- **THEN** 系统写入一条包含失败原因的审计记录

### Requirement: 操作触发权限

系统 SHALL 仅允许已登录用户触发资源操作；未登录用户 MUST 被引导登录，且操作触发请求 MUST 通过现有请求来源校验。

#### Scenario: 未登录触发

- **WHEN** 未登录用户请求触发资源操作
- **THEN** 系统将其重定向到登录页，不生成跳转也不写入操作审计

#### Scenario: 已登录用户触发

- **WHEN** 已登录用户在资源详情页触发一个可用操作
- **THEN** 系统按操作规则处理该请求
