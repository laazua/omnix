# Proposal

## Why

前端已切换为 Vue3+TypeScript SPA（`web/` + `/api/*`），但后端仍保留旧 Go HTML 模板渲染与 `static/`/`templates/` 目录作为回退路径，启动与测试也依赖模板加载，导致前后端未完全分离且存在重复维护面。

## What Changes

- 移除 Go 侧旧页面模板渲染回退（`parseTemplates`/`pages`/模板 HTML 响应路径），浏览器页面统一由 `web/dist` SPA 承载。
- 移除 `/static/` 旧静态资源挂载与 `templates/`、`static/` 目录。
- 更新 `e2e/start-server.sh`、相关测试与文档，使其不再依赖 `templates/`/`static/`。
- 保留现有业务路由的 JSON API、鉴权/CSRF、action-callback 与现有 E2E 行为语义。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

<!-- None. No spec-level behavior changes; this is cleanup of legacy SSR fallback after SPA migration. -->

## Impact

- 后端：`internal/app/handlers.go`（移除模板渲染/静态挂载）、可能涉及测试初始化路径。
- 测试/E2E：`internal/app/*_test.go`、`e2e/start-server.sh`、必要时 `e2e/specs.spec.js`（仅在选择器/行为不变前提下适配）。
- 资源/构建：删除 `templates/`、`static/`；确认 `web/dist` 构建与 CI/E2E 流程仍通过。
- 无新增外部依赖；无 API/数据模型变更。
