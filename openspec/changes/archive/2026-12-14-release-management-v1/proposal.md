# Proposal

## Why

发版管理菜单目前为占位页。团队需要在 Omnix 内将代码/版本发布到指定云主机或 Kubernetes 集群，并记录发布任务与日志，减少手工登录机器操作。

## What Changes

- 新增发布认证管理：维护主机 SSH 凭证与 Kubernetes 集群凭证（加密存储，脱敏展示）。
- 新增发布任务：支持两种发布类型。
  - `ansible_host`：选择目标云主机（资源台账）+ Ansible role/Playbook 配置 + 版本变量，服务端执行 `ansible-playbook`。
  - `kubernetes`：选择 K8s 集群 + namespace/deployment/container/image tag，服务端执行 `kubectl set image`（或等效 apply）。
- 新增发布日志：记录每次任务的执行状态、开始/结束时间、输出日志；支持查看详情。
- 前端接通“发布任务 / 日志管理 / 认证管理”三个页面（替换占位页）。
- 任务执行为服务端后台执行，前端可轮询状态/日志。

## Capabilities

### New Capabilities

- `release-management`：发布认证、发布任务执行（Ansible 主机 / Kubernetes）、发布日志。

### Modified Capabilities

- `web-frontend`：发版管理页面从占位页改为实际功能页面。

## Impact

- 后端：新增 domain/store/httpapi/cloud-or-exec 模块；新增 DB 表（凭证、任务、日志）；调用系统 `ansible-playbook` / `kubectl`（需服务器已安装）。
- 前端：新增 `ReleaseAuth.vue`、`ReleaseTasks.vue`、`ReleaseLogs.vue`，更新路由/导航。
- 权限：复用现有 `release` / `release.tasks` / `release.logs` / `release.auth` 权限码。
- 安全：凭证加密存储（复用 OMNIX_ENCRYPTION_KEY）；命令参数严格校验，避免命令注入；日志脱敏。
