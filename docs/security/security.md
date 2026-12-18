# Omnix 安全规范

## 1. 安全目标与原则

Omnix 是运维资源台账与操作平台，安全基线遵循：

- 默认拒绝（Default Deny）；
- 最小权限（Least Privilege）；
- 服务端强制认证与授权；
- 身份认证（Authentication）与访问授权（Authorization）分离；
- 不信任客户端提交的用户身份、角色、权限或授权上下文；
- 敏感凭证加密存储、脱敏展示，不进入日志/错误/仓库；
- 外部集成和运维操作（云同步、发布、SSH、AI 诊断、CA 签发）默认限制在明确授权与边界内；
- 敏感操作可审计。

## 2. 身份认证

认证负责确认“请求者是谁”，不负责决定其能访问哪些资源。

- 登录通过 `POST /api/login` 校验用户名和 PBKDF2-SHA256 密码哈希；
- 登录失败统一返回“用户名或密码错误”，不泄露账号是否存在；
- 登录接口受客户端地址与登录标识限速（进程内固定窗口：5 分钟内累计 5 次失败后冷却 5 分钟；默认按 IP 与 IP+用户名两个维度）；
- 仅在配置 `OMNIX_TRUSTED_PROXIES`（IP/CIDR 列表）时信任 `X-Forwarded-For`；否则使用直连地址；
- 认证成功后建立服务端签名的 `omnix_session` Cookie；
- 禁用/删除用户、修改密码或角色后旧会话必须失效（通过 `session_version` 提升与校验实现）；
- 会话 Cookie 丢失、过期、签名无效或版本不匹配一律视为未认证（401）。

## 3. 密码

- 密码使用 `pbkdf2_sha256`（随机盐、100,000 次迭代、32 字节摘要）哈希存储；
- 不明文存储密码，不使用可逆加密；不可通过密码哈希还原原密码；
- 密码长度上限 256 字节，超限拒绝哈希/校验；
- 密码哈希不得出现在日志、API 响应、导出或测试快照；
- 管理员初始化（`init-admin` 或 `OMNIX_ADMIN_PASSWORD` 引导）仅在无管理员时创建，不覆盖既有管理员密码/角色；不再支持命令行参数传递密码，改用环境变量或 stdin；
- 密码长度/复杂度策略变更必须通过 OpenSpec 明确。

## 4. 会话与 CSRF

- 会话 Cookie 名称 `omnix_session`，内容为服务端 `HMAC-SHA256` 签名的载荷（用户名、签发时间、过期时间、`session_version`），默认有效期 12 小时，可通过 `OMNIX_SESSION_TTL` 调整；
- `OMNIX_SECRET` 必须显式设置为非默认安全随机值；缺失或使用默认/占位值时服务拒绝启动；
- CSRF：
  - `omnix_csrf` Cookie 保存随机种子；
  - 服务端使用 `OMNIX_SECRET` 对种子派生令牌；
  - 所有非 GET/HEAD/OPTIONS 请求（包括登录、登出）必须携带匹配的 `X-CSRF-Token` 请求头或 `csrf_token` 表单字段，否则 403 且不执行逻辑；
  - 例外仅为 `/action-callbacks/{id}`（独立回调 token 校验）和 `/api/internal/ca-sign/*`（独立 token/mTLS 认证与限流）；不得让浏览器接口绕过 CSRF；
- Cookie 统一设置 `HttpOnly`、`SameSite=Lax`，HTTPS 请求或可信代理报告 `X-Forwarded-Proto=https` 时设置 `Secure`；
- 令牌、密码、`OMNIX_SECRET` 不得写入 URL、日志或错误消息；
- 会话方案、有效期、撤销与 Cookie 属性变化必须通过 OpenSpec Change。

## 5. 授权模型与概念边界

当前采用 RBAC（无多应用/多租户层级模型）：

- **User**：登录主体；
- **Role**：权限集合载体；
- **Permission**：权限点，含唯一 `code`、名称、类型（`group`/`page`）与可选父权限；
- **Menu/Route**：前端导航和路由展示，不是授权事实来源；
- **Resource（台账资源）**：被管理的服务器/云主机/数据库等业务资产，与“受保护 API 资源”概念不同，不得混用；
- 用户有效权限是其所有绑定角色权限的并集；
- 只有服务端可信数据（会话 + 数据库权限）可参与最终授权决策；不信任客户端提交的 `role`、`role_ids`、`permissions` 等字段；
- 越权授予防护：
  - 创建/更新角色时，调用者不能授予自身不具备的权限；
  - 创建/更新用户时，调用者不能分配会带来超出自身权限范围的角色；
  - 不允许通过请求参数直接授予权限。

## 6. 最后管理员保护

系统必须始终保留至少一个具备 `system.permissions` 权限的用户：

- 删除用户、修改用户角色、删除角色、修改角色权限等路径都必须在服务端检查该不变量；
- 判定与写入必须在同一事务/原子条件更新中完成，防止并发请求同时通过检查后导致管理员锁死；
- 具备 `system.permissions` 的权限点/角色被删除/移除时同样受保护（当前禁止删除 `system.permissions`）；
- 相关校验失败返回 400 可理解错误，不得先执行部分变更。

