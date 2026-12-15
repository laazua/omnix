# Design

## Context

见 `proposal.md`（Why）。当前实现位于 Go 后端（`internal/store`、`internal/httpapi`、`internal/cloud`、`internal/notify`、`internal/app`）与现有 Vue 前端；数据库支持 SQLite/Postgres 双路径（`store.Open` 返回全局 `*sql.DB`）。本次只做 P1 安全/稳定性加固，不引入会话模型重构与密钥体系迁移。

## Goals / Non-Goals

**Goals:**
- 消除 P1 级可用性中断（DB 句柄误关闭、HTTP 无超时）。
- 收口云账号 endpoint 的 SSRF/大响应风险，同时保留合法外部 endpoint。
- 让工单状态流转、资源分配/回收、last-admin 守卫在并发下保持原子一致。
- 修复回收入口权限绕过与通知敏感信息泄露。
- 为每个修复点补回归测试；涉及并发处补 race/并发测试。

**Non-Goals:**
- 会话过期/失效/绑定/Cookie Secure（#12-#15）。
- 加密 KDF/密钥轮换/迁移（#17/#22）。
- CI workflow/sandbox 加固（#8/#21/#23/#26）与登录限速（#27）。
- 新增前端交互（仅在现有行为/错误提示需要时做最小适配）。

## Decisions

### 1) ReleaseKeepRuns 不再关闭全局 DB
- **选择**：`ReleaseKeepRuns()` 仅复用 `store.Open()` 返回的全局 DB 做查询，不调用 `Close()`；保留现有默认值/上限逻辑。
- **原因**：`Open()` 是全局共享连接；关闭它会使后续请求随机失败（#6）。
- **备选**：新增“只读新连接”——多余且会引入连接生命周期管理。

### 2) HTTP Server 显式超时
- **选择**：`app.Run` 使用 `http.Server` 配置 `ReadHeaderTimeout`、`ReadTimeout`、`WriteTimeout`、`IdleTimeout`（保守默认值，兼容现有同步/轮询场景）。
- **原因**：默认零值无超时，易被慢连接耗尽资源（#9）。
- **备选**：仅设 `ReadHeaderTimeout`——覆盖不足。

### 3) 云账号 endpoint 校验 + 响应限流
- **选择**：新增 endpoint 校验函数（`http/https`、非空 host、无用户信息；解析/解析后 IP 拒绝 loopback、private、link-local、unspecified、multicast、metadata 常见地址）。在保存/更新云账号和 endpoint 同步发起前复用同一校验。同步读取使用 `io.LimitReader`（固定上限）并在超限时返回错误。
- **原因**：覆盖 #10/#16/#25，且不影响合法外部云/沙盒 endpoint。
- **备选**：域名白名单——与“外部云端点”需求冲突；仅字符串前缀判断——可绕过。
- **取舍**：DNS 解析校验存在解析 TOCTOU，但比无校验显著收敛风险；本次不引入代理/网络层隔离。

### 4) 工单/资源状态原子条件更新
- **选择**：状态迁移与资源分配/回收使用条件更新并检查影响行数（如 `WHERE status=?`、`WHERE id=? AND status='空闲'`）；失败时返回现有“状态不允许/资源非空闲”类校验错误。回收工单创建在事务内校验资源状态与未完成回收工单；同时增加数据库约束（部分唯一索引：同一资源仅允许一个未完成回收工单，按 SQLite/Postgres 各自语法在迁移中处理）。
- **原因**：修复 #18/#20/#31，保证并发下单一成功。
- **备选**：仅应用层检查——仍有竞态；全局锁——影响吞吐且不符合最小改动。

### 5) last-admin 守卫原子化
- **选择**：将“是否仍存在其他 system.permissions 用户”的判定与用户/角色变更放入同一事务边界（事务内复查 + 条件执行）；对 Postgres 使用可用的行锁/原子语句保证串行化，对 SQLite 依赖事务写锁与同事务复查。
- **原因**：修复 #34，避免检查与写入之间窗口。
- **备选**：分布式锁——超出范围。

### 6) 回收入口权限对齐
- **选择**：`POST /api/resources/{id}/release` 要求与回收工单创建一致的权限（`ticket.create`，并保持登录校验）；错误响应保持现有 API 风格。
- **原因**：修复 #28，阻断无工单权限用户创建回收工单。
- **备选**：继续 `resource.list`——错误授权。

### 7) 通知失败信息脱敏
- **选择**：webhook 发送失败时不把底层 `err.Error()` 原样返回/记录（其中可能含 URL）；统一记录为通道级可读错误（如“请求失败/超时/HTTP 状态码”），不包含目标 URL/token。调度日志仅记录通道与脱敏结果。
- **原因**：修复 #30，避免密钥随日志/接口泄露。
- **备选**：仅过滤 query 参数——不覆盖所有错误形态。

## Risks / Trade-offs

- [endpoint 校验误伤内网合法部署] → 仅阻断本地/私网/元数据等高风险目标；错误信息明确；如后续确需内网 endpoint，再单独设计显式开关（不在本次）。
- [条件更新后错误语义变化] → 复用现有校验错误文案/类型，保证前端与测试兼容。
- [双数据库迁移差异（部分唯一索引）] → 按 `IsPostgres()` 分支写迁移 SQL，补 SQLite/现有测试覆盖。
- [HTTP 超时影响长操作] → 仅对 HTTP 读写设保守超时；发布执行本身已异步，通知/同步使用 context timeout。

## Migration Plan

- 无数据迁移要求；仅新增/补充索引迁移（如回收工单唯一约束）。
- 部署：正常滚动发布；回滚为回退二进制。
- 验证：`make fmt vet test`、`go test -race ./internal/...`（至少覆盖 store/httpapi/cloud/notify）、`make e2e`（若前端/接口行为受影响）。

## Open Questions

- 无（影响范围与行为已在 proposal/specs 固定）。
