# 测试与质量规范

## 1. 测试目标

测试用于验证业务行为、系统不变量和安全边界，必须可重复、可理解，并与 OpenSpec 验收标准对应。不得用“未执行”冒充“通过”，也不得通过删除/跳过失败测试来使门禁变绿。

## 2. 测试分层

当前项目实际具备的测试层级：

- Go 单元测试：使用标准 `testing`，覆盖领域校验、密码/加密、RBAC 规则、云厂商适配、CA PKI/策略/签发、SSH 辅助、发布执行解析、诊断采集/模型调用、通知等；
- Go 集成测试：使用临时数据库（SQLite/PostgreSQL 兼容路径）测试 `internal/store` 的迁移、事务、并发、RBAC、发布任务运行、签发请求、诊断记录等；
- HTTP API 测试：使用 `net/http/httptest` 测试 Handler 的状态码、响应、会话/CSRF、权限与范围校验；
- 前端类型检查与构建：`vue-tsc -b && vite build`；仓库**未配置** ESLint、Vitest 或前端组件单元测试框架；
- 浏览器端到端测试：Playwright（`e2e/specs.spec.js`），在隔离沙盒中验证关键用户流程；
- 安全回归测试：通过上述层级覆盖认证、授权、越权、输入边界、SSRF、CSRF、密钥泄露等场景。

不要求每个简单改动都覆盖全部层级，但高风险改动必须覆盖拒绝路径与边界。

## 3. Go 测试

- 使用标准库 `testing`，测试名称描述行为；
- 每个测试使用独立临时数据库/环境，避免共享全局状态与顺序依赖；
- 优先覆盖边界条件、错误路径和拒绝路径，不只测 happy path；
- 外部依赖（云 API、SSH、模型服务）通过接口注入、本地 `httptest.Server` 或测试替身隔离；不连接真实生产资源；
- 并发/共享状态测试必须可重复通过 `go test -race`；
- 测试数据不得包含真实密码、密钥、个人敏感信息；
- 新增关键缺陷修复必须补充回归测试。

当前测试包括但不限于：

| 模块 | 覆盖重点 |
|---|---|
| `internal/domain` | 资源/工单字段校验、权限码校验、RBAC 规则 |
| `internal/store` | 双数据库兼容初始化/迁移、密码哈希、密钥加密/轮换、RBAC 最后管理员并发、工单并发与回收唯一性、删除资源保护、发布任务运行保留、诊断连接/运行、签发请求状态 |
| `internal/httpapi` | 资源/工单/云账号/发布/诊断 API、RBAC 与权限范围、会话/CSRF/登录限速、CA 内部接口认证与限流、SSH CA 信任、CSV/操作日志 |
| `internal/cloud` | Provider 注册/适配、endpoint 校验与响应大小、沙盒 Provider、状态映射 |
| `internal/cloudsandbox` | 模拟云平台认证与 API |
| `internal/caagent` | PKI 生成与校验、签发策略、signer、worker 轮询/结果 |
| `internal/sshauth` | SSH 认证、密钥/证书拆分、CA 公钥读取、节点信任脚本 |
| `internal/releaseexec` | Ansible/K8s 执行、playbook 目录/路径校验、签发请求交互、日志截断 |
| `internal/diagnosis` | 只读采集、输出截断、prompt 构造、模型响应处理 |
| `internal/notify` | 到期汇总、通道跳过、发送去重 |
| `internal/app` | HTTP 服务器超时等启动配置 |

## 4. Fuzz 与 Benchmark 基线

- fuzz 目标位于 `internal/httpapi/fuzz_test.go`（`FuzzCleanValidate`、`FuzzParseRegionsJSON`、`FuzzIsValidAmount`）、`internal/domain/rbac_fuzz_test.go`（`FuzzValidatePermissionCode`）、`internal/httpapi`（`FuzzMissingPermissions`）、`internal/store`（`FuzzValidateDiagnosisSymptom`）与 `internal/caagent`（`FuzzVerifyCertChain`）；
- 注：当前 `Makefile` 的 `fuzz` 目标前三条指向 `./internal/app`，但对应 fuzz 函数实际在 `internal/httpapi`，因此 `make fuzz` 实际只执行 `FuzzValidatePermissionCode`，其余三条不会执行 fuzz；需直接运行：
  ```bash
  go test -run '^$' -fuzz=FuzzCleanValidate -fuzztime=3s ./internal/httpapi
  go test -run '^$' -fuzz=FuzzParseRegionsJSON -fuzztime=3s ./internal/httpapi
  go test -run '^$' -fuzz=FuzzIsValidAmount -fuzztime=3s ./internal/httpapi
  ```
  后续可修正 Makefile（不得因此忽略 fuzz 基线）；新增关键解析/校验路径应补充 fuzz 种子；
- 基准测试位于 `internal/httpapi/bench_test.go`（`BenchmarkListResources`、`BenchmarkUpsertSyncedResource`、`BenchmarkImportCSV`、`BenchmarkExportCSV`）及 `BenchmarkMissingPermissions`；可直接执行：
  ```bash
  go test -run '^$' -bench . -benchmem ./internal/httpapi
  ```
  注：当前 `Makefile` 的 `bench` 目标指向 `./internal/app`，与基准实际所在包不一致；如运行 `make bench` 未产出基准结果，应直接使用上述命令并在后续修正 Makefile（不得因此忽略性能基线）；
- 热点路径（资源列表筛选、CSV 导入导出、同步 upsert）修改时应提供前后 benchmark 对比证据。

