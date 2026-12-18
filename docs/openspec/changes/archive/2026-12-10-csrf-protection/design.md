# Design

## 方案：签名双提交（signed double submit）

- GET 时若无 `omnix_csrf` cookie，生成 32 字节随机数的 hex 作为种子下发（HttpOnly、SameSite=Lax、Path=/）。
- 令牌 = `HMAC-SHA256(OMNIX_SECRET, "csrf:" + 种子)` 的 hex。
- 页面通过 `{{.CSRF}}` 渲染隐藏字段 `csrf_token`。
- 校验时用 `subtle.ConstantTimeCompare` 比较表单值与按 cookie 重算的令牌。

## 为什么不用其它方案

- 纯双提交（cookie 值原样回填）在子域可控场景下可被覆盖，加签名后即使攻击者能写 cookie 也无法算出令牌。
- 服务端存储会话令牌需要新表与清理逻辑，当前规模不值得。
- 不引入第三方库：标准库 `crypto/hmac`、`crypto/rand` 足够。

## 落点

- `session.go`：cookie 名、种子生成、令牌推导、校验中间件。
- `handlers.go`：渲染时把令牌注入模板数据；中间件包在 `authGuard` 外层，登录页同样受保护。
- 模板：每个 POST 表单加一行隐藏字段。
- 令牌通过请求 context 传递到 `render`，避免 22 处调用点各自取 cookie。

## 取舍

- 登录后不轮换令牌：种子是随机且与身份独立的，伪造前提仍是跨站读取 cookie（同源策略下不可行）。轮换属于加固项，记在 tasks 的后续项里。
- cookie 未加 `Secure`：本地与内网仍走 HTTP；部署到 HTTPS 后应加上，已在 design 中标注。

## 失败响应

校验失败返回 403 与「请求校验失败，请刷新页面后重试」，不执行业务逻辑、不写日志，避免被用于探测。
