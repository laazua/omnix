# Tasks

## 1. 发布日志权限边界修复

- [x] 1.1 调整 `internal/httpapi/release.go`：任务列表/详情允许 `release.tasks|release.logs` 读取，仅 `release.logs` 返回 `log_text` 与 `runs`；新增 `internal/httpapi/release_log_scope_test.go` 覆盖 logs-only/tasks-only 边界，`go test ./internal/httpapi -run TestReleaseLogScopeSeparation -count=1` 通过。
- [x] 1.2 调整 `web/src/views/ReleaseTasks.vue`：仅在具备 `release.logs` 时显示日志按钮并拉取详情；`make e2e`（含 web 构建）通过。

## 2. SSH CA 信任失败回滚修复

- [x] 2.1 调整 `internal/sshauth/trust.go`：候选 sshd_config 先 `sshd -t -f` 校验，写入后 `sshd -t` 失败时回滚 `sshd_config` 与 CA 公钥；更新 `internal/sshauth/trust_test.go` 断言校验顺序与回滚片段，`go test ./internal/sshauth -count=1` 通过。

## 3. 真实验证与门禁

- [x] 3.1 真实 API 验证（运行中服务）：logs-only/tasks-only/system.credentials-only 权限边界、sign-requests/diagnosis credential-options 无敏感字段泄露、`ssh-ca-trust` 错误密码失败链路无泄露无挂起。
- [x] 3.2 真实 SSH CA 信任成功路径验证：对 `192.168.165.75`（web-05）执行两次信任配置，首次返回 `pubkey_written/config_updated/sshd_reloaded`，第二次返回 `already_configured`。
- [x] 3.3 通过 `make fmt vet test`、`make race`、`make e2e`、`make fuzz`、`make bench`、`cd docs/openspec && openspec validate --all --strict`。

## Workflow follow-up

- 代码评审/PR 合并后，将本 change 归档到 `docs/openspec/changes/archive/`（按项目 OpenSpec 流程执行）。
- 归档后确认主规范无需额外同步（release-management 已覆盖日志权限；ssh-ca-node-trust 由本 change delta 补充失败回滚场景）。
