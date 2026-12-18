# Design

## Context

见 `proposal.md`。当前 SSH 诊断连接已支持关联资源并在执行时从资源推导主机地址（`internal/store/diagnosis.go` `ResolveDiagnosisConnectionAuth`）。本次按用户确认的方案 1+A 收敛：新建/编辑 SSH 连接仅资源驱动，不再提供手填 host/port/user 回退；旧无资源连接继续可执行/查看。

## Goals / Non-Goals

**Goals:**
- SSH 连接新建/编辑只接受“认证凭证 + 目标主机资源（>=1）”。
- 无 `resource.list` 权限时明确阻止 SSH 新建/编辑（不回退手填）。
- 存量无资源旧 SSH 连接继续可执行诊断/查看（兼容 A），但编辑保存必须资源化。
- 不改变诊断执行、签发、脱敏、权限边界。

**Non-Goals:**
- 不改变 K8s 连接模型（资源仅上下文）。
- 不删除数据库 host/port/username 字段（存量兼容）。
- 不做存量数据强制迁移。

## Decisions

- **仅资源驱动表单**
  - 选择：SSH 新建/编辑表单移除 host/port/username 输入与回退逻辑，只保留凭证+资源选择。
  - 原因：目标地址来自资源 IP，端口/用户名来自凭证；手填冗余且易错。
  - 备选：保留回退。与用户确认方案冲突。

- **后端保存校验收敛**
  - 选择：`CreateDiagnosisConnection/UpdateDiagnosisConnection` 对 SSH 要求 `resource_ids` 非空；不再以手填 host 作为可保存路径。
  - 原因：前后端契约一致，阻止绕过 UI。
  - 备选：仅前端限制。API 可绕过。

- **兼容 A（执行兼容，编辑不兼容手填）**
  - 选择：`ResolveDiagnosisConnectionAuth` 保留旧无资源连接执行路径；列表/详情可见；编辑保存走新校验。
  - 原因：避免阻断存量诊断。
  - 备选：强制迁移。阻断风险高。

## Risks / Trade-offs

- [无 resource.list 权限用户无法新建/编辑 SSH 连接] → 页面明确提示并阻止提交；旧连接仍可执行。
- [旧连接编辑时必须补资源] → 提示清晰；执行不受影响。

## Migration Plan

- 无 DB 迁移。上线后新建/编辑走新校验；旧记录保留执行兼容。

## Open Questions

- 无。
