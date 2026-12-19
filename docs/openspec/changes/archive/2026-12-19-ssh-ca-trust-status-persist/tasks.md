# Tasks

## 1. 后端存储与接口

- [x] 1.1 在 `internal/store` 增加 SSH CA 信任状态表迁移与按 resource_id 的 upsert/list 查询，补充 store 测试。
- [x] 1.2 在 `internal/httpapi/release_ssh_ca.go` 执行信任配置时写入状态，并新增 `GET /api/release/ssh-ca-trust/status` 查询接口（`system.credentials`），补充 API 测试。

## 2. 前端回显

- [x] 2.1 在 `web/src/api/client.ts` 与 `web/src/views/ReleaseAuth.vue` 加载并展示持久化状态；执行后刷新/合并状态，保持现有配置流程不变。

## 3. 验证

- [x] 3.1 运行 `make fmt vet test`、`cd web && npm run -s build`、`make e2e`（按门禁）；`openspec validate ssh-ca-trust-status-persist --strict` 通过。
