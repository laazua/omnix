# Tasks

## 1. 数据模型与存储

- [x] 1.1 新增发布凭证/任务/日志 domain 类型与 store 表（`release_credential`、`release_task`、`release_log`），敏感字段加密存储。验证：`go test ./internal/store/... ./internal/domain/...`。
- [x] 1.2 实现凭证 CRUD（ssh/kubernetes）、任务创建/查询、日志追加/查询 store 方法。验证：store 测试覆盖加密脱敏与状态流转。

## 2. 后端 API 与执行器

- [x] 2.1 新增 release API（凭证 CRUD、任务列表/创建/详情/执行、日志查询），按 `release.auth/tasks/logs` 鉴权。验证：`go test ./internal/httpapi/...`。
- [x] 2.2 实现 Ansible 执行器：临时 inventory/key，`ansible-playbook` argv 执行，捕获输出并更新任务状态。验证：单测使用 fake command/脚本。
- [x] 2.3 实现 Kubernetes 执行器：临时 kubeconfig，`kubectl set image` argv 执行，捕获输出并更新任务状态。验证：单测使用 fake command/脚本。

## 3. 前端页面

- [x] 3.1 新增 `ReleaseAuth.vue`（凭证管理）、`ReleaseTasks.vue`（创建/执行任务）、`ReleaseLogs.vue`（日志查看），替换占位路由。验证：`npm -C web run build`。
- [x] 3.2 API client/router 接通 release endpoints 与页面。

## 4. 验证

- [x] 4.1 补充后端测试（凭证脱敏、任务执行状态、权限拒绝、参数校验）。验证：`go test ./...`。
- [x] 4.2 运行 `make fmt vet test web`（必要时补 e2e）。

## Workflow follow-up

- 归档时同步 `release-management`、`web-frontend` 主 spec。
