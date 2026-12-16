# Design

## Context

见 `proposal.md` - Why。现状（代码）：`release_credential` 已支持 `ssh` 的 `password/private_key/ssh_cert`（`ssh_cert`=手工粘贴私钥+已签名证书）；`releaseexec.executeAnsibleHost` 在临时目录写 key/cert 后执行 `ansible-playbook`。Omnix 位于外网，CA 签发服务位于内网，Omnix 无法直连 CA；CA Root 离线，签发私钥不得进入 Omnix。

## Goals / Non-Goals

**Goals:**
- 支持 `ssh_ca_agent`：按任务临时签发短期 SSH 证书（user/host），Omnix 不持有 CA 私钥。
- 通过内网 agent 出站拉取/回传完成签发（A1），不要求 Omnix 入站访问内网。
- 与现有凭证类型、执行路径、权限模型（`system.credentials`/`release.tasks`）兼容。

**Non-Goals:**
- 不在本仓库实现 CA 签发服务/Root CA 管理（仅定义 Omnix 侧契约）。
- 不做证书吊销列表/OCSP 管理（短 TTL）；不做通用 KMS 抽象。
- 不改变 Kubernetes 凭证与执行流程。

## Decisions

- **签发传输：内网 agent 出站 pull/result（选定 A1）**
  - 原因：满足“Omnix 外网、CA 内网”网络约束；CA 私钥不出内网。
  - 备选：Omnix 直连 CA（不可达）；公网 broker 中转（增加暴露面/依赖）；执行下沉内网 runner（改动大，后续可演进）。

- **凭证模型：新增 `ssh_ca_agent`，保留 `ssh_cert` 手工模式**
  - `ssh_ca_agent` 元数据放 `release_credential.meta_json`（如 `ca_mode`=`user|host`、`principals`、`ttl_seconds`、可选 `ca_profile`）；敏感字段仍走现有加密字段机制（本模式无 CA 私钥/证书明文需录入）。
  - 备选：复用 `ssh_cert` 语义（会破坏兼容/语义混乱）。

- **签发请求表：`release_sign_request`（幂等审计）**
  - 字段建议：`request_id`(唯一)、`task_run_id/task_id`、`credential_id`、`mode`、`public_key`、`principals_json`、`ttl_seconds`、`status`(`pending|signed|denied|error|expired`)、`cert_pem`(或密文/短期存储)、`cert_meta_json`、`error_text`、`requested_by`、时间戳。
  - `request_id` 作为幂等键；result 仅允许从 `pending` -> 终态一次性写入（条件更新）。
  - 备选：无持久化仅内存通道（进程重启丢失，不可审计）。

- **执行流程（ansible_host + ssh_ca_agent）**
  - 生成临时 `ed25519` 密钥对（临时目录，0600）；仅公钥入库/出站。
  - 创建 sign request -> 轮询等待（默认 30s，可配）-> 校验证书（类型/主体/有效期/匹配 request）-> 写 `id_key`+`-cert.pub` -> 复用现有 ansible 执行。
  - 失败/超时：任务失败并记录原因；不降级到 password/private_key。

- **Agent 鉴权与接口**
  - 新增内部接口（独立于用户会话）：`POST /api/internal/ca-sign/pull`、`POST /api/internal/ca-sign/result`。
  - 鉴权：独立 agent token（如 `OMNIX_CA_AGENT_TOKEN`，常量时间比较）；仅允许这两个接口使用；建议部署层叠加 mTLS/IP 限制。
  - 备选：复用用户/RBAC（不适合机器调用）；无鉴权（不可接受）。

- **模式选型（实现细节，GoF）**
  - 认证材料准备按 `auth_type` 使用策略/工厂选择（避免在 `executeAnsibleHost` 堆分支），签发等待用小型状态机（pending->signed/denied/error/expired）。

## Risks / Trade-offs

- [签发服务不可用/网络抖动] → 任务超时失败、明确错误与审计；agent 出站重连；超时/TTL 可配置。
- [迟到结果覆盖] → 条件更新+终态不可逆；按 `request_id` 幂等。
- [证书/请求敏感信息泄露] → 不存 CA 私钥/私钥；证书短 TTL；接口最小暴露；日志脱敏。
- [agent token 泄露] → 独立 token、可轮换、最小权限、审计与限流；部署层 mTLS。

## Migration Plan

- DB 迁移：新增 `release_sign_request` 表；兼容现有 `release_credential`（meta_json 已存在）。
- 配置：新增 `OMNIX_CA_AGENT_TOKEN`（启用 agent 接口时必需）、`OMNIX_CA_SIGN_TIMEOUT_SECONDS`（默认 30）。
- 回滚：停止使用 `ssh_ca_agent` 凭据；保留表不影响旧模式；移除 agent token 即禁用内部接口。

## Open Questions

- agent 与 CA 签发服务部署为同一进程（推荐）还是分离进程：不影响 Omnix 契约，可在 CA 服务实现时确定。
- 证书结果是否需要在 DB 长期留存（默认建议仅保留元数据+审计，不长期存证书正文）；可按审计要求落地。
