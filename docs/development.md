# 开发流程与工程约定

## 1. 总则

所有开发以 `AGENTS.md` 为入口，以 OpenSpec 主规范作为已确认业务行为依据。开发者和 AI 应先理解现有仓库，再决定新增文件或调整结构，禁止假设项目代码已经采用某种目录布局。

## 2. 开始任务前

1. 阅读 `AGENTS.md`；
2. 确认任务目标、边界和验收标准；
3. 查看相关 OpenSpec 主规范、未完成 Change、代码和测试；
4. 读取对应技术规范（见 `AGENTS.md` 的规范索引与按任务加载文档表）；
5. 检查工作区状态，避免覆盖他人未提交修改；
6. 对不明确的业务行为、安全影响或破坏性变更先提出问题。

## 3. 开发环境

准备与仓库版本匹配的工具：

- Go 1.26+（以 `go.mod` 为准）；
- Node.js 20+ 与 npm（前端与 E2E）；
- Chromium（首次运行 Playwright E2E 前安装）；
- OpenSpec CLI（版本以项目约定为准）；
- PostgreSQL（仅在验证 PostgreSQL 兼容性时需要；开发默认 SQLite，无需外部数据库）。

常用命令以 `Makefile` 为准，先查看 `make help`：

```bash
make build        # 构建 web/dist 与后端 ./omnix
make dev          # 启动后端 :8000 + 前端开发服务器 :5173
make web          # 仅构建前端（含 vue-tsc 类型检查）
make backend      # 仅构建后端
make test         # go test ./...
make fmt          # gofmt 检查
make vet          # go vet ./...
make race         # go test -race ./...
make bench        # benchmark（当前 Makefile 目标包存在偏差，见 docs/testing/testing.md 第 4 节）
make fuzz         # fuzz smoke（当前 Makefile 目标包存在偏差，见 docs/testing/testing.md 第 4 节）
make e2e          # 构建前端并运行 Playwright E2E
make ca-agent     # 构建 ca-agent
make ca-sandbox   # 本地 CA mTLS/签发联调沙盒
make cloud-sandbox # 启动独立模拟云平台
make clean        # 清理构建产物
```

E2E 首次准备与说明见 `e2e/README.md`：

```bash
cd e2e
npm ci
npx playwright install chromium
```

具体启动方式、环境变量与沙盒说明见 `README.md`、`docs/ca-agent.md` 和 `docs/integration.md`。

## 4. 配置管理

- 配置通过环境变量或受版本控制的非敏感配置文件提供；配置优先级为进程环境变量 > `.env` > 代码默认值；
- `.env.example` 只包含变量名和示例占位值；
- `.env`、密钥、证书、私钥/公钥目录（如 `pki/`）、playbook（`playbooks/`）、本地数据库文件（`*.db`、`*.db-shm`、`*.db-wal`）不得提交；
- `OMNIX_SECRET` 与 `OMNIX_ENCRYPTION_KEY` 必须显式配置为安全非默认值；启动时应校验并拒绝缺失或已知占位密钥；
- 管理员引导变量 `OMNIX_ADMIN_USER` / `OMNIX_ADMIN_PASSWORD` 仅用于首次引导创建管理员，已有管理员时不得覆盖密码/角色；
- 区分开发、测试和生产配置；测试使用独立沙盒数据库/端口，不连接生产数据库或真实主机；
- 生产环境启用 HTTPS/TLS 或可信代理时正确配置 `OMNIX_TRUSTED_PROXIES`、`OMNIX_TLS_CERT_FILE`/`OMNIX_TLS_KEY_FILE` 及可选 mTLS CA；
- 不允许生产环境依赖默认弱口令、默认会话密钥或开发加密密钥。

## 5. 目录与模块

- 入口位于 `cmd/`；业务代码位于 `internal/`；仓库根目录不放业务 Go 源码；
- 目录结构应反映职责和依赖边界；
- 不为预想中的未来需求提前创建大量空模块；
- 共享代码必须确实存在复用场景；
- 禁止循环依赖；
- 新增顶层目录或核心模块时更新 `docs/architecture.md` 与相关 OpenSpec 规范；
- 保持 `Makefile` 为统一构建与测试入口，不新增绕开它的重复命令链。

## 6. OpenSpec 流程

涉及业务行为、权限规则、API 契约、数据模型、云同步、发布、诊断或 SSH CA 安全边界的变更，必须按 `docs/openspec.md` 创建、评审、实施、验证和归档 Change。

纯维护任务可以直接执行，但若实施过程中发现行为变化，应暂停并补充 Change。

## 7. 编码与依赖

