# OpenSpec 使用与变更管理规范

## 1. 目的

OpenSpec 是 Omnix 管理业务需求、系统行为和演进变更的主要机制，用于让需求、设计、实施任务和最终规范保持可追踪。

- OpenSpec 主规范（`specs`）描述当前生效的系统行为；
- Change 描述拟议中的变化及其实施过程；
- 归档记录已完成的变更历史。

## 2. 目录约定

OpenSpec 工作区统一位于 `docs/openspec/`：

```text
docs/openspec/
├── config.yaml
├── specs/
└── changes/
    └── archive/
```

- `config.yaml`：OpenSpec 项目配置与实施上下文；
- `specs/`：当前生效的规范；
- `changes/`：正在提议、评审或实施的变更；
- `changes/archive/`：已完成并归档的变更。

限制：

- 禁止在仓库根目录创建 `openspec/`，也禁止额外创建第二套 OpenSpec 目录（例如 `docs/specs/openspec/`）；
- `docs/openspec.md` 只是本文档，不是 OpenSpec 工作区；
- OpenSpec CLI 不会从仓库根目录自动发现 `docs/openspec/`，执行任何 CLI 命令前必须先进入 `docs/openspec/`（例如 `cd docs/openspec && openspec validate --all --strict`）。目录和文件的具体命名、必需 artifact、schema 规则，以仓库安装的 OpenSpec CLI 版本及其 schema 为准。

## 3. 哪些变化必须创建 Change

以下情况必须先创建 OpenSpec Change：

- 新增或删除用户可见的业务能力；
- 修改登录、会话、CSRF、密码策略等认证行为；
- 修改用户、角色、权限点、菜单或接口授权规则；
- 修改资源台账、工单、云账号、云同步、发布任务、AI 诊断等业务规则；
- 修改 API 的请求、响应、错误语义或兼容性；
- 修改持久化领域模型、关键约束或数据生命周期；
- 修改安全边界（密钥加密、SSRF 限制、CA agent、SSH CA 信任、审计日志等）；
- 其他会改变系统外部可观察行为的变化。

通常可直接处理的事项：

- 拼写、格式和不改变含义的文档修正；
- 不改变行为、数据结构和公共契约的局部重构；
- 注释、日志可读性等无行为影响的维护；
- 不改变 OpenSpec 主规范的开发流程/说明补全。

如果无法判断是否影响外部行为，先创建 Change 或向项目负责人确认。

## 4. 标准工作流

```text
Explore → Propose → Review → Apply → Verify → Sync → Archive
```

项目 AGENTS.md 中对应的对话技能入口为 `/openspec-explore`、`/openspec-propose`、`/openspec-apply-change`、`/openspec-archive-change`；使用前确认当前 CLI/skill 的行为。

### Explore

- 阅读相关主规范、代码和测试；
- 明确问题、用户场景、范围和非目标；
- 找出依赖、风险和未决问题；
- 不在探索阶段擅自修改业务规范。

### Propose

- 使用当前 OpenSpec CLI 创建 Change；
- 按当前 schema 生成必需 artifact；
- 在 proposal 中说明问题、目标、范围和验收标准；
- 在 design 中记录技术方案、关键决策、替代方案和风险（若 schema 要求或项目评审需要）；
- 在 delta specs 中描述新增、修改或移除的行为；
- 将任务拆成可验证的实施步骤。

### Review

评审至少检查：

- 需求是否清晰、可测试；
- 是否与现有主规范冲突；
- 权限与安全边界是否明确；
- API 和数据结构是否兼容；
- 是否涉及迁移、回滚和审计；
- 测试是否覆盖成功、失败、越权和并发场景；
- 是否存在未决决策。

未通过评审的 Change 不得作为实施依据。

### Apply

- 严格按已批准 Change 实施；
- 不擅自扩大范围；
- 任务完成后及时更新任务状态；
- 发现需求与实现条件不符时暂停相关部分并反馈。

### Verify

- 执行 Change 对应测试；
- 执行适用的单元、集成、API、前端构建、E2E 和安全测试；
- 涉及数据库时验证 SQLite 与 PostgreSQL 兼容性；
- 运行当前 CLI 支持的 OpenSpec 校验命令；
- 核对实现、测试和规范是否一致。

### Sync

- 将确认后的行为同步到主规范；
- 更新相关技术文档与测试；
- 确保主规范表达当前系统行为，而非仅保留变更提案。

### Archive

- 只有在实现、验证和规范同步完成后才归档；
- 使用当前 CLI 支持的归档命令；
- 不手工猜测归档目录命名或命令参数；
- 归档后检查主规范和变更历史完整性。

## 5. Change 内容要求

具体 artifact 由项目采用的 OpenSpec schema 决定。通常需要表达以下信息：

### Proposal

- 背景与问题；
- 目标；
- 范围与非目标；
- 用户场景；
- 验收标准；
- 依赖与风险。

### Design

- 领域和模块影响；
- 关键技术决策（含 GoF 设计模式选型理由与替代方案）；
- API、数据库、安全、SSH CA/发布等影响；
- 替代方案与取舍；
- 迁移、兼容和回滚考虑；
- 热点路径的效率考量。

### Tasks

- 可执行、可验证的任务清单；
- 按依赖关系排序；
- 包含测试、文档和规范同步任务；
- 不将未执行的任务标记为完成。

### Delta Specs

使用当前 schema 规定的格式表达行为变化。每条需求应尽量具有明确、可验证的场景和结果。不要把实现细节误写成用户可观察的业务要求。

## 6. 规范编写原则

- 使用明确、无歧义的规范性语言；
- 区分 MUST、SHOULD 和 MAY 的强制程度；
- 每条行为要求应尽量可测试；
- 描述系统应做什么，而不是过早限定内部代码结构；
- 明确拒绝条件和边界场景；
- 对授权行为说明主体、资源、动作、范围和拒绝结果；
- 避免重复定义同一业务规则；
- 变更现有规则时说明替代或废弃关系。

## 7. CLI 使用原则

OpenSpec CLI 的命令和参数可能随版本变化。以下命令均须在 `docs/openspec/` 下执行（仓库根目录不会自动发现工作区）。执行前先检查项目实际安装版本和帮助：

```bash
cd docs/openspec
openspec --version
openspec --help
openspec list --json
```

常用流程命令以本地 CLI 帮助为准，例如（同样在 `docs/openspec/` 下执行）：

```bash
openspec new change <name>
openspec status --change <name>
openspec validate <name> --strict
openspec archive <name> -y
```

不要将未经本地 CLI 验证的命令写入自动化脚本。校验失败必须修复，不能通过删除必要规范或绕过校验来获得表面通过。

## 8. 配置约束

`docs/openspec/config.yaml` 应只包含当前 OpenSpec schema 支持的配置字段（例如当前 CLI 2.3.0 支持 `schema`、`context` 与 `operations.<operation>.guidance`）。新增或修改配置前先检查本地 CLI/schema 行为并运行校验；未知字段告警或校验失败必须按当前 CLI 规则处理，不得凭记忆臆造字段。

## 9. 完成定义

一个 Change 只有满足以下条件才可视为完成：

- 需求与验收标准已确认；
- 实施任务已完成，或剩余项已明确说明；
- 自动化测试和必要人工验证已完成；
- 安全和兼容性影响已检查；
- 主规范、API 契约/测试和技术文档已同步；
- OpenSpec 校验通过；
- 变更已按当前工具流程归档。

不得仅因为代码已经合并就将 Change 视为完成。
