# Omnix 系统架构规范

## 1. 项目定位

Omnix 是运维组自用的资源台账与运维操作平台。它统一维护服务器、云主机、数据库等资源，并提供：

- 资源检索、筛选、CSV 导入导出与操作日志；
- 资源申请、审批、分配、回收与工单日志；
- 云账号管理与阿里云/腾讯云/AWS 多云资源同步（含本地沙盒 endpoint）；
- RBAC 用户、角色、权限点管理与会话/CSRF 安全；
- 发布凭证、Ansible 主机/Kubernetes 发布任务及日志；
- 基于只读证据采集与 OpenAI-compatible 模型的 AI 运维诊断；
- SSH CA agent 的 X.509 mTLS 传输信任链与 SSH 证书签发，以及目标节点 SSH CA 信任配置。

Omnix 不承担通用 IAM/IDaaS 平台职责，也不替代业务应用自身的业务数据管理。

## 2. 架构目标

- 统一资源台账和运维操作入口；
- 权限规则在服务端集中、可验证；
- 本地开发简单（默认 SQLite、单二进制），同时支持 PostgreSQL 部署；
- 前后端产物由统一 `Makefile` 构建，E2E 在隔离沙盒运行；
- 密钥与敏感凭证加密存储、脱敏展示；
- 云同步、发布、诊断、SSH CA 等高风险能力默认拒绝、可审计；
- 模块边界清晰，便于演进。

## 3. 非目标与边界

当前不默认包含：

- 通用 IAM/SSO/OIDC 身份联邦平台能力；
- 自建复杂规则引擎或通用微服务平台；
- 用前端隐藏菜单替代服务端授权；
- 直接自动执行 AI 诊断给出的修复动作；
- 在测试/开发流程中操作真实生产主机、真实云账号或生产数据库；
- 将 Redis、消息队列、Gin/GORM 等未采用组件引入为默认基线。

需要这些能力时，通过 OpenSpec 评估并逐步引入。

## 4. 技术架构基线

| 层面 | 基线 |
|---|---|
| 后端语言 | Go（版本以 `go.mod` 为准，当前 Go 1.26.x） |
| HTTP 服务 | 标准库 `net/http` + `ServeMux` 路由模式 |
| 数据访问 | `database/sql`；无 ORM |
| 默认数据库 | SQLite（`modernc.org/sqlite`，纯 Go，无 cgo） |
| 可选数据库 | PostgreSQL（`pgx/v5/stdlib`，通过 `OMNIX_DB_DRIVER=postgres` 与 `OMNIX_DB_DSN` 选择） |
| 缓存 | 无 Redis；使用数据库与进程内状态 |
| 配置 | 环境变量 + `OMNIX_ENV_FILE`（默认 `.env`） |
| 前端 | Vue 3 + TypeScript + Vite + Vue Router |
| 前端请求 | `fetch` 封装在 `web/src/api/client.ts` |
| 前端状态 | `web/src/store/` 下轻量 `reactive` store |
| UI/编辑器 | 自研组件与 CSS 设计 token；CodeMirror YAML 编辑器 |
| 测试 | Go `testing`、fuzz、benchmark、race；Playwright E2E |
| 规范 | OpenSpec；当前未维护统一 OpenAPI 文件 |

具体依赖版本必须由 `go.mod`、`web/package.json`、`web/package-lock.json`、`e2e/package.json`、`e2e/package-lock.json` 确定。

## 5. 部署形态与运行组件

系统由多个可执行入口组成：

| 入口 | 职责 |
|---|---|
| `cmd/omnix` | 主服务：加载配置、初始化数据库/管理员、启动 HTTP(S) 服务、提供 API 与 `web/dist` SPA 页面 |
| `cmd/ca-agent` | 内网 CA 代理：离线 PKI 初始化/签发/校验工具；`serve` 出站轮询 Omnix 签发请求并返回结果 |
| `cmd/cloud-sandbox` | 独立模拟云平台控制台：阿里云/腾讯云/AWS mock 实例与 mock API，供本地 endpoint 同步联调 |
| `cmd/omnix-devtool` | 开发辅助 CLI：资源域数据重置等仅开发用途工具 |

主服务运行形态为单进程：Go 后端 + 构建后的 `web/dist` 静态资源；数据库默认为本地 SQLite 文件，可切换 PostgreSQL。浏览器页面通过同源 `/api/*` 访问后端。

## 6. 后端分层与包职责

按当前代码规模采用清晰、不过度抽象的分层：

