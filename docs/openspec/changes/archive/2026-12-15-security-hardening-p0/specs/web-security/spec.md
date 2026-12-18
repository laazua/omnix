# Spec Delta

## MODIFIED Requirements

### Requirement: 写请求来源校验

系统 SHALL 对所有非安全方法（POST、PUT、PATCH、DELETE）校验 CSRF 令牌，令牌 MUST 与访客 cookie 及服务端密钥绑定；校验失败时 MUST 拒绝请求且不执行任何业务逻辑。登录等会话建立请求 MUST 与其他写请求一样接受同等 CSRF 校验，不得因路径豁免而跳过。

#### Scenario: 缺少令牌的写请求

- **WHEN** 客户端在未携带 `csrf_token` 字段的情况下 POST 到任意写接口
- **THEN** 系统返回 403，且不创建、不修改任何数据

#### Scenario: 令牌不匹配

- **WHEN** 客户端提交的 `csrf_token` 与按其 cookie 推导出的令牌不一致
- **THEN** 系统返回 403，且不执行审批、删除、导入等操作

#### Scenario: 正常表单提交

- **WHEN** 用户通过本站页面提交表单，隐藏字段携带有效令牌
- **THEN** 请求正常处理，行为与未引入校验前一致

#### Scenario: 令牌按访客独立

- **WHEN** 两个不同浏览器会话分别访问任一页面
- **THEN** 各自获得不同令牌，一方令牌不能用于另一方的会话提交

#### Scenario: 只读请求不受影响

- **WHEN** 客户端发送 GET 或 HEAD 请求
- **THEN** 系统不要求令牌，页面与导出功能照常工作

#### Scenario: 登录请求缺少令牌

- **WHEN** 客户端在未携带有效 CSRF 令牌的情况下 POST `/api/login`
- **THEN** 系统返回 403，且不建立会话

## ADDED Requirements

### Requirement: 会话密钥显式配置

系统 SHALL 要求会话签名密钥由部署者显式提供；当密钥缺失或为已知不安全默认值时，系统 MUST 拒绝启动或拒绝签发会话。

#### Scenario: 使用默认密钥启动

- **WHEN** 服务在未提供安全会话密钥（或仍为已知默认值）的配置下启动
- **THEN** 系统拒绝启动并给出明确错误，而不是使用默认密钥签发会话

#### Scenario: 提供显式密钥启动

- **WHEN** 服务在提供了非默认会话密钥的配置下启动
- **THEN** 系统正常启动并使用该密钥签发与校验会话