## 7. 服务端访问控制

每个受保护 API 必须执行：

1. 解析并校验会话（认证）；
2. 加载当前用户与有效权限；
3. 检查权限码（`apiRequirePermission`，多个权限码为任一满足）；
4. 执行对象级范围校验（如工单归属、凭证引用需 `system.credentials`、诊断目标资源必须属于该连接、发布任务资源范围）；
5. 允许或拒绝。

- 未认证返回 401；已认证但无权限返回 403；
- 权限缺失、权限数据异常或无法确认时默认拒绝；
- 前端菜单/路由隐藏只用于展示；直接调用 API 仍由服务端拦截；
- 角色/权限变更立即反映到有效权限（每次请求从数据库加载当前用户与权限），不依赖长期权限缓存。

## 8. 输入、输出与 Web 安全

- 所有输入均视为不可信；JSON 请求体默认限制 1 MiB 并拒绝未知字段；CSV 导入校验 UTF-8、表头与行级数据，错误行原子拒绝；
- 所有 SQL 使用参数化查询；排序/过滤字段使用白名单；
- 防止 XSS：前端不对不可信内容使用 `v-html`；错误和报告输出按文本处理；
- 防止 CSRF（见第 4 节）；
- 错误响应不得暴露 SQL、堆栈、文件路径、密码、令牌或密钥；
- 静态资源由主服务从 `web/dist` 提供；`/api/`、`/action-callbacks/` 不落入 SPA 回退；
- 生产环境应启用 HTTPS/TLS；启用 mTLS 时正确配置 `OMNIX_TLS_CERT_FILE`、`OMNIX_TLS_KEY_FILE`、`OMNIX_CA_CLIENT_CA_FILE`。

## 9. 秘密、密钥与配置

- 必填安全配置：
  - `OMNIX_SECRET`：会话/CSRF 签名密钥；非默认安全随机值；
  - `OMNIX_ENCRYPTION_KEY`：敏感字段加密主密钥；推荐 32 字节随机值的 base64 或 hex；缺失或占位值（如 `change-me`、空、默认）拒绝启动/加密；
- 密钥轮换：通过 `OMNIX_ENCRYPTION_KEY_OLD` 读取存量密文，新写入使用当前主密钥；
- 敏感字段（云账号 secret、发布凭证 secret、诊断连接 secret、模型 API Key）使用 AES-GCM 加密后存储，数据库只保存密文与 nonce；
- 响应只返回脱敏信息：云账号 `secret_mask`/`has_secret`、发布凭证 `secret_mask`、诊断连接 `has_secret`、模型配置 `has_api_key`；
- API Key、AK/SK、私钥、kubeconfig、密码、webhook 完整 URL 与凭证不得写入日志、错误消息、测试快照或仓库；
- 不提交真实 `.env`、`pki/` 目录、证书、私钥、playbook、数据库文件；
- 云沙盒/CA 沙盒密码必须显式设置强值，默认弱密码（如 `admin123`）被拒绝；
- 生产环境不得使用默认/示例密钥；示例配置不得包含真实秘密。

## 10. 云账号、同步与 SSRF 防护

- 云账号 `endpoint` 仅允许 `http://` 或 `https://`，且拒绝包含用户信息（`user@host`）、本地/环回/链路本地/私网/未指定/组播地址；
- 即使 `OMNIX_CLOUD_MODE=sandbox`，仍阻断云元数据地址（`169.254.169.254`、`100.100.100.200`）；
- 配置 endpoint 时同步 HTTP 客户端：
  - 禁止跟随重定向；
  - 设置超时；
  - 响应体限制 1 MiB，超限拒绝；
- 未配置 endpoint 时按 provider 使用真实云 SDK（已支持阿里云 ECS、腾讯云 CVM、AWS EC2）；
- 同步仅按 `(cloud_account_id, external_id)` 更新云侧字段，不覆盖人工维护字段；同步失败不得清空已有资源；
- 手动同步仅允许具备 `resource.manage` 权限的用户显式触发，不自动定时同步；
- 云账号凭证仅通过加密存储并在内部同步时解密使用；日志与响应不得输出明文 AK/SK。

## 11. 发布执行与 SSH CA

