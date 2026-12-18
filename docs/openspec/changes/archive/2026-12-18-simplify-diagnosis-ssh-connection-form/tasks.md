# Tasks

## 1. 前端表单收敛（仅资源驱动）

- [x] 1.1 调整 `web/src/views/Assistant.vue`：SSH 连接新建/编辑仅保留“认证凭证 + 目标主机资源(>=1)”，移除 host/port/username 手填与无资源权限回退；无 `resource.list` 权限时明确提示并阻止提交。存量旧连接仍可查看/执行。验证：`cd web && npm run build` 通过，页面交互符合 delta 场景。

## 2. 后端校验与兼容测试

- [x] 2.1 调整 `internal/store/diagnosis.go`、`internal/httpapi/diagnosis.go`：SSH 连接 create/update 要求 `resource_ids` 非空（拒绝手填无资源保存）；保留旧无资源连接执行/读取兼容。更新/新增测试覆盖“无资源创建/更新被拒绝、旧无资源连接仍可执行/查看/解析”。验证：`go test ./internal/store ./internal/httpapi -run Diagnosis -count=1` 通过。

## 3. 验证与规范

- [x] 3.1 运行 `make fmt vet test race e2e`（按本地门禁要求）并记录结果，确认无敏感信息泄露。验证：命令实际执行并通过。
- [x] 3.2 运行 `cd docs/openspec && openspec validate --all --strict` 通过，确认 change delta 与实现一致。验证：校验通过。

## Workflow follow-up

- 实现并评审后归档本 change，同步 delta 到 `ai-ops-diagnosis` 与 `web-frontend` 主规范。
