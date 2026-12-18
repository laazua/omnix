# Design

## Context

见 `proposal.md` - Why。现状：
- `diagnosis_connection` 独立存储 `host/port/username/kube_context/secret_cipher/secret_nonce`（SSH 密码/私钥或 kubeconfig），并有 `diagnosis_connection_resource` 关联表与 `resource_ids` 接口字段，但前端无入口、执行时不使用。
- `release_credential` 已管理 SSH/K8s 凭证；`resource` 台账含 `ip/private_ip/status/released_at/tags`。
- 诊断执行（`internal/httpapi/diagnosis.go`）直接读取连接 secret 与手填 host 并传给采集器；`diagnosis_run.resource_id` 有字段但前端不传、prompt 不使用。

## Goals / Non-Goals

**Goals:**
- 诊断连接引用 `release_credential`（credential_id）与资源台账（resource_ids），新建/编辑不重复存密钥、不手填主机。
- SSH 连接以资源集合为可诊断主机，发起诊断时确定目标资源并推导 host；端口/用户名取凭证。
- 存量旧连接（仅手填 host / 仅旧 secret）继续可执行。
- SSH 诊断支持认证管理中的全部 SSH 认证方式：`password`、`private_key`、`ssh_cert`、`ssh_ca_agent`；K8s 仅支持 `kubernetes`。
- 新建连接必须绑定认证管理凭证，不再提供“不绑定/手工密钥”入口。

**Non-Goals:**
- 不做诊断连接的手工密钥新建入口；仅保留后端/存量旧连接的读取兼容。
- 不做一次诊断批量采集多台主机（一次 run 仍对应单台目标）。
- 不做凭证密钥复制/同步；不新增资源选项接口。
- 不改诊断模型配置与诊断记录结构（复用现有 `run.resource_id`）。
- 不新增签发请求来源字段；诊断触发 `ssh_ca_agent` 签发沿用 `release_sign_request`（`task_id`/`task_run_id` 记 0，以 `credential_id` 与 `requested_by` 追溯）。

## Decisions

### 凭证引用（A + A1）

- **数据模型**：`diagnosis_connection.credential_id`（0 表示未绑定）。绑定凭证时新建/更新清空 `secret_cipher/secret_nonce`；未绑定且提交 secret 时沿用旧逻辑；旧连接无 `credential_id` 走旧 secret。
- **凭证选项接口**：`GET /api/diagnosis/credential-options?type=ssh|kubernetes`（`assistant.connection`），只返回 `id/name/type/auth_type/username/port`，不含 secret；SSH 返回 `password`/`private_key`/`ssh_cert`/`ssh_ca_agent` 全部可用认证方式，K8s 返回 `kubernetes`。
- **执行取凭证**：`ResolveDiagnosisConnectionAuth` 读取凭证并校验类型/认证方式；凭证不存在、类型或认证方式不匹配明确报错；解析结果包含认证方式、凭证 ID 与 CA 元数据供执行准备。
- 备选：复用 `/api/release/credentials`（需 `system.credentials`，权限不匹配）；复制 secret（会导致漂移）。

### SSH 认证方式与 CA 签发

- 抽取共享包 `internal/sshauth`（从 `internal/releaseexec` 移出可复用逻辑）：私钥/证书拆分、证书签名器构造、临时 ed25519 密钥生成、CA 元数据校验、签发请求创建与等待。`releaseexec` 改为调用共享包，保持现有发布行为。
- `ssh_cert`：凭证 secret 为私钥+证书；拆分后用 `ssh.ParseAuthorizedKey` 解析 OpenSSH 证书并通过 `ssh.NewCertSigner` 构造签名器。
- `ssh_ca_agent`：诊断执行前生成临时 ed25519 密钥，使用凭证 `meta_json`（模式/principals/TTL）与请求人创建 `release_sign_request` 并等待内网 CA agent 回传证书；校验格式后将临时私钥+证书交给采集器。签发拒绝/错误/超时/请求取消明确返回失败，不降级为其他认证方式；签发发生在创建诊断 run 之前，失败不写入 run。
- `password`/`private_key` 沿用现有认证；存量旧连接（`credential_id=0`）无认证方式时保持按 secret 自动识别密码/私钥的兼容行为。

### 主机资源引用（B：连接 = 凭证 + 可诊断资源集合）

