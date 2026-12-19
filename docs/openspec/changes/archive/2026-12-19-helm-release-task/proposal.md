# Proposal

## Why

当前 Kubernetes 发布任务仅支持 `kubectl set image` 的镜像替换场景，无法覆盖以 Helm Chart 为交付单元的发布流程。需要新增 Helm 发布任务类型，以复用现有 kubeconfig 凭证完成 chart 发布。

## What Changes

- 新增发布任务类型 `helm`（与 `ansible_host`、`kubernetes` 并列），复用 `kubernetes` 类型发布凭证（kubeconfig）。
- `helm` 任务支持配置：`release_name`（必填）、`chart`（必填，支持 repo/name、oci://、本地路径/.tgz）、`namespace`（选填，默认 `default`）、`chart_version`（选填）、`values_yaml`（选填）、`helm_bin`（选填，默认 `helm`）。
- 执行时在 Omnix 服务端调用 `helm upgrade --install`（使用临时 kubeconfig 与可选 values 文件），复用现有超时/日志截断/运行记录机制。
- 前端发布任务表单支持 `helm` 类型的配置与编辑回显；后端/store 对类型与配置做校验。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: 新增 Helm 发布任务类型与执行/校验要求。

## Impact

- 后端：`internal/domain/release.go`、`internal/store/release.go`、`internal/releaseexec/exec.go`、`internal/httpapi/release.go` 及相关测试。
- 前端：`web/src/views/ReleaseTasks.vue`。
- 规范：`docs/openspec/specs/release-management/spec.md`（delta）。