- 遵循 `docs/standards/` 对应规范；
- 优先使用已有依赖、标准库和项目封装；
- 新增依赖前说明必要性、维护状态、安全风险和替代方案；
- 不引入功能重叠的依赖；不未经确认引入 Gin/GORM/Redis 等与当前架构不一致的基础设施；
- 锁定前端依赖版本并提交 lockfile（`web/package-lock.json`、`e2e/package-lock.json`）；
- Go 依赖变更应同步更新 `go.mod` 和 `go.sum`；
- 代码实现根据具体场景选择最合适的 GoF 设计模式，避免过度抽象和冗余代码；热点路径以 benchmark 评估效率。

## 8. 数据库变更

- 当前支持 SQLite 与 PostgreSQL，任何 schema/SQL 变化必须保持双数据库兼容；
- 数据库初始化与兼容迁移在 `internal/store` 中实现，迁移必须可重复执行、可审查，并保护既有数据；
- 不在迁移中隐式删除/破坏已有业务数据；对不可逆或高风险迁移提供备份与恢复方案；
- 关键状态转换和并发保护使用事务/原子条件更新；
- 对表变更评估锁、耗时和兼容性，并补充相应测试；
- 生产数据修复必须有明确方案、审计和备份策略。

详见 `docs/standards/database.md`。

## 9. API 变更

- API 请求、响应、错误语义变化同步更新相关 OpenSpec 规范与测试；
- 评估旧客户端兼容性；对破坏性变更提供迁移/版本方案；
- 认证、授权、CSRF 行为变化必须更新 OpenSpec；
- 当前未维护统一 OpenAPI 文件；如未来引入，需同步更新并纳入工作流；
- 详见 `docs/standards/api.md`。

## 10. 分支与提交

采用 Trunk-Based + 短生命周期分支：

- `main` 为唯一长期分支，禁止直推，只通过 PR 合入；
- 新分支基于最新主干创建：`git fetch origin --prune && git switch -c <branch> origin/main`；本地 `main` 落后时不要基于它建分支；
- 合并后同步主干：`git switch main && git pull --ff-only`，不复用已合并分支；
- 本地提交到新分支，方便远程合并；不要有文件变更就提交；
- 一次提交尽量聚焦一个逻辑变更，提交信息准确；
- 不提交构建产物、临时文件、密钥、证书、playbook 和本地配置/数据库；
- 合并方式为 Squash merge，合并后删除功能分支；
- 推送前用 `git log --oneline origin/main..HEAD` 自检不含已被主干吸收的提交；
- PR 报 merge conflicts 时按 `AGENTS.md` 中的 squash 分支冲突处理步骤执行。

## 11. 本地验证

按变更范围执行：

- Go 格式化、静态检查、单元/集成测试；
- 涉及并发或竞态风险时执行 `make race`；
- 涉及热点路径时执行 `make bench` 并记录前后结果；
- 涉及解析/输入边界或 fuzz 基线时执行 `make fuzz`；
- 涉及前端或用户流程时先构建并通过 `make e2e`；
- 涉及数据库时验证 SQLite/PostgreSQL 兼容与迁移；
- 涉及权限、会话、CSRF、密钥、SSRF、CA/SSH 时补充允许与拒绝场景测试；
- 运行 OpenSpec 校验（如涉及规范/变更）。

**提交前必须运行 `make e2e`，通过后再提交**（CI 仅运行后端 Go 门禁，不执行前端构建与 E2E）。命令必须以仓库实际脚本和工具版本为准。没有执行的检查应标记为“未执行”，不得写成通过。

## 12. CI/CD

`.github/workflows/ci.yml` 当前门禁：

- `docs/openspec/**` 单路径变更走快速通过路径（`workflow_dispatch` 除外）；
- 其余变更执行后端 Go 门禁：`make fmt`、`make vet`、`make test`、`make race`、`make fuzz`；
- 不安装 Node/Chromium、不构建前端、不运行 Playwright E2E；
- 工作流 action 引用固定到 commit SHA；
- CI 成功不等于自动合并，合并仍须满足人工审批/仓库保护规则。

前端与 E2E 验证在本地通过 `make e2e` 完成。

## 13. 任务交付

交付报告包括：

1. 完成内容；
2. 涉及的规范或 OpenSpec Change；
3. 修改文件；
4. 执行的命令及实际结果；
5. 未执行的检查；
6. 风险、假设和后续工作。

不得虚报测试结果或把未完成事项标记为完成。

## 14. 文档维护

代码、OpenSpec、测试和技术文档应保持一致。新增核心模块、架构边界、开发命令或安全约束时，应同步更新 `AGENTS.md` 索引指向的对应文档。
