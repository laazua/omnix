# Omnix 集成边界与外部接口规范

## 1. 目的与范围

本文描述 Omnix 与浏览器、云平台、受管主机、Kubernetes 集群、内网 CA agent、通知渠道、外部动作回调及本地沙盒之间的集成边界。业务行为的最终依据仍是 OpenSpec 主规范；本文强调实际实现中的协议、配置、限制与安全约束。

原则：

- 所有外部目标、输入与响应均视为不可信；
- 出站访问默认受超时、响应大小、目标地址校验与权限约束；
- 秘密（AK/SK、SSH 密码/私钥、kubeconfig、模型 API Key、CA 私钥等）不得进入日志、API 响应或仓库；
- 测试和本地联调只使用隔离沙盒或测试替身，不连接真实生产主机/云账号。

## 2. 浏览器与 HTTP API

- 浏览器与后端同源，页面通过 `/api/*` 访问 JSON API；
- 静态资源由主服务从 `OMNIX_WEB_DIST`（默认 `web/dist`）目录提供，SPA 回退到 `index.html`，但 `/api/` 与 `/action-callbacks/` 不进入 SPA 回退；
- 会话 Cookie `omnix_session` 与 CSRF Cookie `omnix_csrf` 均使用 `HttpOnly`、`SameSite=Lax`，HTTPS（含可信代理 `X-Forwarded-Proto=https`）下设置 `Secure`；
- 非 GET/HEAD/OPTIONS 请求必须携带 `X-CSRF-Token` 或表单 `csrf_token`，否则返回 403；登录同样受 CSRF 校验；
- 例外路径（不依赖浏览器会话/CSRF）：
  - `/api/internal/ca-sign/pull`、`/api/internal/ca-sign/result`：独立 token 与/或 mTLS 认证，并受限流保护；
  - `/action-callbacks/{id}`：按动作回调 token 校验，供外部系统更新动作结果；
- 兼容路径保持可用：`POST /import`（需 `resource.manage`，`multipart/form-data` 的 `file` 字段，UTF-8/BOM、CSV 行级校验失败原子拒绝）、`GET /export`（`text/csv` 附件）；
- 前端权限判断只用于菜单、路由与交互，所有受保护操作均由服务端重新认证和校验权限。

## 3. 云账号与多云同步

### 3.1 Provider 与数据来源

- Provider 注册表支持 `aliyun`、`tencent`、`aws`；
- 未配置 `endpoint` 时调用对应云 SDK（阿里云 ECS、腾讯云 CVM、AWS EC2）；
- 配置 `endpoint` 时从外部 HTTP 接口拉取实例：`GET {endpoint}/mock/{provider}/instances?region={region}`；
- `OMNIX_CLOUD_MODE=sandbox` 时主服务启用沙盒 Provider 注册表：配置 endpoint 时仍从该 endpoint 拉取；未配置 endpoint 时返回确定性的本地模拟实例，便于离线联调；
- `cmd/cloud-sandbox` 是独立模拟云平台，提供 `/mock/{provider}/instances` 供本地联调，使用独立数据库与监听地址（默认 `127.0.0.1:8793`）。

### 3.2 endpoint 安全约束

- endpoint 仅允许 `http://` 或 `https://`，拒绝包含用户信息的 URL；
- 非沙盒模式拒绝 `localhost`、`*.localhost`、`*.local`、环回、私网、链路本地、未指定与组播地址，以及解析到这些地址的主机名；
- 即使处于沙盒模式，也仍拒绝云元数据地址（`169.254.169.254`、`100.100.100.200`）；
- endpoint 请求客户端设置超时（10 秒）且不跟随重定向；响应体上限 1 MiB，超限拒绝；非 200 状态直接失败。

### 3.3 同步语义

