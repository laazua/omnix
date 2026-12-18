# Proposal

## Why

真实接口联调发现两处发布/SSH CA 链路缺陷：发布任务详情接口在仅有 `release.tasks` 权限时仍返回执行日志，且仅有 `release.logs` 权限的用户无法通过任务接口查看日志，与既有 `release-management` 规范不一致；SSH CA 节点信任脚本在 `sshd -t` 失败后未回滚已写入的配置/公钥，可能导致后续执行被误判为“已配置”而跳过校验与重载。

## What Changes

- 修复发布任务列表/详情接口的日志权限边界：允许 `release.tasks` 或 `release.logs` 读取任务元信息；仅在调用者具备 `release.logs` 时返回 `log_text` 与 `runs` 日志内容。
- 修复发布任务页前端日志入口：仅在具备 `release.logs` 权限时展示/拉取任务日志详情。
- 修复 SSH CA 信任安装脚本：候选 `sshd_config` 先通过 `sshd -t -f` 校验；写入后若 `sshd -t` 失败则回滚 `sshd_config` 与 CA 公钥并返回失败，避免后续误报 `already_configured`。
- 补充回归测试（HTTP API 权限边界、sshauth 脚本校验/回滚断言）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `ssh-ca-node-trust`: 明确 `sshd -t` 校验失败时必须回滚本次写入的 `sshd_config`/公钥变更，避免残留状态导致后续幂等检查误报成功。

## Impact

- 后端：`internal/httpapi/release.go`（任务列表/详情权限与日志字段返回控制）。
- 后端：`internal/sshauth/trust.go`（信任安装脚本生成逻辑）。
- 前端：`web/src/views/ReleaseTasks.vue`（日志按钮/详情拉取受 `release.logs` 控制）。
- 测试：`internal/httpapi/release_log_scope_test.go`（新增）、`internal/sshauth/trust_test.go`。
- API/规范：不新增接口；发布日志读取行为与现有 `release-management` 规范对齐；`ssh-ca-node-trust` 补充失败回滚场景。
