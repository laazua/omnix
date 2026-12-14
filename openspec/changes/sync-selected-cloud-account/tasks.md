# Tasks

## 1. 后端同步支持指定账号

- [x] 1.1 在 `internal/cloud/sync_aliyun.go` 增加按 `cloudAccountID` 过滤的同步能力：`0` 表示全部启用账号；指定 ID 不存在或停用时返回错误。验证：`go test ./internal/cloud/...` 通过。
- [x] 1.2 在 `internal/httpapi/api.go` 解析 `POST /api/sync/aliyun-ecs` 的可选 `cloud_account_id`，调用同步器并保持原响应结构。验证：`go test ./internal/httpapi/...` 通过。

## 2. 前端账号选择

- [x] 2.1 在 `web/src/api/client.ts` 为 `syncAliyun` 增加可选账号参数；在 `web/src/views/Resources.vue` 将同步改为弹窗，支持选择“全部启用账号”或指定账号（有 `resource.cloud_accounts` 权限时加载账号列表）。验证：`npm -C web run build` 通过。

## 3. 验证

- [x] 3.1 新增/更新后端测试覆盖：不传账号全量同步、指定账号同步、指定不存在/停用账号报错。验证：`go test ./internal/httpapi/... ./internal/cloud/...` 通过。
- [x] 3.2 更新 e2e：同步入口打开弹窗并可确认同步；保持原有资源/权限用例通过。验证：`npm -C e2e test` 通过。
- [x] 3.3 运行 `make fmt vet test web`。

## Workflow follow-up

- 归档时同步 `cloud-resource-sync` 与 `web-frontend` 主 spec。