## 5. API 与集成测试

- 每个受保护 API 至少验证：有权限成功、无权限 403、未登录 401、参数/业务校验失败 400、资源不存在 404（如适用）；
- 认证相关测试：登录成功/失败、CSRF 缺失/错误拒绝、会话过期/篡改/版本失效、登出、登录限速；
- 授权相关测试：角色权限并集、接口权限码检查、跨用户工单隔离、越权授予拒绝、最后管理员保护（含并发）；
- 云账号/同步测试：凭证加密与脱敏、endpoint 合法/非法（本地、内网、元数据）校验、响应大小限制、指定账号/全量同步、停用账号跳过、同步失败不破坏数据；
- 发布测试：凭证加密与掩码、引用凭证权限检查、目标资源范围、playbook 路径校验、异步运行与日志保留、SSH CA 签发结果处理；
- 诊断测试：连接类型与凭证匹配、关联资源目标校验、只读采集、输出截断、模型调用失败记录、敏感信息不进入 prompt/响应；
- 数据库测试：SQLite/PostgreSQL 兼容迁移、旧结构升级保留数据、枚举/权限码补齐、关键并发不变量；
- 当前不使用 OpenAPI 契约检查；API 契约以 OpenSpec 主规范、实现与测试为准。

## 6. 前端与 E2E 测试

- 运行 `make web` 验证 TypeScript 类型检查与生产构建；
- Playwright E2E 运行在隔离沙盒（`e2e/start-server.sh`）：每次重新构建当前 Go 代码、使用独立数据库/端口，不触碰开发或生产 `omnix.db`；
- `e2e/specs.spec.js` 当前覆盖登录跳转、账号创建、资源校验、搜索筛选、CSV 原子导入、日志/删除、申请与回收流程、申请人数据隔离、权限限制等；
- 新增用户可见流程或修复前端交互缺陷（如表单回显、权限展示、抽屉提交）应补充 E2E 回归用例；
- 前端权限展示/隐藏不能替代后端授权测试；E2E 通过不代表安全边界已验证；
- E2E 首次准备：`cd e2e && npm ci && npx playwright install chromium`；运行 `make e2e`（会先构建前端，再运行 Playwright）；可用 `OMNIX_E2E_PORT` 指定端口。

## 7. RBAC 与安全测试清单

权限/安全相关变更至少验证：

- 允许主体执行允许操作；
- 未授权主体被拒绝（403）；
- 未认证请求被拒绝（401）；
- 用户不能伪造其他用户身份或通过请求体伪造角色/权限；
- 用户不能访问其他用户的工单（申请人隔离）；
- 调用者不能授予自身不具备的角色/权限；
- 最后管理员保护在并发下仍有效；
- 角色/密码等安全敏感变更后旧会话失效；
- 菜单/路由隐藏后直接调用 API 仍受服务端控制；
- 云 endpoint 拒绝本地/内网/元数据地址（非沙盒），响应体超限拒绝；
- 响应/错误/日志不泄露密码、会话/CSRF 令牌、secret、API Key、私钥；
- CA 内部接口鉴权（token/mTLS/组合/均未配置）与限流；
- SSH CA 信任配置在 `sshd -t` 失败时不 reload/不破坏既有配置；
- AI 诊断只读白名单采集、无自动修复、目标资源范围有效。

## 8. 测试数据

- 使用临时/隔离数据库与沙盒数据，可重建；
- 不使用真实用户敏感数据、真实云凭证、真实主机或生产数据库；
- 测试避免依赖执行顺序，测试结束后清理临时文件/资源；
- 沙盒密码必须显式配置强值。

## 9. 覆盖率

覆盖率是辅助指标，不是唯一质量判断标准。优先覆盖高风险业务规则、权限判断、并发/数据一致性、错误路径与安全拒绝路径；不得为了提高数字编写无意义断言。

## 10. 质量门禁

仓库当前可执行检查（以 `Makefile` 为准）：

```bash
make fmt     # gofmt 检查
make vet     # go vet ./...
make test    # go test ./...
make race    # go test -race ./...
make fuzz    # 既定 fuzz smoke
make bench   # 注意：当前目标包需核查，见第 4 节
make web     # vue-tsc 类型检查 + vite 构建
make e2e     # 构建前端 + 隔离沙盒 Playwright
```

- **提交前必须运行 `make e2e` 并通过**；CI 不执行前端构建与 Playwright；
- CI 仅执行后端 Go 门禁：`make fmt`、`make vet`、`make test`、`make race`、`make fuzz`；纯 `docs/openspec/**` 变更走快速通过路径；
- 涉及并发、权限、锁、事务或全局状态变更时必须运行 `make race`；
- 涉及解析/输入边界时运行相关 fuzz；
- 涉及热点路径时按第 4 节运行 benchmark 并记录对比；
- 仓库未配置 ESLint、Vitest、OpenAPI 检查或自动 Migration 版本校验工具，不得假设存在；如后续引入，需同步文档与 CI 配置。

## 11. 失败处理

- 不得忽略、跳过或屏蔽失败测试以使门禁通过；
- 修复测试失败时确认没有改变原有业务语义；
- 因环境导致无法执行的检查必须明确记录原因并标记“未执行”；
- 不将“未执行”表述为“通过”。

## 12. 变更与验收映射

每个 OpenSpec Change 的验收标准都应映射到测试用例或明确的人工验证步骤；涉及安全的变更必须包含拒绝场景，而不仅是成功场景。交付报告需列出实际执行的命令与结果。
