# Tasks

## 1. 发版运行记录与 HTTP 超时（可用性）

- [x] 1.1 修复 `internal/store/release.go` 的 `ReleaseKeepRuns()`：复用全局 DB 查询保留次数，不关闭全局连接；补回归测试（调用后 DB 仍可用/后续查询成功），并验证 `go test ./internal/store -run ReleaseKeepRuns -count=1` 通过。
- [x] 1.2 在 `internal/app/run.go` 使用 `http.Server` 配置读写/空闲超时（保守默认值）；补最小测试或可验证构造（如超时配置单测/启动配置测试），并验证 `go test ./internal/app ./cmd/... -count=1` 通过。

## 2. 云账号 endpoint 校验与响应限流（SSRF/DoS）

- [x] 2.1 在 `internal/cloud`（endpoint provider/账号校验路径）增加 endpoint 安全校验：仅允许 http/https，拒绝本地/环回/内网/链路本地/元数据目标；在保存/同步前复用；补单测覆盖合法外部地址与非法地址。
- [x] 2.2 为 endpoint 同步响应读取增加大小上限（超限报错，不写入资源）；补单测覆盖超限响应，并验证 `go test ./internal/cloud ./internal/store -run Endpoint -count=1`（或相关包）通过。

## 3. 工单并发一致性与回收权限

- [x] 3.1 在 `internal/store/store.go` 将工单状态转换/分配/回收改为条件更新并校验影响行数（含资源分配 `status='空闲'` 条件）；补并发回归测试覆盖同一资源并发分配与同一工单并发审批/处理。
- [x] 3.2 为回收工单创建增加并发防重（事务内校验 + DB 唯一约束/迁移，兼容 SQLite/Postgres）；修复 `POST /api/resources/{id}/release` 权限为工单创建所需权限（与回收工单权限一致）；补 API/存储测试并验证 `go test ./internal/httpapi ./internal/store -run Release|Ticket -count=1` 通过。

## 4. RBAC last-admin 原子守卫与通知脱敏

- [x] 4.1 在 `internal/store`/`internal/httpapi` 将 last-admin 保护与角色/用户变更改为同事务原子判定（避免 TOCTOU）；补并发/回归测试覆盖并发移除最后管理员能力的场景，并验证 `go test -race ./internal/store ./internal/httpapi -run Admin|Role|User -count=1` 通过。
- [x] 4.2 在 `internal/notify/notify.go` 脱敏 webhook 失败结果与日志（不输出完整 URL/token/底层含敏感地址的错误）；补单测断言结果/日志不含 token，并验证 `go test ./internal/notify -count=1` 通过。

## 5. 集成验证与文档

- [x] 5.1 更新 README/.env.example 仅补充本次行为必要说明（endpoint 安全限制/超时默认值如有暴露配置）；确认文档与实际行为一致。
- [x] 5.2 运行并通过项目门禁：`make fmt vet test`；对并发相关包运行 `go test -race ./internal/store ./internal/httpapi ./internal/cloud ./internal/notify`；若接口/前端行为受影响则运行 `make e2e`，记录结果。

## Workflow follow-up

- 审核本 change 规划后再进入实现（`/openspec-apply-change security-hardening-p1`）。
- 实现完成后按项目流程创建新分支、提交并推送，再归档 change。
