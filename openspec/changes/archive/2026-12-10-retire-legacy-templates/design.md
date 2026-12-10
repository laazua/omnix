# Design

## Context

见 `proposal.md` 的 Why。当前 `internal/app/handlers.go` 在启动时解析 `templates/*`，页面处理器通过 `render()` 输出 HTML；`render()` 虽已在浏览器请求时优先返回 `web/dist/index.html`，但仍保留模板回退并依赖 `templates/`/`static/`。`e2e/start-server.sh` 也会复制这两个目录。

## Goals / Non-Goals

**Goals:**
- 删除 `templates/`、`static/` 目录及 Go 侧模板渲染依赖。
- 前端页面统一由 Vue SPA（`web/dist`）承载，后端保留 JSON API/文件导入导出/动作回调。
- Go 测试与 E2E 在不依赖旧模板的前提下通过。

**Non-Goals:**
- 不改变业务规则、权限、数据模型与 API 语义。
- 不重做前端 UI/交互（功能等价）。
- 不引入新的前端/后端依赖。

## Decisions

- **移除模板渲染而非继续保留回退**：删除 `App.pages`、`parseTemplates()`、`render()` 的模板分支；页面 GET 路由不再返回服务端 HTML，统一交由 SPA catch-all（`web/dist/index.html`）处理。  
  备选：保留模板回退。放弃原因：与“完全前后端分离/可删除模板目录”目标冲突，且持续增加维护面。

- **旧 HTML 表单 POST 路由按需收敛**：SPA 已使用 `/api/*`。对仅供旧模板使用且无外部契约的页面 POST 路由，优先移除或改为不依赖模板；`/export`、`/import`、`/import/template`、`/action-callbacks/{id}` 等非 SPA 契约保持。  
  备选：全部保留旧 POST 路由。放弃原因：保留死路径增加理解成本；是否保留以现有测试/调用为准。

- **测试迁移到 API/行为断言**：依赖 HTML 的 Go 测试改为调用 `/api/*` 或检查 SPA/JSON 行为；保留业务语义断言。E2E 已是浏览器行为测试，主要调整启动脚本不再复制模板/静态目录。  
  备选：保留 HTML 测试。放弃原因：与删除模板目标冲突。

## Risks / Trade-offs

- [旧路由/测试依赖 SSR] → 先盘点 handlers/tests 对 `render()` 的调用，逐个迁移到 SPA/API；以 `go test` + e2e 验证。
- [部署缺少 `web/dist`] → 保持明确的 SPA 入口处理（缺失时返回清晰错误/404），CI 继续构建 web。
- [误删仍被使用的导入导出端点] → 保留 `/import` `/export` `/import/template` 契约并用测试覆盖。

## Migration Plan

1. 新分支实现：去模板依赖 -> 调整路由/测试 -> 删除 `templates/` `static/` -> 更新脚本/文档。
2. 验证：`gofmt`、`go vet`、`go test`、`web build`、`e2e`。
3. 回滚：回退该变更提交即可恢复模板回退路径。
