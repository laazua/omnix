# Design

## Context

当前前端已有“发版管理”菜单与 `release.tasks/logs/auth` 权限码，但路由为占位页，后端无发布模型。项目是小团队 Omnix 运维平台（Go + Vue + SQLite）。

## Goals / Non-Goals

**Goals:**

- 打通发布凭证、发布任务、发布日志最小闭环。
- 支持两类发布：Ansible 发布到云主机；kubectl 更新 Kubernetes Deployment 镜像。
- 复用现有权限/加密/审计风格，凭证敏感信息不落明文。

**Non-Goals:**

- 不做完整 CI/CD 流水线、审批流、制品仓库。
- 不做远程 Agent 安装，不做 K8s apply 任意 YAML（v1 仅 set image）。
- 不做多步骤编排/回滚自动化（可后续扩展）。

## Decisions

- **执行模型**：API 创建任务后可触发执行；执行在服务端 goroutine 中运行 `os/exec`，状态 `pending/running/success/failed`，输出写入 DB 日志（限制大小，如 256KB）。
- **Ansible 主机发布**：目标从资源台账选择（取 IP）；凭证类型 `ssh` 存用户名/端口/私钥或密码（加密）。执行时生成临时 inventory 与临时 key 文件，运行 `ansible-playbook -i <inventory> <playbook> --extra-vars <json>`；playbook/role 路径由用户填写（服务器本地路径），参数用 argv 传递，不经 shell。
- **Kubernetes 发布**：凭证类型 `kubernetes` 存 kubeconfig（加密）。执行时写临时 kubeconfig，运行 `kubectl --kubeconfig <tmp> -n <ns> set image deployment/<name> <container>=<image>:<tag> --record=false`；字段做严格格式校验。
- **数据表**：`release_credential`（敏感字段加密）、`release_task`（配置快照 JSON）、`release_log`（task_id + output/status/time）。复用 OMNIX_ENCRYPTION_KEY。
- **权限**：`release.auth` 管凭证；`release.tasks` 创建/执行/查看任务；`release.logs` 查看日志（tasks 详情也可带日志，按 tasks 权限允许）。

## Risks / Trade-offs

- [服务器未安装 ansible/kubectl] → 执行失败并返回明确错误信息。
- [命令注入] → 所有外部输入走白名单/格式校验；exec 使用参数数组，不用 shell 拼接。
- [日志过大/泄露] → 截断存储；凭证不写入日志。
- [并发执行] → v1 单任务独立 goroutine，不做全局队列；后续可加锁/队列。
