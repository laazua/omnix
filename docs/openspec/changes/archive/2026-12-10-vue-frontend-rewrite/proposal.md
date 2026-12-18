# Proposal

## Why

当前前端是 Go 模板服务端渲染，缺少前端工程化与类型约束，不利于后续交互扩展。项目技术栈已明确为 Vue3 + TypeScript，需要将 Web 前端重写为 Vue3+TS 单页应用，并保持现有业务能力不变。

## What Changes

- 新增 `web/` 前端工程（Vue3 + TypeScript + Vite），覆盖现有页面：登录、资源列表/详情/新建编辑、导入结果、工单列表/详情/新建、用户管理。
- 后端新增 JSON API（`/api/*`）供前端调用；保留会话 Cookie 鉴权与 CSRF 机制。
- Go 服务在生产模式下托管前端构建产物（`web/dist`）并提供 SPA 回退；开发模式由 Vite 代理。
- 现有 HTML 模板路由下线，由 SPA 接管页面路由（API 与资源导出/导入/同步/动作等业务能力保持）。
- 不改变资源/工单/同步/操作审计等领域行为与数据模型。

## Capabilities

### New Capabilities

- `web-frontend`: Vue3+TypeScript 单页前端与配套 JSON API/静态托管能力。

### Modified Capabilities

（无领域行为变更；仅交付形态从模板页面改为 SPA）

## Impact

- 代码：新增 `web/`；`internal/app` 增加 API handler、静态托管、SPA fallback；调整路由。
- 构建/CI：增加 Node 构建与前端测试；CI 安装 web 依赖并构建/测试。
- 依赖：前端 npm 依赖（Vue3/Vite/TypeScript 等）。
- 风险：范围大（全页面重写）；需保持现有 E2E 行为。

## Assumptions

- v1 保持同源部署与现有 Cookie Session 认证，不引入 JWT。
- v1 以现有功能等价为目标，不新增业务功能。
- v1 先保证现有 Playwright E2E 通过（必要时仅做选择器级适配，不改业务断言语义）。
