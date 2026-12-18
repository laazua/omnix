# Omnix — AI 开发入口

## 1. 项目定位

Omnix 是运维组自用的资源台账与运维操作平台，统一管理服务器、云主机、数据库等资源，并提供资源检索与 CSV 导入导出、申请/回收工单、云账号与多云同步、RBAC 权限管理、发布任务与日志、AI 运维诊断，以及内网 SSH CA 签发代理与节点信任配置能力。

项目采用规范驱动开发（Specification-Driven Development，SDD），使用 OpenSpec 管理需求、业务规则和系统行为。

## 2. 唯一入口

本文件是 Omnix 项目唯一的项目级 AI 开发入口。AI Agent 开始任何项目任务前，必须先读取本文件。

禁止新增承担同等职责的项目级指令文件，包括嵌套 `AGENTS.md`、`CLAUDE.md` 或其他重复入口。专业规范统一存放于 `docs/`，由本文件索引；现有 `docs/ca-agent.md` 是 CA agent 的专题部署文档，同样由本文件索引。

AI 不得仅凭本文件摘要实施任务；必须根据任务读取对应专业文档和生效中的 OpenSpec 规范。

## OpenSpec 目录约定

本项目 OpenSpec 工作区统一位于 `docs/openspec/`：

- OpenSpec 配置：`docs/openspec/config.yaml`
- 规范目录：`docs/openspec/specs/`
- 变更目录：`docs/openspec/changes/`
- 归档目录：`docs/openspec/changes/archive/`

限制说明：

- 禁止在仓库根目录创建 `openspec/`，也禁止在 `docs/` 下或其他位置创建第二套 OpenSpec 工作区（例如 `docs/specs/openspec/`）；
- `docs/openspec.md` 只是使用说明文档，不是工作区，不得在其中放置 `config.yaml`、`specs/` 或 `changes/`；
- 执行 OpenSpec CLI 命令前必须先进入 `docs/openspec/` 目录（例如 `cd docs/openspec && openspec validate --all --strict`），不得从仓库根目录依赖 CLI 自动发现工作区。

## 3. 规范索引

| 文档 | 职责 |
|---|---|
| `docs/openspec.md` | OpenSpec 工作流、Change 管理、规范编写与校验要求 |
| `docs/architecture.md` | 系统边界、架构、包结构、领域模型和技术选型 |
| `docs/development.md` | 开发流程、环境、配置、分支提交、验证与交付 |
| `docs/integration.md` | 浏览器/API、云同步、发布、CA agent 等外部集成边界 |
| `docs/ca-agent.md` | CA agent 的 PKI/mTLS/SSH 签发部署、配置与排障 |
| `docs/standards/backend.md` | Go 后端编码、分层、数据库与并发规范 |
| `docs/standards/frontend.md` | Vue 3 + TypeScript 前端编码规范 |
| `docs/standards/api.md` | HTTP JSON API 契约、认证与错误语义规范 |
| `docs/standards/database.md` | SQLite/PostgreSQL 双数据库、迁移与数据一致性规范 |
| `docs/security/security.md` | 认证、会话/CSRF、RBAC、密钥、CA 与运维安全要求 |
| `docs/testing/testing.md` | 测试分层、质量门禁与安全回归要求 |
| `docs/openspec/specs/` | 当前生效的业务与系统行为规范 |
| `docs/openspec/changes/` | 提议中或实施中的变更 |
| `docs/openspec/changes/archive/` | 已归档变更 |

## 4. 规范优先级与冲突处理

执行任务时按以下顺序判断：

1. 本文件中的项目级约束；
2. 已批准且生效的 OpenSpec 主规范；
3. 已批准、尚未归档的 OpenSpec Change；
4. `docs/` 中对应的技术、安全和开发规范；
5. 现有代码及测试所体现的实现事实；
6. AI 的推测。

上述顺序不是忽略高优先级规范的理由。若发现规范之间存在实质冲突、需求不明确或缺少必要决策，先说明冲突并请求确认，不得自行创造业务规则。若代码与规范不一致，应报告差异并按任务范围处理，不得默默以代码覆盖规范。

## 5. 技术栈基线

| 层面 | 基线 |
|---|---|
| 后端语言 | Go（版本以 `go.mod` 为准，当前为 Go 1.26.x） |
| HTTP 服务 | Go 标准库 `net/http` + `ServeMux`（无 Gin） |
| 数据访问 | `database/sql`（无 GORM） |
| 数据库 | 默认 SQLite（`modernc.org/sqlite`，纯 Go，无 cgo）；可配置 PostgreSQL（`pgx/v5/stdlib`） |
| 缓存 | 无 Redis；当前使用进程内缓存/状态与数据库持久化 |
| 前端 | Vue 3 + TypeScript + Vite + Vue Router |
| 前端请求 | 集中式 `fetch` 客户端 `web/src/api/client.ts`（无 Axios） |
| 前端状态 | `web/src/store/` 下轻量响应式 store（无 Pinia/Vuex） |
| UI | 自研 Vue 组件 + 统一 CSS 设计 token；CodeMirror YAML 编辑器（无 Element Plus） |
| 测试 | Go `testing`、fuzz、benchmark、race；Playwright 浏览器功能测试 |
| 部署/运行 | 单二进制 `omnix` 提供 API 与 `web/dist` 静态页面；另有 `ca-agent`、`cloud-sandbox`、`omnix-devtool` 命令 |
| 规范 | OpenSpec；当前未维护统一 OpenAPI 文件，API 契约以 OpenSpec 主规范、实现和测试为准 |

