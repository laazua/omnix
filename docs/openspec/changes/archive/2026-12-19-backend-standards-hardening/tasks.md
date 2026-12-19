# Tasks

## 1. API 错误响应收敛

- [x] 1.1 在 `internal/httpapi` 统一错误映射：500 返回泛化消息并记录服务端日志；400 对 `domain.ValidationError` 返回其消息，对其他错误返回泛化消息并记录日志；替换 `internalAPIError`/直接 `err.Error()` 暴露点。补充/调整 httpapi 测试覆盖 500 不泄露内部原文、业务校验 400 仍返回明确消息，`go test ./internal/httpapi -run Error -count=1`（或对应新增测试名）通过。
- [x] 1.2 在 `internal/store` 将用户可见校验/冲突错误收敛为 `domain.ValidationError`（含密码强度、空用户名密码、重复用户名/唯一约束等必要路径），确保 API 层可安全透出；补充 store 测试覆盖转换后的错误类型，`go test ./internal/store -count=1` 通过。

## 2. 通知分层与调度生命周期

- [x] 2.1 将通知到期查询与通知去重 SQL 下沉到 `internal/store`（store 方法），`internal/notify` 改为调用 store 且不直接 `Open()`/执行 SQL；补充/调整 notify/store 相关测试，`go test ./internal/notify ./internal/store -count=1` 通过。
- [x] 2.2 为通知调度增加可取消生命周期（context/停止信号）并在启动侧接入；确保无泄漏 goroutine（可测的退出路径/单测）；`go test ./internal/notify ./internal/app -count=1` 通过。

## 3. 测试收敛与门禁

- [x] 3.1 收敛少量 httpapi 测试中直接 `sql.Open`/散落 SQL 的夹具为 helper（仅本次触达范围），并更新受错误文案变化影响的断言；`go test ./internal/httpapi -count=1` 通过。
- [x] 3.2 运行 `make fmt vet test`；按本次门禁运行 `make e2e`（提交前）并记录结果；必要时补 `make race`（并发/调度改动）。
- [x] 3.3 运行 `cd docs/openspec && openspec validate --all --strict` 通过。
