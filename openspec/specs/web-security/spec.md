# web-security Specification

## Purpose

确保所有改变状态的请求都来自本站页面，而不是被第三方站点借用已登录用户的浏览器会话伪造提交，从而防止跨站请求伪造导致的未授权操作。

## Requirements

### Requirement: 写请求来源校验

系统 SHALL 对所有非安全方法（POST、PUT、PATCH、DELETE）校验 CSRF 令牌，令牌 MUST 与访客 cookie 及服务端密钥绑定；校验失败时 MUST 拒绝请求且不执行任何业务逻辑。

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