未经项目负责人确认，不得擅自替换核心技术栈或引入会显著改变架构的基础设施。具体版本以 `go.mod`、`web/package.json`、`e2e/package.json` 和 lockfile 为准。

## 6. 任务执行流程

每项任务按以下步骤执行：

1. **理解任务**：确认目标、范围、验收条件和涉及领域。
2. **读取规范**：读取本文件，并按任务读取对应 `docs/` 文档和 OpenSpec 主规范。
3. **判断变更类型**：
   - 新增或修改用户可见业务能力、权限行为、API 契约、数据模型、云同步/发布/诊断/SSH CA 安全边界：先创建或更新 OpenSpec Change。
   - 纯文档修正、拼写、格式、无行为影响的维护：可直接处理。
   - 纯技术重构若不改变外部行为，仍需评估是否影响架构、数据或安全规范；必要时先提出设计。
4. **方案确认**：存在未决业务决策、破坏性变更或安全影响时，先说明并取得确认。
5. **实施**：按已确认范围编码，补充或更新测试、迁移、文档与规范状态。
6. **验证**：执行适用的测试、静态检查、构建和 OpenSpec 校验；提交前必须运行 `make e2e`。
7. **同步**：确保实现、测试、文档和 OpenSpec 状态一致。
8. **交付**：报告完成内容、修改文件、验证结果和遗留风险。

详细流程遵循 `docs/development.md` 与 `docs/openspec.md`。

## 7. 分支、提交与 CI 门禁

采用 Trunk-Based + 短生命周期分支：

- `main` 为唯一长期分支，保持可构建/可集成；禁止直推，只通过 PR 合入（远端分支保护强制）。
- 新分支一律基于最新主干创建：`git fetch origin --prune && git switch -c <branch> origin/main`；本地 `main` 落后时不要基于它建分支。
- 分支命名建议：`feat/<slug>`、`fix/<slug>`、`docs/<slug>`、`chore/<slug>`、`hotfix/<slug>`；一个分支聚焦一个 Change/问题。
- 合并方式：Squash merge，保持 `main` 线性历史；合并后删除功能分支。
- 本地提交到新分支，方便远程合并；不要有文件变更就提交。
- 合并后先同步主干：`git switch main && git pull --ff-only`，不复用已合并的分支。
- 推送前自检：`git log --oneline origin/main..HEAD` 中不应包含已被主干吸收的提交。
- PR 报 merge conflicts 时，先判断是否「分支基于了已被 squash 合并的提交」，能自行处理，不要停下来问：
  1. `git fetch origin --prune`
  2. `git cherry origin/main` —— 输出以 `-` 开头的提交是已被主干吸收的
  3. `git rebase --onto origin/main <最后一个被吸收的提交>`，只重放剩余提交
  4. `git push --force-with-lease`（禁止 `--force`）
  5. 复核 `git diff --stat origin/main` 只剩本次改动
- 提交前必须运行 `make e2e`，通过后再提交（CI 不执行前端构建与 E2E）；并按变更范围至少运行 `make fmt vet test`，涉及并发/本次门禁时补 `make race`、`make bench`、`make fuzz`。
- 提交信息准确、原子；不提交构建产物、临时文件、密钥、证书、playbook、本地配置或数据库文件。
- CI 门禁（合入 `main` 前必须全绿，见 `.github/workflows/ci.yml`）：当前仅执行后端 Go 门禁——`make fmt`、`make vet`、`make test`、`make race`、`make fuzz`；`docs/openspec/**` 单路径变更走快速路径。前端构建与 Playwright E2E 由本地 `make e2e` 承担。
- 工作流 action 引用必须固定到不可变 commit SHA；CI 成功不等于可自动合并，合并仍须满足人工审批/保护规则。

## 8. 不可违反的核心约束