- 发布功能受 `release.tasks` 权限保护；引用发布凭证/执行引用凭证的任务额外需要 `system.credentials` 权限；
- 发布凭证支持 SSH（`password`/`private_key`/`ssh_cert`/`ssh_ca_agent`）与 Kubernetes 类型，敏感字段加密；认证类型和元数据必须校验；
- Playbook 文件路径必须限制在允许目录内，拒绝路径穿越；内联 playbook 限制大小；发布日志有大小上限与运行记录保留上限；
- 发布目标限定在任务配置的资源 ID/关联资源集合内，执行外部命令时使用参数化/受限脚本，避免命令注入；
- SSH 认证材料应使用进程内临时文件/内存传递并及时清理，日志不得输出 secret；
- CA agent：
  - 两层密钥体系独立：X.509 mTLS 用于传输认证；SSH CA signer（ed25519）用于签发 SSH 用户/主机证书；
  - CA 私钥仅由内网 `ca-agent` 持有，不部署到 Omnix；Omnix 仅发起签发请求并接收证书；
  - 内部接口 `/api/internal/ca-sign/pull|result` 的认证规则：仅 token、仅 mTLS、或两者同时启用时必须同时满足；均未配置时拒绝；
  - 内部接口按 agent 身份+路径限流（默认每分钟 120，可由 `OMNIX_CA_SIGN_RATE_LIMIT` 配置）；不能在浏览器暴露；
  - 签发策略文件缺失/无效、mode/principal/TTL/requester 不符合策略时 fail-closed 拒绝；
  - CA 私钥、明文 token、证书私钥不得出现在日志、响应或仓库；
  - `sshd -t` 校验失败时不得 reload 或覆盖配置；
- 目标节点 SSH CA 信任配置：
  - 仅读取配置的 CA 公钥（默认 `pki/ssh-ca.pub`，可用 `OMNIX_SSH_CA_PUBKEY_FILE` 覆盖），不读取/返回 CA 私钥；
  - 使用本次请求输入的用户名/密码认证目标主机，写入 `/etc/ssh/omnix_ssh_ca.pub` 并确保 `TrustedUserCAKeys` 配置存在；
  - 配置变更后先执行 `sshd -t`，通过后才 reload sshd；脚本设置 `set -eu`，校验失败立即中止；
  - 仅允许具备 `system.credentials` 权限的用户触发，并逐资源返回结果；失败信息不得包含密码或私钥；
  - 现有部分 SSH 流程（节点信任引导、诊断采集）使用 `InsecureIgnoreHostKey`，属于 MVP 主机密钥校验缺口；生产使用或后续变更应评估引入 known_hosts/主机密钥指纹校验。

## 12. AI 运维诊断

- 诊断连接管理与运行受 `assistant`/`assistant.connection`/`assistant.model`/`assistant.run` 权限控制；
- 诊断只能通过预设只读白名单采集证据：
  - SSH 固定命令：`uname`、`uptime`、`free`/`vm_stat`、`df`、`top`/`ps`、`ss`/`netstat`、`systemctl --failed`、`docker ps`、`dmesg`/系统日志尾部；
  - Kubernetes 使用 `kubectl` 只读查询（nodes/pods/events/deployments），kubeconfig 写临时文件且权限 0600，使用后删除；
- 采集超时由请求上下文限制，采集输出与故障现象在进入模型前脱敏（私钥块、认证头、密码/token/secret/API Key 赋值与参数、带凭据 URL、常见云密钥格式），单个输出截断到 8,000 字节，故障现象限制 2,000 字符；
- 进入模型前不携带密码、私钥、API Key、令牌等凭证；仅将脱敏/截断后的症状、资源上下文与采集输出发送给配置的 OpenAI-compatible 模型；
- 模型请求设置超时，响应体限制 1 MiB；模型输出仅作为诊断建议展示，**不得自动执行修复动作**；
- 诊断运行记录保存证据、报告、模型、状态与错误，失败也可查询；日志/记录不得包含凭证明文；
- 模型 API Key 加密存储，接口仅返回 `has_api_key`；不得在测试中连接真实生产主机或真实模型服务（使用本地 fake HTTP/测试替身）。

## 13. 审计与日志

当前可审计记录包括：

- 资源操作日志（`resource_log`）：资源创建/更新/删除/回收等变更与操作者；
- 工单日志（`ticket_log`）：申请、审批、处理、完成、取消等状态与操作者；
- 外部动作回调日志（`action_log`）：动作调用、状态、结果与关联资源；
- 发布任务运行记录与日志；
- 诊断运行记录（申请者、症状、证据摘要、报告、状态）；
- CA 签发请求记录与内部接口限流/认证结果。

约束：

- 日志必须包含足够的主体、动作、目标、时间与结果信息，但不得记录密码、会话/CSRF 令牌、私钥、AK/SK、明文 secret、API Key 或完整 webhook URL；
- 当前登录成功/失败仅有限速计数，没有独立的持久化登录审计表；若需要完整安全审计覆盖，应通过 OpenSpec Change 设计；
- 审计记录访问受对应权限控制，保留期限按业务与合规要求确定。

## 14. 安全测试与事件处理

- 每项认证、授权或权限管理功能必须提供正向和负向测试；
- 至少覆盖：未登录拒绝、无权限 403、跨主体访问、越权分配角色/权限、最后管理员并发保护、CSRF 缺失拒绝、会话版本失效、敏感字段不泄露、云 endpoint SSRF 拒绝、CA 内部接口未授权拒绝、SSH CA 信任脚本 `sshd -t` 失败行为、诊断目标范围校验；
- 测试使用隔离临时数据库/沙盒与测试替身，不连接真实生产主机、真实云账号或真实模型；
- 发现凭证泄露、越权或安全配置错误时，应优先阻断风险、轮换/撤销受影响密钥与会话，并保留必要证据；不得为了可用性在认证/授权不确定时放行。
