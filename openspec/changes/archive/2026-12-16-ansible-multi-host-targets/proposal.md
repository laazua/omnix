# Proposal

## Why

Ansible 发布任务当前只能绑定单台目标主机（`resource_id` 单值），同一 playbook 需要在多台主机执行时必须重复创建任务，操作成本高且容易配置漂移。Ansible 本身支持一次执行面向多主机 inventory，因此应让同一任务支持多目标主机。

## What Changes

- Ansible 主机发布任务支持选择多个目标主机（同一任务、同一凭据、一次 `ansible-playbook` 执行）。
- 发布任务数据模型从单 `resource_id` 扩展为 `resource_ids`（兼容读取旧 `resource_id`；保存时以 `resource_ids` 为准，并同步首个 ID 到 `resource_id` 以兼容旧数据/字段）。
- 创建/更新/详情 API 接受并返回 `resource_ids`（同时兼容旧 `resource_id` 入参/出参）。
- Ansible 执行器将所选主机组装为同一份 inventory（多行 host），一次执行；任一目标主机缺少可用 IP 时拒绝执行并明确报错。
- 前端发布任务表单（Ansible 类型）将目标主机单选改为多选，详情展示目标主机列表。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: Ansible 主机发布任务从“单目标主机”扩展为“同凭据、多目标主机、一次执行”，并补充多主机校验/兼容要求。

## Impact

- 后端：`internal/domain/release.go`、`internal/store/release.go`（迁移/读写/校验）、`internal/httpapi/release.go`（请求/响应字段）、`internal/releaseexec/exec.go`（inventory 与目标解析）。
- 前端：`web/src/views/ReleaseTasks.vue`（多选 UI、提交/回填/详情展示）。
- 测试：store/httpapi/releaseexec 相关单测与必要的 e2e/手工回归点（Ansible 任务创建、编辑、执行日志）。
- 兼容：旧任务仅有 `resource_id` 时仍可查看与执行；Kubernetes 任务行为不变。