1. OpenSpec 是已确认业务需求和系统行为的事实来源。
2. 身份认证（Authentication）与访问授权（Authorization）必须分离；所有受保护接口由服务端执行认证和权限校验。
3. 前端权限判断只用于菜单、路由和交互展示，不构成安全边界；默认拒绝未明确授权的访问。
4. 不信任客户端提交的用户身份、角色、权限或授权上下文；不通过请求参数越权授予权限。
5. 用户、角色、权限点、资源、工单、云账号、发布凭证/任务、诊断连接/运行等概念必须明确区分，不得混用。
6. 用户有效权限是各绑定角色权限的并集；必须防止越权授予，并原子保护至少一个具备 `system.permissions` 的管理员不被移除。
7. 密钥、密码、会话/CSRF 令牌、AK/SK、云凭证、私钥、kubeconfig、模型 API Key 不得写入日志、API 响应、测试快照或仓库；云账号/发布凭证/诊断连接等敏感字段必须加密存储并脱敏展示。
8. `OMNIX_SECRET` 与 `OMNIX_ENCRYPTION_KEY` 必须显式配置为安全非默认值；禁止用默认/占位密钥启动或加密。
9. 所有非只读请求（POST/PUT/PATCH/DELETE，含登录）必须校验 CSRF 令牌；会话/CSRF Cookie 使用 `HttpOnly`、`SameSite=Lax`，HTTPS 下设置 `Secure`；密码或角色等安全敏感变更后旧会话必须失效。
10. 数据库结构变化必须在 `internal/store` 提供可重复执行、同时兼容 SQLite 与 PostgreSQL 的迁移逻辑，保护既有数据；关键状态流转使用事务/原子条件更新。
11. 云账号 endpoint 仅允许 `http/https` 并拒绝本地、环回、链路本地、内网及云元数据地址（仅沙盒模式可放行本地沙盒地址），同步响应体必须限制大小。
12. AI 诊断只能执行预设只读白名单采集并限制超时/输出大小，进入模型前对症状与采集结果脱敏/截断且不携带凭证；不得自动执行修复动作，不得在测试中操作真实主机。
13. 发布/SSH CA 操作必须限定在已授权凭证与目标范围内；SSH CA 信任配置必须通过 `sshd -t` 校验后才能重载，任何响应/日志不得暴露 CA 私钥或凭证明文。
14. 不得未经确认修改已生效的 OpenSpec 业务规范；API/行为变化必须同步规范、测试和文档。
15. 不得声称执行过未实际执行的测试、命令或安全检查；未执行的检查必须明确标记。

详细要求见 `docs/security/security.md`、`docs/standards/` 和 `docs/testing/testing.md`。

## 9. 按任务加载文档

| 任务类型 | 必须读取 |
|---|---|
| 新业务功能 | 本文件、`docs/openspec.md`、相关 OpenSpec 主规范、`docs/development.md` |
| Go 后端 | 本文件、`docs/architecture.md`、`docs/standards/backend.md`；涉及安全/API/数据库时追加对应文档 |
| Vue 前端 | 本文件、`docs/architecture.md`、`docs/standards/frontend.md`；涉及 API/权限时追加 `docs/standards/api.md` 与安全文档 |
| API 设计或修改 | 本文件、`docs/standards/api.md`、相关 OpenSpec 规范、`docs/security/security.md` |
| 数据库设计或修改 | 本文件、`docs/standards/database.md`、`docs/architecture.md`、相关 OpenSpec 规范 |
| 登录、令牌、会话、CSRF | 本文件、`docs/openspec.md`、`docs/security/security.md`、`docs/standards/backend.md`、相关 OpenSpec 规范 |
| RBAC、权限、菜单与路由访问 | 本文件、`docs/openspec.md`、`docs/security/security.md`、`docs/standards/backend.md`、`docs/standards/frontend.md`、相关 OpenSpec 规范 |
| 云账号、多云同步、沙盒/模拟云平台 | 本文件、`docs/architecture.md`、`docs/integration.md`、`docs/standards/api.md`、`docs/security/security.md`、相关 OpenSpec 规范 |
| 发布任务、CA agent、SSH CA 节点信任 | 本文件、`docs/ca-agent.md`、`docs/integration.md`、`docs/security/security.md`、相关 OpenSpec 规范 |
| AI 运维诊断 | 本文件、`docs/security/security.md`、`docs/standards/api.md`、`docs/standards/backend.md`、相关 OpenSpec 规范 |
| 测试 | 本文件、`docs/testing/testing.md`、被测模块对应规范 |
| 架构调整 | 本文件、`docs/architecture.md`、`docs/development.md`；行为变化时追加 OpenSpec 流程 |
| 部署与配置 | 本文件、`docs/architecture.md`、`docs/development.md`、`docs/security/security.md`；涉及 CA 时追加 `docs/ca-agent.md` |
| 文档结构调整 | 本文件、`docs/architecture.md`、`docs/openspec.md`、`README.md`（如涉及用户入口） |

如果文档尚不存在、内容为空或无法读取，必须明确指出，不得假设其中已有规则。

## 10. 完成标准

任务完成前确认：

- 实现满足已确认需求和验收条件；
- 业务行为与 OpenSpec 一致；
- 适用测试、静态检查和构建已执行；
- 权限与安全边界得到验证；
- 数据库迁移、API 契约、文档和 OpenSpec 状态已同步（如适用）；
- OpenSpec 任务状态准确；
- 未完成事项和风险已明确记录。

交付报告至少包含：

1. 实现内容；
2. 涉及的规范或 OpenSpec Change；
3. 修改文件；
4. 执行的测试与检查命令；
5. 实际执行结果；
6. 遗留问题、假设和风险。

不得虚报测试结果，也不得把未完成事项标记为完成。回复使用中文。
