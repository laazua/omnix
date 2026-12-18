# Proposal

## Why

仓库已公开，所有写操作（登录、资源增删改、CSV 导入、建用户、工单审批/处理/取消）都是普通表单 POST，没有任何请求来源校验。浏览器只要持有有效会话 Cookie，第三方站点就能诱导用户提交这些请求，即跨站请求伪造（CSRF）。当前没有防护，公网部署即存在被伪造审批、伪造删资源的风险。

## What Changes

- 为每个访客下发随机 CSRF cookie，表单携带由服务端密钥签名的令牌。
- 所有非安全方法（POST/PUT/PATCH/DELETE）在进入业务逻辑前校验令牌，不匹配直接 403。
- 登录页与全部业务表单加入隐藏令牌字段。
- 补充 Go 集成测试：缺令牌、错令牌被拒；既有正常流程仍通过。

## Capabilities

### New Capabilities

- `web-security`：跨站请求伪造防护。

### Modified Capabilities

无。资源与工单的行为契约不变，只增加准入校验。

## Impact

- 新增一个 cookie（`omnix_csrf`），会话 cookie 语义与登录状态不变。
- 不改变数据库、路由路径与页面结构（仅表单内多一个隐藏字段）。
- 不使用 JS 的客户端（如脚本直连 POST）必须带令牌，等价于一次 GET 取令牌。
