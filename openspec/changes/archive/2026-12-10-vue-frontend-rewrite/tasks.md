# Tasks

## 1. 后端 JSON API

- [ ] 1.1 新增 `/api` 鉴权/会话接口（login/logout/me，含 CSRF token）并支持 `X-CSRF-Token`；用 `go test` 覆盖登录、未登录、CSRF。
- [ ] 1.2 新增资源/导入导出/同步/动作 JSON API（复用现有业务逻辑）；用 `go test` 覆盖关键成功/失败路径。
- [ ] 1.3 新增工单/用户 JSON API；用 `go test` 覆盖关键权限与状态流转。

## 2. Vue3+TS 前端

- [ ] 2.1 初始化 `web/`（Vite+Vue3+TS+Router）与 API 客户端/鉴权守卫；`npm run build` 通过。
- [ ] 2.2 实现登录、资源列表/详情/新建编辑/导入导出/同步/操作触发页面；前端类型检查通过。
- [ ] 2.3 实现工单列表/详情/新建/审批处理与用户管理页面；前端类型检查通过。

## 3. 集成与切换

- [ ] 3.1 Go 托管 `web/dist` 与 SPA fallback，移除旧模板渲染路由；更新 e2e 启动/断言以匹配 SPA（流程语义不变）；`cd e2e && npm test` 通过。
- [ ] 3.2 更新 CI/README（web 构建测试）；运行 `gofmt -l .`、`go vet ./...`、`go test ./...`、`go test -race ./...`（可用时）与 web 构建通过。

## Workflow follow-up

- 人工审核方案，确认后再往后走。
- 归档 vue-frontend-rewrite 并同步 web-frontend 主 spec。
