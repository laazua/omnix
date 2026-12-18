# HTTP API 设计规范

## 1. 基本原则

- API 是浏览器前端、内部组件与外部集成之间的稳定契约；
- 采用 REST 风格路径与 JSON 作为常规请求/响应格式；
- 当前 API 统一位于 `/api/` 下，**没有**引入 `/api/v1` 版本前缀，也**未维护统一 OpenAPI 文件**；
- 当前 API 契约的事实来源是已生效的 OpenSpec 主规范、`internal/httpapi` 实现和对应测试；
- 任何请求字段、响应字段、状态码、认证/授权或错误语义变化，必须按 `docs/openspec.md` 创建或更新 OpenSpec Change，并同步测试；
- 保持既有前端与测试可用；破坏性变更必须通过显式迁移或兼容策略处理，不能只在客户端单方面调整。

## 2. 路径与命名

- 常规 API 路径为 `/api/<资源复数>` 或 `/api/<模块>/<资源>`，例如 `/api/resources`、`/api/tickets`、`/api/release/tasks`、`/api/diagnosis/runs`；
- 已有兼容路径保持可用：`POST /import`、`GET /export`、`POST /action-callbacks/{id}`；新接口统一使用 `/api/...`；
- 路径中的资源标识使用稳定正整数 ID，如 `/api/resources/{id}`；解析统一走 `parseIDParam` 风格校验；
- 不在 URL 查询串中放置密码、令牌、私钥或其他秘密；SHA 签发结果等敏感数据只通过受保护的 POST 体或受控响应传递；
- 过滤条件使用查询参数（如 `/api/resources?q=&type=&status=&department=&holding=&expiring=`），参数名和允许值必须明确。

## 3. HTTP 方法

- GET：只读查询，不产生业务副作用；HEAD/OPTIONS 仅用于协议语义；
- POST：创建资源或触发明确动作，例如登录、登出、工单审批/驳回/开始/完成/取消、资源回收、同步、发布执行、诊断运行；
- PUT：整体更新可编辑字段，例如资源、用户、角色、云账号、发布凭证、playbook、任务、诊断连接/模型配置；
- DELETE：删除资源或配置；删除前必须执行服务端关联/状态保护（例如存在未完成工单的台账资源禁止删除）；
- 非幂等操作（登录、同步、发布执行、诊断运行）不得由客户端自动重试；重试语义必须在 OpenSpec Change 中说明。

## 4. 请求格式

- 常规 JSON 请求体由 `readJSON` 读取：上限 1 MiB（`maxJSONBodyBytes`），`DisallowUnknownFields`，字段类型不匹配或未知字段返回 400；
- 新接口使用显式结构体字段并标注 `json` tag；维持现有兼容接口所需的 map 解析路径，但不要向新的核心契约扩散；
- CSV 导入使用 `multipart/form-data` 的 `file` 字段，UTF-8 编码（兼容 BOM）；上传大小和行级校验由实现限制；
- 导出接口返回 `text/csv; charset=utf-8` 并设置 `Content-Disposition: attachment; filename="resources.csv"`；
- 除登录与明确公开的接口外，禁止客户端提交 `user_id`、`role`、`permission` 等字段作为授权依据；服务端只信任会话和数据库中的权限。

## 5. 响应格式

当前 API **没有统一响应信封**，各端点按业务返回 JSON 对象，常见形式包括：

- 列表：`{ "items": [...] }`，部分列表同时返回可选项/枚举（如 `types`、`statuses`、`roles`、`departments`）；
- 创建：`{ "id": ... }` 或 `{ "ok": true }`，成功创建通常使用 201（个别兼容端点使用 200）；
- 详情：资源/工单详情等按业务字段返回，部分返回聚合对象（如工单详情的 `ticket`、`logs`、`resource`、`candidates`）；
- 动作：`{ "ok": true, "message": ... }` 或操作结果字段（如 `results`、`summary`）。

约定：

- 响应不得包含数据库内部行、密码哈希、`session_version`、密文/nonce、明文 secret、私钥或完整访问令牌；
- 云账号列表返回 `secret_mask`/`has_secret` 等脱敏字段；发布凭证返回 `secret_mask`；诊断连接/模型配置只返回 `has_secret`/`has_api_key` 等存在性标记；
- 新增接口应保持同一模块内字段与结构一致，不要随意混用不同包装形式；若需要统一响应结构或引入 OpenAPI，必须先通过 OpenSpec Change 明确并同步全部客户端与测试。

## 6. 错误格式与状态码

当前错误响应主要有两种 JSON 结构：

- 通用错误：`{ "error": "可理解的中文错误信息" }`；
- 字段/行级校验错误：`{ "errors": ["..."] }`（部分端点同时包含 `error`）。

CSRF 中间件校验失败以及少数 `http.Error` 路径返回纯文本错误；这是既有实现行为，新增业务校验应优先使用 JSON 错误并保持状态码语义。

