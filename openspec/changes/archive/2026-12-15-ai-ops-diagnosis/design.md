# Design

## Context

见 `proposal.md` / `specs/ai-ops-diagnosis/spec.md`。Omnix 是 Go+Vue+SQLite 单体，已有加密存储（云账号/发布凭据）、RBAC、审计日志与资源台账。当前无主机/K8s 采集通道与模型调用能力。

## Goals / Non-Goals

**Goals:**
- 支持 SSH/K8s 诊断连接的安全管理与复用（A2）。
- 支持基于预设只读白名单的证据采集与 AI 诊断报告（A、A2a）。
- 支持 OpenAI-compatible 模型配置（M1）。
- 全链路可审计、可授权、可脱敏。

**Non-Goals:**
- 不自动执行修复命令/变更操作（首版）。
- 不做 Agent 部署与实时遥测平台。
- 不做多厂商原生模型 SDK 适配。

## Decisions

### 1) 连接模型（A2）
- **选择**：独立 `diagnosis_connection` 实体（type=`ssh|k8s`，name，config，secret_ciphertext，关联资源 IDs）。
- **原因**：连接可复用、与资源解耦；符合用户确认。
- **备选**：绑定资源字段（A1）——复用差；临时输入——不可审计。

### 2) 凭据与模型密钥存储
- **选择**：复用现有 AES-GCM 加密存储模式（`OMNIX_ENCRYPTION_KEY`），敏感字段仅密文落库；API 仅返回脱敏/存在状态。
- **原因**：与云账号/发布凭据一致，最小新增面。

### 3) 只读采集（A2a）
- **选择**：按连接类型内置固定白名单采集器（策略模式）；每个检查项定义命令/查询、超时、输出上限。
  - SSH（主机）：如 `uname -a`、`uptime`、`top -b -n1 | head -n 20`、`free -m`、`df -h`、`ss -lntup`、`journalctl -n 200 --no-pager`（按需）、`docker ps`/`systemctl --failed`（存在时）。
  - K8s：只读 API/`kubectl` 等价查询（`get nodes/pods/events`、`describe` 目标对象、`logs --tail`、`top` 若可用）；禁止 `apply/delete/exec/patch/edit`。
- **原因**：首版可审计、可预测；避免模型自由拼命令带来的注入/越权风险。
- **备选**：AI 选命令 + 人工逐条确认（A2c）——更安全但交互重，后续可加。

### 4) 诊断执行与模型调用（M1）
- **选择**：一次诊断请求 = 创建诊断记录(运行中) -> 采集证据 -> 组装 prompt（现象+证据+约束）-> 调用 OpenAI-compatible `/chat/completions` -> 保存报告/失败。
- **原因**：实现简单；协议兼容面广。
- **备选**：流式输出/后台任务——可后续增强；首版可同步返回但需 HTTP 超时控制。

### 5) 权限与审计
- **选择**：新增权限点（如 `ai.connection.manage`、`ai.diagnosis.run`、`ai.diagnosis.view`、`ai.model.manage`），按 admin/ops 默认绑定；诊断记录独立存储（连接、操作者、输入、证据摘要、模型、结果、错误、耗时）。
- **原因**：与现有 RBAC/审计模式一致。

### 6) 前端
- **选择**：新增“AI 诊断”页面（连接管理 + 发起诊断 + 历史记录/报告查看）；路由按权限控制。
- **原因**：复用现有 Vue3+TS 单页模式。

## Risks / Trade-offs

- [SSH/K8s 命令执行风险] → 严格白名单、参数转义、禁止 shell 拼接、超时/输出上限、独立权限。
- [凭据泄露] → 加密存储、响应脱敏、日志不记录明文/原始 kubeconfig。
- [模型幻觉/误导] → 报告展示证据来源；步骤标注“建议/需人工确认”；不自动执行。
- [采集耗时导致请求超时] → 单命令超时、总超时、输出截断；必要时后续改后台任务。
- [敏感信息进入模型] → 采集后脱敏（token/密码/secret）并限制发送体积。

## Migration Plan

- 新增 DB 表：诊断连接、连接-资源关联、模型配置、诊断记录。
- 新增默认权限点与角色绑定（兼容迁移）。
- 部署需配置 `OMNIX_ENCRYPTION_KEY`（已有要求）。
- 回滚：停用入口；保留表不影响旧功能。

## Open Questions

- 首版 K8s 访问实现选型：`client-go`（纯 Go 依赖）或依赖 `kubectl`（运维环境要求）——实现阶段以部署环境为准，不改变 A2a/M1/A 边界。
