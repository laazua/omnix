# resource-actions Specification

## Purpose

为资源提供可配置的外部操作入口，通过深链把用户带到对应云控制台页面，并记录操作审计，使 Omnix 成为统一运维入口而不直接执行云 API。

## Requirements

### Requirement: 按资源展示可用操作

系统 SHALL 根据资源的类型与云厂商展示匹配的操作入口；每个操作 MUST 有名称，并声明其适用的资源类型与连接器类型。

#### Scenario: 资源存在匹配操作

- **WHEN** 用户查看一条资源详情，且该资源的类型与 provider 命中已配置的操作
- **THEN** 页面展示该操作入口，入口名称与配置一致

#### Scenario: 资源无匹配操作

- **WHEN** 用户查看一条资源详情，但没有任何操作同时匹配其类型与 provider
- **THEN** 页面不展示可触发的操作入口，且不产生错误

### Requirement: 深链跳转

系统 SHALL 在用户触发 deep-link 操作时，根据资源字段生成目标 URL 并跳转；目标 URL MUST 仅允许 `http` 或 `https` 协议，且 MUST 通过安全地址校验，拒绝本地、环回、内网、链路本地或元数据等非预期目标。

#### Scenario: 成功跳转

- **WHEN** 已登录用户触发一个模板完整且资源字段齐全的 deep-link 操作
- **THEN** 系统将用户重定向到生成的目标 URL

#### Scenario: 资源缺少模板所需字段

- **WHEN** 用户触发的操作模板引用了资源上为空的字段（如 external_id）
- **THEN** 系统拒绝跳转并提示缺少的字段，不打开外部页面

#### Scenario: 非法跳转目标

- **WHEN** 模板生成的目标 URL 不是 http/https 协议，或目标地址属于本地/内网/元数据等非预期范围
- **THEN** 系统拒绝跳转并返回错误提示，不执行重定向

### Requirement: 操作审计

系统 SHALL 在用户触发操作时记录审计日志，日志 MUST 包含操作人、时间、资源标识、操作名称、连接器类型与目标地址或失败原因。

#### Scenario: 成功触发记录日志

- **WHEN** 用户成功触发一个操作
- **THEN** 系统写入一条审计记录，包含操作人、资源、操作名称与目标地址或执行结果摘要

#### Scenario: 被拒绝的触发也可追溯

- **WHEN** 用户触发操作但因字段缺失、目标非法或执行失败而未成功完成
- **THEN** 系统写入一条包含失败原因的审计记录

### Requirement: 操作触发权限

系统 SHALL 仅允许已登录用户触发资源操作；未登录用户 MUST 被引导登录，且操作触发请求 MUST 通过现有请求来源校验。

#### Scenario: 未登录触发

- **WHEN** 未登录用户请求触发资源操作
- **THEN** 系统将其重定向到登录页，不生成跳转也不写入操作审计

#### Scenario: 已登录用户触发

- **WHEN** 已登录用户在资源详情页触发一个可用操作
- **THEN** 系统按操作规则处理该请求

### Requirement: 资源详情展示操作审计

系统 SHALL 在资源详情页展示该资源的操作审计记录，记录 MUST 包含时间、操作人、操作名称、状态，以及目标地址或失败原因。

#### Scenario: 存在操作审计记录

- **WHEN** 用户查看一条已有操作审计的资源详情
- **THEN** 页面展示操作审计列表，包含时间、操作人、操作名称、状态和目标或失败原因

#### Scenario: 无操作审计记录

- **WHEN** 用户查看一条没有操作审计的资源详情
- **THEN** 页面展示空状态提示，不影响资源详情其他内容

### Requirement: Webhook 触发

系统 SHALL 支持 `webhook` 连接器，在用户触发时向配置的 http/https 目标发送请求，并将执行结果反馈给用户。目标 URL MUST 通过安全地址校验并在执行前再次校验；服务端请求 MUST NOT 访问本地/环回/内网/链路本地/元数据地址，且 MUST NOT 跟随重定向。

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

- **WHEN** webhook 操作的目标 URL 不是 http/https、缺少必要配置，或目标地址属于本地/内网/元数据等非预期范围
- **THEN** 系统拒绝执行并提示错误，不发送请求

#### Scenario: webhook 重定向被阻止

- **WHEN** webhook 目标返回重定向响应
- **THEN** 系统不跟随重定向，并按失败结果记录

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