- **数据模型**：不新增列。复用 `diagnosis_connection_resource` 与 `resource_ids`：
  - SSH 连接：`resource_ids` = 可诊断主机集合（可 0..N；0 为旧连接走手填 host）。
  - K8s 连接：`resource_ids` 仅作上下文关联（不推导 host，`kube_context` 仍手填）。
- **目标确定**（发起诊断时）：请求 `resource_id` 可选：
  - `conn.ResourceIDs` 为空 → 旧逻辑，`resource_id` 仅作为可选上下文（保持现有语义）。
  - 非空且请求未给 `resource_id`：集合长度 1 → 自动取该资源；长度 >1 → 400 "请选择目标主机"。
  - 请求给了 `resource_id` → 必须在该连接的关联集合内，否则 400。
- **目标校验与推导**：
  - `store.GetResource` 取资源；不存在 → "关联资源不存在"；`released_at <> ''` → "资源已回收"。
  - SSH：`host = ip`，`ip` 为空取 `private_ip`，仍为空 → "资源缺少可用 IP"。`port = 凭证.port`（0 则 22），`username = 凭证.username`；无凭证的旧连接不允许仅靠资源推导（无密钥，沿用旧逻辑并报缺 secret / 缺 host）。
  - 所有校验在调用模型之前完成，校验失败不创建 run。
- **资源上下文入 prompt**：`BuildPrompt` 增加可选资源上下文参数，在故障现象前附"目标资源：名称 (host)"；不含凭证。`run.resource_id` 落库，诊断记录可追溯。
- **创建/更新校验**：`resource_ids` 去重并校验资源存在（不存在报"关联资源不存在"）；是否已回收在发起诊断时兜底拒绝，创建时不阻断（允许先绑定后维护）。
- **备选**：1:1 连接-主机（新建 `resource_id` 列、改 spec）；执行时直接取资源型连接。选 B 因不新增列、符合"可关联零个或多个资源"，且凭证/连接可复用。

### 模式选型

本次改动很小，沿用现有分层（store 函数 + httpapi handler + Vue 页面），不新增接口/包装层；策略判断集中在 `ResolveDiagnosisConnectionAuth` 一个函数内，避免为两种连接类型引入策略类。备选：引入 credential/resolver 接口会带来抽象成本且无第二实现，不采用。

### 前端

- 连接表单：凭证下拉必选（按连接类型列出认证管理中的全部可用凭证，移除“不绑定/手工密钥”）；主机资源多选（复用 ReleaseTasks 的搜索/标签分组/选主机模式）；SSH 选中资源后隐藏手填 host/port/username；无 `resource.list` 权限或拉取失败时退回手填 host。
- 资源选项直接调 `GET /api/resources`（默认 `holding=current`，仅当前持有）；前端不再额外过滤 `released_at`，由后端执行时兜底校验。
- 连接列表“目标”列：SSH 有资源时显示资源名（首个 + 数量），否则显示旧 host；“凭据”列显示绑定凭证名（选项已加载时）或旧凭据标记。
- 发起诊断：新增“目标主机”下拉（来自所选连接的 resource_ids；仅 1 个时自动选中；旧连接无资源时不显示）；多资源未选时禁用提交。
- 凭证/资源选项数据量小，页面加载时并行拉取，不引入缓存层。

## Risks / Trade-offs

- [凭证删除导致连接失效] → 执行时返回明确错误"凭证不存在/不可用"。
- [资源删除/回收/IP 变更] → 引用语义：执行时重新读取资源，回收/删除报错，IP 变更即生效（预期行为，需在变更说明中告知）。
- [权限扩大] → 凭证选项仅暴露元数据给 `assistant.connection`；资源选项复用 `resource.list`，不新增暴露面。
- [反馈错位] → 前端新、后端旧时凭证/资源选项 404；部署需同步重建二进制并重启（验证步骤中记录）。
- [prompt 注入] → 资源名称来自台账用户输入，进入 prompt 时仅作为上下文纯文本拼接，属既有风险等级，不新增权限。
- [ssh_ca_agent 依赖内网 agent] → agent 离线/拒绝/超时时诊断失败且不降级、不创建 run；签发记录 `task_id`/`task_run_id` 为 0，需通过凭证与请求人追溯。
- [前端移除手工密钥] → 仅影响新建连接；存量 `credential_id=0` 连接仍可通过旧 secret 执行与展示。
- [证书解析差异] → `ssh_cert` 同时支持 PEM 块与 OpenSSH 单行证书；解析失败明确报错，不静默回退为密码认证。
