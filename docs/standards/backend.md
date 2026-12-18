# Go 后端编码规范

## 1. 基本原则

- 使用 Go 官方惯例和 `gofmt`；
- 保持代码简单、显式、可测试；
- 优先组合而非复杂继承式抽象；
- 业务规则放在合适的领域/存储或应用能力层；
- Handler 不承载复杂业务逻辑；
- 跨层依赖通过接口定义契约，由调用方按最小能力定义接口；不为单纯追求分层而创建无意义接口；
- 当前技术栈为 Go 标准库 `net/http` + `database/sql`，不使用 Gin、GORM、Redis；未经验证不得引入这些依赖或相关风格。

## 2. 包与依赖

- 包名简短、全小写、有明确职责；
- 避免 `common`、`base`、`utils` 成为无边界大杂烩；
- 避免循环依赖；
- 依赖方向保持单向：
  - `internal/domain`：领域模型、校验与 RBAC 规则，不依赖 HTTP、存储或外部适配器；
  - `internal/store`：持久化、事务、迁移、加密与查询封装，可依赖 `domain`；
  - `internal/httpapi`：HTTP 输入输出、路由、会话/CSRF/权限校验与能力编排，可依赖 `store`/`domain` 及各能力包；
  - `internal/cloud`、`internal/diagnosis`、`internal/releaseexec`、`internal/caagent`、`internal/sshauth`、`internal/notify`、`internal/cloudsandbox`：按能力边界实现，通过明确接口协作；
  - `internal/app`、`cmd/*`：配置加载、依赖装配、启动与退出。
- 不在业务代码中绕过 `store` 直接创建数据库连接或散落裸 SQL。

## 3. 分层职责

### Handler / Transport（`internal/httpapi`）

负责 HTTP 路由、参数/请求体解析、输入校验调用、认证上下文提取、CSRF/RBAC 检查、权限范围校验和响应映射。不得直接拼接复杂 SQL、实现核心业务规则或把 HTTP 请求对象传入领域层。

新增接口时应：

- 在 `internal/httpapi` 注册 `METHOD /path` 路由；
- 使用现有 `readJSON`/`writeJSON`/`writeAPIError`/`parseIDParam` 等辅助函数保持大小限制与错误格式一致；
- 明确权限码并调用权限检查（如 `apiRequirePermission`）；需要对象级范围校验时显式检查；
- 写请求依赖统一 CSRF 中间件，不在单个 Handler 中绕过；
- 对用户/角色/凭证/云账号等敏感响应做脱敏。

### 业务能力层

- `internal/cloud`：Provider 注册与厂商标配器、实例发现、同步汇总和 upsert 编排；
- `internal/releaseexec`：Ansible/Kubernetes 任务执行、输出采集、日志截断与运行记录；
- `internal/diagnosis`：只读证据采集、脱敏/截断与模型调用；
- `internal/caagent`：PKI、SSH 签发密钥、策略引擎、出站 worker；
- `internal/sshauth`：SSH 认证器构造、证书/密钥拆分、目标节点 CA 信任配置；
- `internal/notify`：到期判断、渠道发送、调度与去重。

能力层用明确输入/输出结构表达行为；涉及外部 I/O 的操作必须可取消、有超时/大小上限或有界重试。

### Domain（`internal/domain`）

负责领域模型、状态常量、输入清洗/校验、工单与 RBAC 规则等不变量。不得依赖 HTTP/存储细节。公开行为修改需先有 OpenSpec 依据。

### Repository / Store（`internal/store`）

负责参数化 SQL、事务、原子条件更新、兼容迁移、种子数据、加密/解密与查询封装。避免把数据库内部行/错误细节泄露到 API 响应。

### Infrastructure / Startup（`internal/app`、`cmd/*`）

负责配置与环境加载、数据库初始化、HTTP/TLS/mTLS 服务器装配、进程生命周期。启动时对关键配置做显式校验并给出可理解错误。

## 4. 类型与数据对象

- 区分领域模型、数据库访问结构与 API 响应结构；
- 不直接将包含密码哈希、会话版本、密文/密钥的数据库结构作为 API 响应；
- 对外输入做显式校验（现有 `domain.Validate*`、`store.Validate*` 或等价校验）；
- 新增复杂 API 优先使用明确字段的结构体；现有代码中 map 形式的兼容路径不应扩散到新的核心契约；
- 使用明确常量/类型表达状态和类型（如资源状态、工单状态、Provider、凭证类型），禁止含义不明的自由文本；
- 时间统一使用 UTC；当前存储/日志时间格式以 `domain.Now()`（RFC3339）等现有约定为准。

## 5. 错误处理

- 错误应保留必要上下文，不静默忽略错误返回值；
- 不向客户端返回 SQL、堆栈、密钥、文件路径或内部实现细节；
- 输入校验错误返回 4xx（如 400/403/404/409），未预期内部错误返回 500；
- 统一通过现有响应辅助函数映射错误；业务校验错误优先使用领域错误类型，不以字符串匹配作为主要分类方式；
- 仅在能补充上下文或处理错误时包装错误；
- 日志/错误信息不得泄露密码、令牌、密钥、私钥或完整敏感配置。

## 6. Context、并发与超时

