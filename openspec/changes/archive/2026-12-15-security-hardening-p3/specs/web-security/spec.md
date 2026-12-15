# Spec Delta

## ADDED Requirements

### Requirement: 会话过期与失效

系统 SHALL 为登录会话设置有限生命周期（TTL），并在凭据或权限状态变化后使旧会话失效。会话令牌 MUST 包含可验证的签发时间与用户绑定信息；服务端校验时 MUST 拒绝过期、被篡改、用户不存在或用户状态已不匹配的会话。

#### Scenario: 过期会话被拒绝

- **WHEN** 客户端携带已超过 TTL 的会话访问受保护接口
- **THEN** 系统按未登录处理并返回 401，不执行业务操作

#### Scenario: 密码变更后旧会话失效

- **WHEN** 用户密码被修改后，旧会话再次访问受保护接口
- **THEN** 系统拒绝该旧会话并要求重新登录

#### Scenario: 用户删除或角色变更后旧会话失效

- **WHEN** 用户被删除、禁用或其角色/权限发生变更后，旧会话再次访问受保护接口
- **THEN** 系统拒绝该旧会话或按最新状态重新鉴权，不允许继续使用旧权限

### Requirement: 会话 Cookie 安全属性

系统 SHALL 为会话与 CSRF cookie 设置 `HttpOnly` 与 `SameSite=Lax`。当请求处于可信 HTTPS 上下文（直连 TLS 或来自可信代理的 HTTPS 转发）时，系统 MUST 设置 `Secure`；在非 HTTPS 本地开发上下文中 MAY 不设置 `Secure`。

#### Scenario: HTTPS 请求设置 Secure

- **WHEN** 用户通过 HTTPS（或可信代理声明的 HTTPS）登录
- **THEN** 会话 cookie 包含 `Secure` 属性

#### Scenario: 本地 HTTP 开发不阻断

- **WHEN** 用户在非 HTTPS 本地开发环境登录
- **THEN** 系统仍可建立会话，但不错误地强制 `Secure` 导致浏览器丢弃 cookie
