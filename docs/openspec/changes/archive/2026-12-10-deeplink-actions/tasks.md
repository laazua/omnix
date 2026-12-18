# Tasks

## 1. 操作配置与匹配

- [x] 1.1 定义操作/模板配置结构与加载（支持默认路径与 `OMNIX_ACTIONS`），校验必填字段、连接器类型、URL scheme 与占位符白名单；用 `go test` 覆盖合法配置、非法 scheme、未知占位符、缺字段失败。
- [x] 1.2 实现按资源 `type/provider` 的操作匹配与 URL 模板渲染（仅允许白名单资源字段，空字段报错）；用 `go test` 覆盖命中、provider 不匹配、缺 external_id 等字段的拒绝。

## 2. 审计与触发处理

- [x] 2.1 新增 `action_log` 表与写入/查询函数（含成功与失败原因）；用 `go test` 验证记录字段与按资源查询。
- [x] 2.2 新增触发路由（POST，受 CSRF/登录保护）：校验操作可用、渲染并校验 http/https 目标、写审计、302 跳转；用 `httptest` 覆盖成功跳转、缺字段拒绝、非法目标拒绝、未登录重定向/拒绝。

## 3. 页面入口与集成验证

- [x] 3.1 在资源详情页展示可用操作按钮（无匹配时不展示），并为触发表单携带 CSRF；手工或 Playwright 验证页面显示与点击跳转链路。
- [x] 3.2 补充 Playwright 场景：资源详情看到操作、触发后产生审计记录、无模板资源不显示操作；运行 `cd e2e && npm test` 全绿。
- [x] 3.3 更新 README（配置文件说明与示例）；确认 `go test ./...`、`gofmt`、`go vet` 通过。

## Workflow follow-up

- 实现完成后运行 `openspec verify deeplink-actions`（如需要）并归档变更。
- 确认主 spec `resource-actions` 生成且 `openspec validate --specs` 通过。
