# Tasks

## 1. 后端去模板化

- [ ] 1.1 移除 `internal/app/handlers.go` 中模板解析/渲染与 `/static/` 挂载（`pages`、`parseTemplates`、模板回退），保留 SPA 入口、`/api/*`、导入导出、action-callback 契约；验证 `go test ./...` 中与该改动相关的用例可编译定位到新行为。
- [ ] 1.2 清理不再需要的旧 SSR 页面处理器/路由与死代码，确保浏览器页面请求由 SPA 兜底；验证 `go vet ./...` 通过。

## 2. 测试与资源清理

- [ ] 2.1 更新 Go 测试中依赖旧 HTML 模板响应的断言为 JSON/API 或 SPA 行为断言（覆盖登录、资源、工单、用户、导入导出等现有语义）；验证 `go test ./...` 通过。
- [ ] 2.2 删除 `templates/`、`static/` 目录，并更新 `e2e/start-server.sh`（及必要文档）不再复制/引用它们；验证 `web` 构建与 `e2e` 启动脚本可用。

## 3. 集成验证

- [ ] 3.1 运行 `gofmt -l .`、`go vet ./...`、`go test ./...`、`cd web && npm run build`、`cd e2e && npm test`，确认前后端分离收口后功能与测试通过。

## Workflow follow-up

- 人工审核方案后再进入实现（`/openspec-apply-change`）。
- 实现完成后归档（`/openspec-archive-change`）并按流程合并/清理分支。
