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
- 仅支持 ssh: password/private_key、k8s: kubernetes；不支持 ssh_cert/ssh_ca_agent。

**Non-Goals:**
- 不支持 ssh_ca_agent 签发流接入诊断采集。
- 不做一次诊断批量采集多台主机（一次 run 仍对应单台目标）。
- 不做凭证密钥复制/同步；不新增资源选项接口。
- 不改诊断模型配置与诊断记录结构（复用现有 `run.resource_id`）。

## Decisions

### 凭证引用（A + A1）

- **数据模型**：`diagnosis_connection.credential_id`（0 表示未绑定）。绑定凭证时新建/更新清空 `secret_cipher/secret_nonce`；未绑定且提交 secret 时沿用旧逻辑；旧连接无 `credential_id` 走旧 secret。
- **凭证选项接口**：`GET /api/diagnosis/credential-options?type=ssh|kubernetes`（`assistant.connection`），只返回 `id/name/type/auth_type/username/port`，不含 secret；ssh 仅返回 password/private_key。
- **执行取凭证**：`ResolveDiagnosisConnectionAuth` 读取凭证并校验类型；凭证不存在/类型不符明确报错。
- 备选：复用 `/api/release/credentials`（需 `system.credentials`，权限不匹配）；复制 secret（会导致漂移）。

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

- 连接表单：凭证下拉（按类型过滤）+ 主机资源多选（复用 ReleaseTasks 的搜索/标签分组/选主机模式）；SSH 选中资源后隐藏手填 host/port/username；无 `resource.list` 权限或拉取失败时退回手填 host。
- 资源选项直接调 `GET /api/resources`（默认 `holding=current`，仅当前持有）；前端不再额外过滤 `released_at`，由后端执行时兜底校验。
- 连接列表"目标"列：SSH 有资源时显示资源名（首个 + 数量），否则显示旧 host；"凭据"列显示绑定凭证名（选项已加载时）或旧凭据标记。
- 发起诊断：新增"目标主机"下拉（来自所选连接的 resource_ids；仅 1 个时自动选中；旧连接无资源时不显示）；多资源未选时禁用提交。
- 凭证/资源选项数据量小，页面加载时并行拉取，不引入缓存层。

## Risks / Trade-offs

- [凭证删除导致连接失效] → 执行时返回明确错误"凭证不存在/不可用"。
- [资源删除/回收/IP 变更] → 引用语义：执行时重新读取资源，回收/删除报错，IP 变更即生效（预期行为，需在变更说明中告知）。
- [权限扩大] → 凭证选项仅暴露元数据给 `assistant.connection`；资源选项复用 `resource.list`，不新增暴露面。
- [反馈错位] → 前端新、后端旧时凭证/资源选项 404；部署需同步重建二进制并重启（验证步骤中记录）。
- [prompt 注入] → 资源名称来自台账用户输入，进入 prompt 时仅作为上下文纯文本拼接，属既有风险等级，不新增权限。
- [ssh_cert 未来支持] → 采集器需兼容证书格式，当前明确拒绝。