| 包/目录 | 职责 |
|---|---|
| `cmd/*` | 进程入口、参数解析、启动装配 |
| `internal/app` | 启动流程、`.env` 加载、配置校验、HTTP 服务器与 TLS/mTLS 配置 |
| `internal/httpapi` | HTTP 路由、请求/响应、会话、CSRF、权限校验、资源/工单/云账号/发布/诊断 API、CA 内部接口、操作回调 |
| `internal/domain` | 领域模型、资源字段校验、工单/资源状态常量、RBAC/权限规则、发布领域类型 |
| `internal/store` | SQL 持久化、事务、启动兼容迁移、种子数据、密码哈希、加密/解密、复杂查询与 upsert |
| `internal/cloud` | 云厂商 Provider 接口与注册表、阿里云/腾讯云/AWS 适配、endpoint/sandbox 数据获取、同步汇总 |
| `internal/cloudsandbox` | 模拟云平台服务端、会话、实例存储 |
| `internal/caagent` | X.509 PKI 生成/校验、SSH CA 密钥与证书签发、策略引擎、出站 worker |
| `internal/sshauth` | SSH 认证器构造、SSH 证书/密钥拆分、节点 SSH CA 信任安装 |
| `internal/releaseexec` | Ansible/Kubernetes 发布执行、日志采集与任务运行记录保留 |
| `internal/diagnosis` | 诊断只读采集与 OpenAI-compatible 模型调用 |
| `internal/notify` | 到期汇总提醒、渠道发送、定时调度与发送去重 |

依赖方向应保持单向：

- `domain` 不依赖 `httpapi`、`store` 或其他基础设施实现；
- `store` 可依赖 `domain`，不依赖 HTTP 层；
- `httpapi` 可依赖 `store`、`domain`、`cloud`、`releaseexec` 等业务能力，但不把 HTTP 请求对象传入领域层；
- 能力包（云同步、发布执行、CA agent、诊断、通知）通过明确接口协作，避免循环依赖；
- 启动装配集中在 `internal/app` 与 `cmd/*`，避免在业务代码中随意创建全局连接或启动 goroutine。

分层名称可随实际结构微调，但不得破坏依赖方向。

## 7. 前端结构

前端位于 `web/src/`：

- `api/client.ts`：同源 `fetch` 封装、CSRF 头注入、错误抛出与 API 方法聚合；
- `store/`：`auth`（当前用户与权限判断）与 `ui`（Toast/确认弹窗）等轻量响应式状态；
- `router/index.ts`：路由表、`meta.permission` 权限标记与导航守卫；
- `views/`：资源、工单、用户/角色/权限、云账号、发布、诊断等页面；
- `components/`：抽屉、确认框、分页、资源选择器、YAML 编辑器、Toast 等通用组件；
- `styles/` 与 `style.css`：设计 token、基础/布局/登录样式。

前端权限只用于展示与交互体验；所有受保护操作仍由后端校验。前端构建产物 `web/dist` 由 Makefile 产出，主服务运行时从 `web/dist` 文件系统目录提供静态资源（可用 `OMNIX_WEB_DIST` 覆盖，非 `go:embed` 嵌入），构建产物不提交到仓库。

## 8. 核心领域概念

以下是概念边界，不代表最终数据库表结构；具体行为和字段约束以 OpenSpec 主规范和实现为准。

| 概念 | 含义 |
|---|---|
| Resource | 资源台账记录：物理服务器、云主机、数据库等，含归属、状态、到期、成本、标签、云身份等 |
| ResourceLog / ActionLog | 资源变更日志与外部操作/回调审计记录（只追加） |
| Ticket | 资源申请或回收工单，含申请人、状态、审批/处理、驳回原因与关联资源 |
| User / Role / Permission | 登录用户、角色、权限点；用户通过多角色获得权限并集，权限点区分 `group`/`page` |
| CloudAccount | 云厂商账号配置（`aliyun`/`tencent`/`aws`）、加密 AK/SK、区域、可选 endpoint、启用状态 |
| ReleaseCredential | 发布/诊断使用的认证凭证（SSH/Kubernetes 等），敏感 secret 加密存储与脱敏展示 |
| ReleaseTask / ReleaseTaskRun | 发布任务（Ansible 主机或 Kubernetes）及每次运行的日志/状态记录 |
| ReleaseSignRequest | SSH CA 动态签发请求与结果、状态和过期信息 |
| DiagnosisConnection / DiagnosisRun | 诊断连接与诊断运行记录（含证据摘要、报告、模型标识、错误等） |
| Action | 资源可执行的外部动作配置：深链跳转或 webhook，带目标校验与回调审计 |

必须避免混淆：

- 登录成功不代表拥有任意权限；
- 菜单/路由隐藏不代表后端 API 已授权；
- 资源状态（空闲/在用/维护中/已回收）与工单状态是不同生命周期；
- 云账号同步只更新云侧字段，不覆盖人工维护字段；
- 角色是权限集合载体，权限点不是前端路由名称本身；
- 前端传入的角色、权限、用户身份不能作为授权事实来源。

## 9. 认证、会话与授权边界

认证负责确认请求者身份；授权负责判断主体是否可以执行目标操作。

当前实现基线：