- 请求链路和外部调用使用 `context.Context` 传递取消与截止时间；
- 外部 I/O（HTTP、SSH、云 API、模型调用、命令执行）必须设置合理超时与响应/输出大小上限；
- goroutine 必须有明确生命周期和退出条件，避免泄漏、无界 goroutine 和无界队列；
- 共享状态必须使用互斥锁、原子操作或其他并发安全机制；
- 任务/工单/最后管理员保护等并发敏感路径必须使用事务加条件更新保证原子性，并补充竞态测试；
- 修改并发路径后运行 `make race`，必要时补充 `make fuzz`/benchmark 证据。

## 7. 数据库与事务

- 所有业务 SQL 集中在 `internal/store` 或明确的数据适配层；
- 必须使用参数化查询，禁止拼接用户输入到 SQL；
- 所有新增/修改 SQL 必须同时兼容 SQLite 与 PostgreSQL（注意占位符、类型、自增/identity、`ON CONFLICT`、SQLite 大小写/函数差异）；
- 事务边界由用例/存储操作明确控制；同一原子业务写入放在同一事务；
- 避免在长事务中执行不必要的远程网络调用；
- 关键状态转换必须基于当前状态做原子条件更新（如工单审批/分配/回收、删除资源前校验未完成工单、最后管理员保护）；
- 查询应考虑索引、分页和 N+1；为热点路径的筛选/导入导出/同步 upsert 提供 benchmark 基线；
- schema/兼容迁移必须幂等、可重复执行并保护既有数据，详见 `docs/standards/database.md`。

## 8. HTTP 服务

- 使用 Go 标准库 `net/http` `ServeMux` 的方法+路径路由模式；
- 路由与权限码对应关系集中、可审查；新接口必须声明认证与授权要求；
- 会话 Cookie、CSRF 令牌、限速和可信代理逻辑集中在 `internal/httpapi/session.go`、`login_limit.go` 等基础设施，不在业务代码中重复实现；
- 所有非 GET/HEAD 请求必须经过 CSRF 校验，包括登录；
- 处理请求体时使用既有大小限制和严格解析策略；CSV/文件上传需校验编码、大小和行级错误；
- 对内部接口（如 `/api/internal/ca-sign/*`）采用独立鉴权（token 与/或 mTLS）并限流，不复用浏览器会话；
- 响应状态码与 JSON 错误格式遵循 `docs/standards/api.md`。

## 9. 配置、日志与秘密

- 配置通过环境变量/`.env` 加载，集中校验；缺失或占位密钥必须拒绝启动/操作；
- 敏感字段（云账号 secret、发布凭证 secret、诊断连接 secret、模型 API Key 等）必须通过 `store.EncryptSecret`/`DecryptSecret` 或等价既有实现加密存储；
- 加密密钥轮换使用 `OMNIX_ENCRYPTION_KEY_OLD`，新写入必须使用当前主密钥；
- API 响应与错误不得返回明文 secret，只返回脱敏/掩码或是否存在标记；
- 日志不得记录密码、会话/CSRF 令牌、明文 secret、私钥或完整凭证；
- 当前未引入结构化日志框架时，保持现有日志风格简洁可读；不新增泄露敏感信息的调试日志。

## 10. 依赖注入与生命周期

- 在 `internal/app` 与 `cmd/*` 装配依赖；
- 构造函数校验必要依赖/配置；
- 明确数据库连接等资源的关闭；
- 避免在业务代码中随意创建全局连接或新增隐式全局可变状态；
- 测试使用独立数据库/临时环境，避免共享全局状态导致竞态或顺序依赖。

## 11. 外部命令、发布与 CA 安全

- 执行外部命令（发布、SSH、sshd 操作等）时必须限定允许的任务类型/命令，避免 shell 拼接注入；
- 执行必须带上下文超时，并对日志大小/保留数量做限制；
- SSH CA 节点信任配置只使用配置指定的 CA 公钥（默认 `pki/ssh-ca.pub`），不得读取/返回 CA 私钥；`sshd -t` 校验失败不得 reload；
- CA agent 策略文件缺失/无效必须 fail-closed；mTLS/token 鉴权、PKI 私钥权限和签发请求审计遵循 `docs/ca-agent.md` 与安全规范；
- AI 诊断只允许预设只读白名单采集，禁止任意命令执行和自动修复；
- 不得在测试或开发流程中连接真实生产主机执行修改性操作。

## 12. 测试

- 业务规则优先写单元测试；
- 存储/API 集成测试使用隔离数据库，覆盖 SQLite/PostgreSQL 差异相关路径；
- Handler/API 测试覆盖状态码、响应、认证、CSRF/RBAC 拒绝路径；
- 权限测试覆盖允许、拒绝、跨主体/范围、最后管理员保护与并发场景；
- 输入解析/校验/清洗路径维护 fuzz 种子与基线；
- 热点路径维护 benchmark；
- 测试不得依赖生产数据、真实云账号或真实主机；
- 新增关键缺陷修复补充回归测试。

## 13. 质量检查

按变更范围执行（以 `Makefile` 为准）：

```bash
make fmt
make vet
make test
make race
make bench
make fuzz
make e2e   # 提交前必须通过
```

仓库未配置 `golangci-lint` 等工具时不要假设其存在。不得忽略或屏蔽失败测试来使门禁通过；未执行的检查必须明确标记。
