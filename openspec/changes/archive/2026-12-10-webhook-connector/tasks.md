# Tasks

## 1. 配置与渲染

- [x] 1.1 扩展 Action 配置支持 `webhook`（method/url_template/headers/body_template），校验 connector、method、URL、占位符白名单；用 `go test` 覆盖合法 webhook、非法 method/URL、未知占位符、deeplink 兼容。
- [x] 1.2 实现 webhook 请求渲染（URL/headers/body 占位符替换与缺字段报错）；用 `go test` 覆盖渲染成功与缺字段失败。

## 2. 执行与审计

- [x] 2.1 实现同步 webhook 执行（超时、读取有限响应摘要、2xx 判成功）；用 `httptest` 服务端单测覆盖成功、非 2xx、请求失败。
- [x] 2.2 接入触发 handler：webhook 分支执行请求并写入 action_log（成功/失败），返回页面反馈；用 `httptest` 覆盖成功、失败、非法目标、未登录/CSRF 保护。

## 3. 集成验证与文档

- [x] 3.1 资源详情页对 webhook 操作展示与触发反馈保持一致（复用现有按钮/审计区块）；补充 Playwright 场景验证 webhook 操作触发后显示审计结果，`cd e2e && npm test` 全绿。
- [x] 3.2 更新 README 增加 webhook 配置示例与安全说明；运行 `gofmt -l .`、`go vet ./...`、`go test ./...` 通过。

## Workflow follow-up

- 归档 webhook-connector 并同步 resource-actions 主 spec。