1. 登录通过用户名/密码校验后建立服务端签名的会话 Cookie（`HMAC-SHA256`）；
2. 会话包含用户名、签发/过期时间、用户 `session_version`；过期、被篡改、用户不存在或版本不匹配时拒绝；
3. 密码、角色、账号状态等安全敏感变更会提升版本使旧会话失效；
4. 写请求（非 GET/HEAD）必须携带与访客种子绑定的 CSRF 令牌，校验失败返回 403 且不执行逻辑；
5. 后端以权限码检查受保护接口，用户有效权限为所有绑定角色权限的并集；
6. 角色/用户管理防止调用者授予自身不具备的权限，并原子保护至少一个具备 `system.permissions` 的管理员；
7. 未认证返回 401，已认证但无权限返回 403；未明确授权时默认拒绝；
8. 登录失败按客户端地址/登录标识限速，仅在配置 `OMNIX_TRUSTED_PROXIES` 时信任转发头地址。

详细安全约束见 `docs/security/security.md`。

## 10. 云同步、沙盒与外部集成

- 云账号按 Provider 注册表选择适配器：`aliyun`（ECS）、`tencent`（CVM）、`aws`（EC2）；
- 未配置 endpoint 时走真实云 SDK；配置 endpoint 时从 `http/https` endpoint 拉取实例，并限制响应体大小；
- 非沙盒模式下 endpoint 拒绝指向本地/环回/链路本地/内网/云元数据地址；沙盒模式仅允许本地沙盒地址；
- 资源同步按 `(cloud_account_id, external_id)` upsert，仅更新云侧字段，保留 owner/department/业务系统/成本/标签/备注/回收时间等本地字段；
- 手动同步由具备 `resource.manage` 的用户显式触发，可指定单个云账号或同步全部启用账号；不自动定时同步；
- 本地沙盒模式使用独立 provider 注册表；模拟云平台使用独立数据库/端口，与 Omnix 数据隔离；
- CA agent 通过内部接口与 Omnix 交互，详见 `docs/ca-agent.md` 与 `docs/integration.md`。

## 11. 发布执行与 SSH CA 安全

- 发布凭证支持 SSH 多种认证方式与 Kubernetes 配置，敏感 secret 加密存储；接口只返回脱敏信息；
- 发布任务类型为 `ansible_host` 或 `kubernetes`，由 `releaseexec` 执行并写入运行日志；引用凭证需要具备相应权限；
- 保留最近 N 次运行记录（可配置），执行日志有大小限制；
- `ca-agent` 负责离线 Root/Intermediate PKI、mTLS 客户端身份、SSH CA signer 密钥与策略签发；策略文件缺失或无效时 fail-closed；
- Omnix 内部签发接口同时支持 token 与/或 mTLS，按配置校验并限流；不向浏览器暴露；
- 节点 SSH CA 信任配置只读取配置的 CA 公钥（默认 `pki/ssh-ca.pub`），使用本次输入的用户名/密码登录目标主机，写入 `/etc/ssh/omnix_ssh_ca.pub` 并确保 `TrustedUserCAKeys` 配置，`sshd -t` 通过后才 reload；
- 任何日志/响应不得暴露 CA 私钥或明文凭证。

## 12. 数据与缓存

- SQLite 与 PostgreSQL 都是受支持持久化方式，SQL 与 schema 必须保持双数据库兼容；
- 当前 schema 初始化/兼容迁移在 `internal/store` 启动流程中执行，迁移必须幂等并保护既有数据；
- 事务边界由业务操作明确控制；工单审批/分配/回收、最后管理员保护等关键并发路径使用原子条件更新；
- 敏感字段（云账号 secret、发布凭证 secret、诊断连接 secret/模型 API Key 等）通过 `OMNIX_ENCRYPTION_KEY` 加密后存储，支持 `OMNIX_ENCRYPTION_KEY_OLD` 轮换读取存量密文；
- 不使用 Redis 作为授权或持久化事实来源；进程内缓存/状态不是跨实例数据一致性依据；
- 资源/工单/操作/发布/诊断/签发日志按业务要求保留与访问控制，敏感信息不得写入日志。

## 13. 安全与可观测性

- 服务端鉴权、默认拒绝、最小权限；
- 会话/CSRF 安全属性与 HTTPS/TLS/mTLS 配置校验；
- 输入大小限制、密码长度限制、登录限速、参数化 SQL、SSRF 目标校验与响应体上限；
- 结构化/上下文日志与错误返回不得泄露密码、完整令牌、私钥、AK/SK 或其他秘密；
- 资源变更、工单、操作、发布、诊断、CA 签发等关键操作可审计；
- 测试只使用隔离沙盒/测试数据库，不操作真实主机和生产数据。

详细要求见 `docs/security/security.md`。

## 14. 架构演进

任何跨模块大改、引入新基础设施（消息队列、缓存、微服务、策略引擎、身份联邦等）、替换核心依赖或改变发布/CA 信任模型，都应先评估真实需求、运维成本、安全边界与数据一致性，并通过必要的设计评审及 OpenSpec Change 管理。
