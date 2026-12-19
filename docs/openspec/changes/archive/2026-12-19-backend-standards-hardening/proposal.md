# Proposal

## Why

后端静态审计发现几处与 `docs/standards/backend.md` 不一致的风险：API 将内部错误（含 500 原始错误）直接返回客户端，存在信息泄露；通知模块绕过 store 直接执行 SQL；通知调度 goroutine 无退出控制。需要收敛这些问题以满足安全与分层规范。

## What Changes

- 收敛 API 错误响应：500 返回泛化错误并服务端记录真实错误；400 仅透出 `domain.ValidationError` 等明确业务校验消息，非业务校验错误泛化并记录日志；不返回 SQL/堆栈/路径等内部细节。
- 将通知到期查询/去重相关 SQL 下沉到 `internal/store`，`internal/notify` 不再直接打开 DB 或执行业务 SQL。
- 为通知调度 goroutine 增加可取消生命周期（context/stop），由启动侧控制退出。
- 收敛少量测试中直接 `sql.Open`/散落 SQL 的夹具为可复用 helper（不扩范围）。
- 同步调整受错误文案变化影响的测试；不改变业务成功路径与数据语义。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-security`: 增加 API 错误响应不泄露内部细节的要求（500 泛化、400 仅暴露安全的业务校验信息）。
- `backend-layered-structure`: 明确通知等能力包的数据访问边界（业务 SQL 经 store），并允许安全加固导致的错误响应文案收敛。

## Impact

- 后端：`internal/httpapi`（错误映射/日志）、`internal/store`（通知查询/去重方法、校验错误类型收敛）、`internal/notify`（调度生命周期与调用 store）、`internal/app`/启动装配（调度停止控制）、相关测试。
- API：错误响应体文案收敛（更安全）；状态码语义不变。
- 无新增依赖、无数据迁移、无密钥/配置格式变更。
