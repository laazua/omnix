# Design

## Context

见 `proposal.md` - Why。现状：`diagnosis_connection` 独立存储 `secret_cipher/secret_nonce`（SSH 密码/私钥或 kubeconfig）；`release_credential` 已管理 SSH/K8s 凭证。诊断执行（`internal/httpapi/diagnosis.go`）直接读取连接 secret 并传给采集器。

## Goals / Non-Goals

**Goals:**
- 诊断连接引用 `release_credential`（credential_id），新建/编辑不重复存密钥。
- 存量旧连接（仅 secret_cipher）继续可执行。
- 仅支持 ssh: password/private_key、k8s: kubernetes；不支持 ssh_cert/ssh_ca_agent。

**Non-Goals:**
- 不支持 ssh_ca_agent 签发流接入诊断采集。
- 不做凭证密钥复制/同步。
- 不改诊断模型配置与诊断记录结构。

## Decisions

- **数据模型（B1）**：`diagnosis_connection` 增加 `credential_id`（nullable）。`credential_id` 非空时 secret 可为空；为空时沿用旧 `secret_cipher`。
  - 备选：强制迁移（会破坏存量连接）。

- **凭证选项接口（A1）**：新增 `GET /api/diagnosis/credential-options?type=ssh|kubernetes`（`assistant.connection` 权限）。返回 id/name/type/auth_type/username/port，不返回 secret。后端按 type 过滤。
  - 备选：复用 `/api/release/credentials`（需 system.credentials，权限不匹配）。

- **执行取值**：创建 run 时若 connection.credential_id 非空，读取凭证（含解密 secret）并校验类型：
  - ssh 连接 + ssh 凭证 + auth_type in {password, private_key} -> 使用凭证 username/port/secret。
  - k8s 连接 + kubernetes 凭证 -> 使用凭证 secret 作为 kubeconfig。
  - 其他 -> 明确错误（含 ssh_cert/ssh_ca_agent 不支持）。
  - credential_id 为空 -> 使用连接旧 secret/username/port。

- **前端**：Assistant.vue 连接表单按类型加载凭证选项，下拉选择；隐藏密钥输入框；显示已绑定凭证名。旧连接无绑定时显示“旧凭据（兼容）”。

- **安全**：选项接口不返回密钥；绑定时服务端校验凭证类型/存在；不记录密钥到日志。

## Risks / Trade-offs

- [凭证删除导致连接失效] → 执行时返回明确错误“凭证不存在/不可用”。
- [权限扩大] -> A1 仅暴露元数据给 assistant.connection；不暴露 secret。
- [ssh_cert 未来支持] -> 需采集器兼容组合格式，当前 C1 明确拒绝。
