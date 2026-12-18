# Spec Delta

## MODIFIED Requirements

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
