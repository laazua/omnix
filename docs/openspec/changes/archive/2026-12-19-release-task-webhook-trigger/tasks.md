# Tasks

## 1. 数据模型与存储

- [x] 1.1 在 `internal/domain`/`internal/store` 为 `release_task` 增加 webhook token（加密存储）与启用状态字段，新增迁移并为存量任务补齐 token/默认启用；补充 store 测试覆盖迁移/补齐与字段读写，`go test ./internal/store -run ReleaseTaskWebhook -count=1` 通过。
- [x] 1.2 实现 token 生成/解密取回/按 token 查任务/轮换/启停的 store 方法（常量时间匹配、旧 token 失效）；补充 store 测试覆盖轮换失效、禁用拒绝、无效 token，`go test ./internal/store -run ReleaseTaskWebhook -count=1` 通过。

## 2. Webhook 触发端点

- [x] 2.1 在 `internal/httpapi` 新增 `POST /api/release/webhooks/{token}`（免会话/CSRF）：校验 token+启用状态+可执行状态，成功则以 `webhook` 来源创建运行并异步触发，返回非敏感 JSON；不可执行返回 409，无效/禁用返回泛化 401/404。补充 httpapi 测试覆盖成功触发、409、无效 token、禁用、方法限制，`go test ./internal/httpapi -run ReleaseWebhook -count=1` 通过。
- [x] 2.2 调整 `internal/releaseexec`/store 运行记录链路支持触发来源（默认兼容手动 createdBy，webhook 标记为 `webhook`）；补充测试验证运行记录来源字段/日志标记，相关 `go test ./internal/store ./internal/httpapi -run ReleaseWebhook -count=1` 通过。

## 3. 管理接口与前端

- [x] 3.1 新增发布任务 webhook 管理 API（返回 webhook URL、重新生成、启用/禁用），复用 `release.tasks` 权限校验且不泄露敏感信息；补充 httpapi 测试覆盖权限、轮换后旧 URL 失效、启停生效，`go test ./internal/httpapi -run ReleaseTaskWebhookManage -count=1` 通过。
- [x] 3.2 在 `web/src/api` 与 `web/src/views/ReleaseTasks.vue` 展示 webhook URL（复制）与轮换/启停操作，处理 409/错误提示；运行 `cd web && npm run -s build` 通过。

## 4. 验证与收尾

- [x] 4.1 运行 `make fmt vet test`；按门禁运行 `make e2e`（必要时补充/更新 e2e）；记录实际结果。
- [x] 4.2 运行 `cd docs/openspec && openspec validate release-task-webhook-trigger --strict` 通过，并确认 delta 与实现一致。

## Workflow follow-up

- 归档 change 时同步 `release-management` delta 到主规范，并将 change 移入 `docs/openspec/changes/archive/`。
