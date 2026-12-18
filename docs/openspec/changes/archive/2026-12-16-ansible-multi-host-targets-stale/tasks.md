# Tasks

## 1. 数据模型与存储

- [ ] 1.1 在 `internal/domain/release.go` 为 `ReleaseTask` 增加 `ResourceIDs []int64`（JSON `resource_ids`），并保留 `ResourceID` 兼容字段；补充/更新 domain 层必要测试（如有）验证 JSON 字段语义。
- [ ] 1.2 在 `internal/store/release.go` 迁移 `release_task` 增加 `resource_ids TEXT NOT NULL DEFAULT '[]'`（SQLite/PG 幂等）；`CreateReleaseTask`/`UpdateReleaseTask`/`GetReleaseTask`/`ListReleaseTasks` 支持 `resource_ids` 读写、规范化（去重/去0/保序）与旧 `resource_id` 回退；编写/更新 store 测试覆盖：创建多主机任务、更新多主机任务、读取旧单 `resource_id` 数据回退。

## 2. Ansible 执行器多主机

- [ ] 2.1 在 `internal/releaseexec/exec.go` 将 `runAnsible` 改为解析全部目标主机（`resource_ids` 优先，回退 `resource_id`/config 旧值），逐个校验资源与 IP，生成多行 inventory 并执行一次 ansible-playbook；缺失 IP 的错误需标识主机。补充/更新 `exec_test.go`（或新增测试）覆盖多主机 inventory 生成/目标解析与缺失 IP 报错。

## 3. HTTP API 兼容多主机

- [ ] 3.1 在 `internal/httpapi/release.go` 的创建/更新/详情接口接受 `resource_ids`（兼容 legacy `resource_id`），返回 `resource_ids` 与兼容 `resource_id`；对 Ansible 任务做基础校验（至少 1 个目标主机 ID）。补充/更新 `internal/httpapi` 发布相关测试覆盖：多主机创建/更新/详情返回、legacy `resource_id` 入参兼容、空目标被拒绝。

## 4. 前端多选主机

- [ ] 4.1 在 `web/src/views/ReleaseTasks.vue` 将 Ansible 目标主机从单选改为多选（复选框列表+已选数量），提交/编辑回填使用 `resource_ids`（兼容 `resource_id`），详情展示目标主机列表；Kubernetes 表单不变。运行 `make web` 验证前端构建通过。

## 5. 集成验证

- [ ] 5.1 运行 `make fmt vet test` 确认后端格式、静态检查与测试通过；如有发布相关 e2e 覆盖则按需运行对应 e2e 验证 Ansible 任务创建/执行流程无回归。

## Workflow follow-up

- 人工审核方案后再进入实现（`/openspec-apply-change ansible-multi-host-targets`）。
- 实现完成后验收并归档（`/openspec-archive-change ansible-multi-host-targets`）。