| 状态码 | 语义 | 使用约定 |
|---|---|---|
| 200 | 读取或操作成功 | 包括登录、登出、动作触发、异步任务已启动 |
| 201 | 资源创建成功 | 资源、工单、用户、角色/权限、云账号、发布任务/凭证等创建 |
| 400 | 请求或业务校验失败 | JSON/字段错误、CSV 解析失败、状态不允许、配置无效 |
| 401 | 未认证或凭证无效 | 未登录、会话过期/被篡改/版本失效、登录失败 |
| 403 | 已认证但无权限或 CSRF 失败 | 缺少权限码、越权分配、禁止操作、CSRF 校验失败 |
| 404 | 资源不存在 | 资源、工单、用户、角色、权限、连接、运行记录等 |
| 429 | 请求过于频繁 | 登录限速、CA 内部签发接口限流 |
| 500 | 未预期的服务端错误 | 不向客户端暴露 SQL、堆栈、密钥或内部实现细节 |

不得通过修改错误消息泄露资源存在性、密钥、路径或内部堆栈。

## 7. 认证、会话与 CSRF

- 浏览器端使用服务端签名的 `omnix_session` Cookie（`HMAC-SHA256`），包含用户名、签发/过期时间、`session_version`；过期、篡改、用户不存在或版本不匹配均视为未认证；
- 登录为 `POST /api/login`，验证用户名/密码后签发会话；登录接口自身也受 CSRF 校验；
- 登出为 `POST /api/logout`；
- `GET /api/me` 返回当前用户、角色、权限集合以及当前 CSRF 令牌；未登录返回 401，同时返回可用于登录页的 `csrf` 字段；
- CSRF 机制：服务端在 `omnix_csrf` Cookie 中保存随机种子，并用服务端密钥派生令牌；所有非 GET/HEAD/OPTIONS 请求必须通过 `X-CSRF-Token` 请求头或 `csrf_token` 表单字段提交一致令牌，否则返回 403；
- 会话与 CSRF Cookie 设置 `HttpOnly`、`SameSite=Lax`，HTTPS（含可信代理 `X-Forwarded-Proto=https`）下设置 `Secure`；
- 密码、角色、账号状态等安全敏感变更会提升用户 `session_version`，使旧会话失效；
- 例外路径（不得被浏览器前端复用）：
  - `/api/internal/ca-sign/pull` 与 `/api/internal/ca-sign/result`：使用独立 token 与/或 mTLS 认证，并受限流保护；不依赖浏览器会话，不向浏览器暴露；
  - `/action-callbacks/{id}`：使用单次回调 token 校验，且不受 CSRF 拦截；回调 token 不得出现在列表/详情之外的无权响应中。

## 8. 授权

- 受保护接口必须在服务端执行认证和权限校验；当前通过 `apiRequirePermission`（或等价实现）检查权限码，多个权限码之间为“任一满足”；
- 常见权限码：`resource.list`、`resource.manage`、`resource.tickets`、`resource.tickets.approve`、`resource.tickets.manage`、`resource.cloud_accounts`、`system.users`、`system.roles`、`system.permissions`、`system.credentials`、`release.tasks`、`release.logs`、`assistant`、`assistant.connection`、`assistant.model`、`assistant.run`；
- 角色/用户管理必须阻止授予超出调用者自身权限集合的角色或权限，并原子保护至少一个具备 `system.permissions` 的用户；
- 资源级范围校验必须显式执行，例如工单申请人只能访问自己的工单、引用发布凭证需要 `system.credentials`、诊断连接只能使用关联资源作为目标；
- 401 与 403 语义不得混用；无权限时不得先执行任何副作用。

## 9. 分页、过滤与排序

- 当前资源、工单、用户、角色、权限、云账号、发布任务、诊断记录等列表接口大多直接返回完整 `items`，分页主要由前端完成；
- 已有服务端限制：诊断运行列表返回最近 100 条；发布任务运行日志按配置保留最近 N 次；CA 签发拉取按 `max` 限制；
- 新增服务端分页参数时必须明确参数名、默认值、最大页大小、是否返回总数以及稳定排序规则（如 `id DESC`）；
- 排序字段与过滤字段必须使用白名单映射，不得把客户端输入直接拼接进 SQL；
- 查询参数与筛选行为变更必须同步 OpenSpec 和测试。

## 10. 并发、异步与重试

- 工单状态流转（审批/驳回/开始/完成/取消/回收）、资源回收/删除、最后管理员保护等关键写路径必须使用事务与原子条件更新，并在并发下保持不变量；
- 资源同步与发布执行以显式用户触发为入口，不自动后台定时触发同步；
- `POST /api/release/tasks/{id}/run` 为异步触发：返回“已开始执行”，实际执行状态与日志通过任务详情查询；客户端不应假设同步完成；
- `POST /api/diagnosis/runs` 为同步请求，受请求上下文超时限制（当前约 90 秒），可能因模型/采集超时失败并仍保留运行记录；
- 对可能失败的外部调用必须设置超时与响应体大小上限；客户端不得对非幂等写请求盲目自动重试。

## 11. 契约维护与兼容性

- 当前没有 `docs/api/openapi.yaml`，不得在文档或测试中假设存在 OpenAPI 代码生成；
- 每个 API 变化对应的 OpenSpec Change 必须说明请求/响应字段、状态码、权限码、错误语义、安全影响和测试覆盖；
- 兼容性判断：新增可选字段通常兼容；删除字段、修改类型、改变状态码或收紧校验均可能破坏现有前端/集成，必须显式说明迁移策略；
- 测试用例中的示例数据不得包含真实秘密或个人敏感信息。
