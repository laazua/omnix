# Design

## Context

见 `proposal.md`。当前为 Go 模板 SSR（`templates/` + `internal/app` handlers 直接渲染 HTML）。业务逻辑在 `internal/app`，已有 Playwright E2E（`e2e/specs.spec.js`）覆盖主要流程。

## Goals / Non-Goals

**Goals:**
- Vue3+TS+Vite 前端（`web/`）覆盖现有页面与流程。
- Go 提供 `/api/*` JSON API 与静态/SPA 托管。
- 保持现有会话/CSRF/权限/业务规则。

**Non-Goals:**
- 不引入新业务功能、不引入 JWT/复杂状态管理。
- 不重构领域逻辑（复用现有 db/action/sync 函数）。
- 不追求视觉改版（保持简洁可用）。

## Decisions

### 1) 前端工程

- 决定：`web/` 使用 Vite + Vue3 + TypeScript + Vue Router。包管理用 npm（与 e2e 一致）。
- 原因：标准、轻量、与技术栈要求一致。

### 2) 后端接口

- 决定：新增 `/api` JSON 路由：
  - `POST /api/login` `POST /api/logout` `GET /api/me`
  - 资源：`GET/POST /api/resources` `GET/PUT/DELETE /api/resources/:id` `POST /api/resources/:id/actions/:actionID` `POST /api/sync/aliyun-ecs`
  - 导入导出：`POST /api/import` `GET /api/export` `GET /api/import/template`
  - 工单：`GET/POST /api/tickets` `GET /api/tickets/:id` + approve/reject/start/fulfill/cancel
  - 用户：`GET/POST /api/users`
- 原因：一一映射现有能力，便于复用逻辑。
- 备选：直接复用现有表单路由。否决：与 SPA/JSON 不匹配。

### 3) 鉴权/CSRF

- 决定：沿用 cookie session。`/api/me` 返回当前用户与 csrf token。写请求接受 `X-CSRF-Token` 头（兼容现有表单字段）。
- 原因：最小改动、同源安全。

### 4) 静态托管与回退

- 决定：Go 处理 `/api/*` 与已有特殊路由后，对非 API 路径优先查 `web/dist` 静态文件，否则回退 `index.html`（SPA）。开发时 Vite proxy `/api` 到 Go。
- 原因：单进程部署简单。

### 5) 过渡策略

- 决定：删除模板渲染页面路由，保留业务能力；E2E 按新 SPA 适配必要选择器（保持流程语义）。旧 `templates/` 在迁移完成后移除。
- 原因：避免双套 UI 维护。

## Risks / Trade-offs

- [范围大] → 按页面分批提交（同一变更内），先 API+登录+资源，再工单/用户。
- [E2E 选择器失效] → 以流程语义为准调整选择器/文本。
- [构建链增加] → CI 增加 node 步骤；Go 侧保留无前端构建时的清晰错误。

## Migration Plan

- 新增 web 工程与 API；切换路由到 SPA；更新 CI/e2e；删除旧模板。
- 回滚：回退提交。

## Open Questions

（无，按“功能等价重写”执行）