- 手动触发接口：`POST /api/sync/aliyun-ecs`，需要 `resource.manage`；请求体可带 `cloud_account_id`；不自动定时同步；
- 指定账号时要求账号存在且已启用；不指定时同步全部启用账号；停用账号跳过；
- 按 `(cloud_account_id, external_id)` upsert 资源，只更新云侧字段（名称、类型为云主机、provider、external_id、规格、IP/私网 IP、区域、状态），保留人工维护的归属、部门、标签、备注、回收时间等字段；
- 缺少 `external_id` 的实例记为失败；同步失败不会清空既有资源；
- 云账号 secret 加密存储，接口只返回 `secret_mask`/`has_secret`。

## 4. 发布执行与发布凭证

### 4.1 发布凭证

- 凭证类型：`ssh`、`kubernetes`；
- SSH 认证方式：`password`、`private_key`、`ssh_cert`、`ssh_ca_agent`（空值兼容旧数据自动识别）；
- `ssh_ca_agent` 凭证需在 `meta_json` 提供 `ca_mode`（`user`/`host`）、非空 `principals` 与 `ttl_seconds`（1–86400），不要求保存明文 secret；
- `kubernetes` 凭证 secret 保存 kubeconfig；
- 凭证 secret 加密存储，接口只返回掩码；访问凭证管理需 `system.credentials`。

### 4.2 发布任务执行

- 任务类型：`ansible_host`、`kubernetes`；任务引用凭证时需要 `release.tasks`，并在引用/执行时额外检查 `system.credentials`；
- `ansible_host`：目标资源限定在任务 `resource_id`/`resource_ids` 范围内，解析资源 `IP`（为空则回退 `PrivateIP`）；生成临时 inventory，调用 `ansible-playbook`；执行超时 15 分钟；
- Playbook 来源（`playbook_mode`）：
  - `inline`：使用 `playbook_content`（合法 YAML，≤256 KiB）；
  - `file`：从 `OMNIX_PLAYBOOK_DIR`（默认 `./playbooks`）读取 `.yml`/`.yaml`，拒绝路径穿越与非法文件名，保存时同样限制 256 KiB 且校验 YAML；
  - `path`：使用受限白名单字符集的本地路径；
- `kubernetes`：使用 kubeconfig 临时文件（0600）调用 `kubectl set image`，namespace/deployment/container/image/tag 做白名单校验；执行超时 10 分钟；
- 执行接口 `POST /api/release/tasks/{id}/run` 为异步触发，立即返回“已开始执行”，状态与日志通过任务详情查询；
- 每次执行生成 `release_task_run` 记录，单次日志最多保留 256,000 字符；历史运行按 `keep_runs` 保留最近 N 次（`OMNIX_RELEASE_KEEP_RUNS` 默认 10，可在 `GET/PUT /api/release/settings` 调整，范围 1–100）；
- 凭证轮换或任务校验失败不得把明文 secret 写入日志或响应。

### 4.3 SSH CA 动态签发与节点信任

- `ssh_ca_agent` 凭证执行/诊断时生成临时密钥对，创建 `release_sign_request`（含公钥、mode、principals、ttl、过期时间），等待内网 `ca-agent` 拉取并回传证书；等待超时由 `OMNIX_CA_SIGN_TIMEOUT_SECONDS` 控制（默认 30 秒，允许 1–600）；超时后请求标记 `expired`；
- `GET /api/release/sign-requests` 查询签发请求（需 `system.credentials`，返回视图不含证书明文）、`GET /api/release/ssh-ca-pubkey` 与 `POST /api/release/ssh-ca-trust` 需 `system.credentials`；
- CA 公钥默认读取 `pki/ssh-ca.pub`，可用 `OMNIX_SSH_CA_PUBKEY_FILE` 覆盖；只读公钥，不读取/返回 CA 私钥；
- `POST /api/release/ssh-ca-trust` 接收 `username`、`password`、`port`（默认 22）、`resource_ids`，以本次输入的用户名/密码登录目标资源的 `IP`（或 `PrivateIP`），执行固定脚本：
  - 写入 `/etc/ssh/omnix_ssh_ca.pub`；
  - 在 `/etc/ssh/sshd_config` 确保存在 `TrustedUserCAKeys /etc/ssh/omnix_ssh_ca.pub`；
  - 配置变化后先执行 `sshd -t`，通过后才 reload sshd；校验失败中止且不 reload；
  - 返回逐资源结果，消息截断且不包含密码/私钥。

