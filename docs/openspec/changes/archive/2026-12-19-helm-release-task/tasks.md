# Tasks

## 1. 后端类型与校验

- [x] 1.1 在 `internal/domain/release.go` / `internal/store/release.go` 增加 `helm` 任务类型与配置校验（release_name/chart/namespace/chart_version/helm_bin/values_yaml），补充 store/单元测试覆盖合法与非法输入。
- [x] 1.2 在 `internal/httpapi/release.go` 确保创建/更新/执行任务路径接受 `helm` 类型并复用现有权限/凭证校验，补充 API 测试。

## 2. 执行器

- [x] 2.1 在 `internal/releaseexec/exec.go` 实现 `helm` 分发与 `helm upgrade --install` 执行（kubeconfig 临时文件、可选 values 临时文件、超时/日志截断），补充执行器测试（命令构造/参数校验/失败路径）。

## 3. 前端

- [x] 3.1 在 `web/src/views/ReleaseTasks.vue` 增加 `helm` 类型选项与配置表单（含 values_yaml 编辑/回显），保持现有任务列表/日志/编辑行为不回归。

## 4. 验证与收尾

- [x] 4.1 运行 `make fmt vet test`、`cd web && npm run -s build`、`make e2e`（按门禁）并记录结果；`openspec validate helm-release-task --strict` 通过。