## 5. 内网 CA agent 集成

完整部署、PKI 与排障见 `docs/ca-agent.md`，集成边界如下：

- 传输信任：X.509 mTLS（Root/Intermediate 离线签发）用于 `ca-agent ↔ Omnix`，与 SSH 登录信任的 SSH CA signer 密钥完全独立；
- `ca-agent serve` 出站访问 `OMNIX_BASE_URL`（必填），轮询 `POST /api/internal/ca-sign/pull` 并提交 `POST /api/internal/ca-sign/result`；
- 内部接口认证规则（按 Omnix 配置组合）：
  - 仅 token：请求需带 `X-CA-Agent-Token` 或 `Authorization: Bearer <token>`；
  - 仅 mTLS：需提供由 `OMNIX_CA_CLIENT_CA_FILE` 信任的客户端证书（CN 作为 agent 身份）；
  - token 与 mTLS 同时配置：两者都通过；
  - 两者均未配置：拒绝（401）；
- 内部接口按 agent 身份 + 路径做进程内固定窗口限流，默认每分钟 120 次，可由 `OMNIX_CA_SIGN_RATE_LIMIT` 调整；超限返回 429；
- `ca-agent` 每次拉取请求携带 `max=10`；`pull` 返回结果中不包含证书内容；`result` 仅接受状态 `signed`（需证书）/`denied`/`error`；
- `ca-agent` 配置校验：`OMNIX_BASE_URL`、`OMNIX_CA_SIGNER_KEY_FILE`、`OMNIX_CA_POLICY_FILE` 必填；token 与 mTLS 客户端证书至少配置一种；mTLS cert/key 必须成对；
- 轮询间隔 `OMNIX_CA_POLL_INTERVAL_SECONDS`（默认 3，最大 60）；有请求时缩短等待；
- 策略文件缺失/无效、mode/principal/requester 不符或 TTL 超限时 fail-closed（返回 denied/error）；`OMNIX_CA_MAX_TTL_SECONDS` 同时限制签发 TTL；
- CA 私钥、明文 token 与证书私钥不得进入日志、响应或仓库。

## 6. AI 运维诊断集成

- 权限：连接与模型配置分别受 `assistant.connection`、`assistant.model` 约束，运行/查询受 `assistant.run`（及 `assistant` 任一权限）约束；
- 连接类型：`ssh`、`k8s`；连接可绑定 secret 或引用发布凭证（SSH 仅接受 SSH 凭证，K8s 仅接受 kubernetes 凭证）；诊断目标资源必须属于连接关联的资源集合；
- `POST /api/diagnosis/runs` 为同步请求，受 90 秒上下文超时限制；失败仍保存运行记录与错误；
- 只读采集白名单：
  - SSH：`uname`、`uptime`、内存、`df`、`top`/`ps`、监听端口（`ss`/`netstat`）、失败服务（`systemctl --failed`）、`docker ps`、`dmesg`/系统日志尾部；
  - Kubernetes：通过临时 kubeconfig（0600，用后删除）执行 `kubectl` 只读查询 nodes/pods/events/deployments；
- 单项采集输出先脱敏（私钥块、认证头、密码/token/secret/API Key 赋值与参数、带凭据 URL、常见云密钥格式）再截断到 8,000 字节；故障现象限制 2,000 字符；
- 发送给模型前对故障现象、资源上下文与采集输出再次脱敏/截断；凭证、API Key、kubeconfig 不进入 prompt；
- 模型配置保存 `base_url`、`model` 与加密的 API Key，接口只返回 `has_api_key`；调用 OpenAI-compatible `POST {base_url}/chat/completions`，客户端超时 60 秒，响应体上限 1 MiB；
- 模型输出仅作为诊断建议展示，系统不提供也不得自动执行修复动作。

## 7. 到期提醒通知集成

- `POST /api/notifications/expiry/run` 需 `resource.manage`，用于手动触发到期汇总；手动触发会跳过“今日已发送”检查；
- 汇总范围：未回收资源中 `expires_on` 为今天起 30/7/1 天后的记录，按 30 天/7 天/1 天分组；无到期资源则不发；
- 渠道与配置：
  - 邮件：`OMNIX_SMTP_HOST`、`OMNIX_SMTP_PORT`、`OMNIX_SMTP_FROM`、`OMNIX_NOTIFY_EMAIL_TO`（逗号分隔），可选 `OMNIX_SMTP_USER`/`OMNIX_SMTP_PASS`；
  - 钉钉：`OMNIX_DINGTALK_WEBHOOK`；飞书：`OMNIX_FEISHU_WEBHOOK`；企业微信：`OMNIX_WECOM_WEBHOOK`；
  - 未配置的渠道跳过并在结果中标记；
- 自动调度仅在 `OMNIX_NOTIFY_ENABLED` 为真（`1`/`true`/`yes`）时启用，每分钟检查一次，在 `OMNIX_NOTIFY_HOUR`（默认 9，允许 0–23）的整点执行；自动发送按 `notification_sent` 表以 `(day, kind=expiry_daily)` 去重；
- webhook 发送超时 10 秒，仅将 HTTP 2xx 视为成功；发送结果不包含完整 webhook URL。

## 8. 资源动作与外部回调

- 动作配置来自 `OMNIX_ACTIONS`（默认 `config/actions.json`）；配置文件不存在时视为未配置动作（不报错），存在但非法时启动失败；
- 动作字段：`id`（唯一）、`name`、`resource_type`、可选 `provider`、`connector`（`deeplink`/`webhook`）、`url_template`、`method`、`headers`、`body_template`；模板占位符仅允许白名单字段（`id`、`name`、`type`、`provider`、`external_id`、`region`、`ip`、`private_ip`）；
- deeplink/webhook 目标 URL 必须为 `http/https` 并通过与云 endpoint 同源的目标地址校验（SSRF 限制）；
- 触发接口 `POST /api/resources/{id}/actions/{actionID}` 需 `resource.list`，动作必须匹配资源类型/provider；
- deeplink 返回 `redirect` 并在 `action_log` 记录；webhook 异步执行，客户端超时 10 秒、不跟随重定向、响应体最多读取 4 KiB，结果写回动作日志；
- 外部系统回调 `POST /action-callbacks/{id}` 接收表单字段 `token`、`status`（仅 `success`/`failed`）与 `reason`；每个动作生成随机回调 token，按常量时间比较，不通过校验返回 403；该路径不受 CSRF 与登录拦截，也不落入 SPA 回退。

## 9. 本地沙盒与 E2E 隔离

- 云沙盒：`make cloud-sandbox`，默认监听 `127.0.0.1:8793`、数据库 `cloud-sandbox.db`；必须显式设置强密码（空值或 `admin123` 拒绝启动）；可通过 `CLOUD_SANDBOX_ADDR`、`CLOUD_SANDBOX_DB`、`CLOUD_SANDBOX_USER`、`CLOUD_SANDBOX_PASSWORD` 覆盖；其 `/mock` 接口无鉴权，仅用于本地；
- E2E 沙盒：`make e2e` 先构建前端，再由 `e2e/start-server.sh` 每次重建 `e2e/.sandbox/`，复制 `web/dist` 与测试动作配置，使用独立 SQLite 数据库与端口（`OMNIX_E2E_PORT` 默认 8791）及固定测试密钥，不触碰开发/生产数据库或真实云服务；
- CA 联调沙盒：`make ca-sandbox` 在临时目录生成本地 X.509 链、SSH CA signer、策略文件与 HTTPS+mTLS 服务，启动 `ca-agent` 并插入待签发请求验证签名回传；依赖本地 `sqlite3`、`python3` 与构建工具；
- 沙盒中使用的密钥/密码仅为本地测试占位值，不得复用到生产或提交真实凭证。
