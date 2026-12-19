# Design

## Context

见 `proposal.md` 的 Why。当前 `internal/httpapi` 多处将 `err.Error()` 直接写入 500/400 响应；`internal/notify` 直接 `store.Open()` 并执行 SQL；调度 goroutine 无取消机制。现有 `domain.ValidationError` 已用于部分业务校验，但 store/httpapi 未统一使用。

## Goals / Non-Goals

**Goals:**
- API 错误响应不泄露内部细节；500 泛化+日志，400 仅暴露安全业务校验消息。
- 通知数据访问收敛到 store；调度具备可取消生命周期。
- 保持业务成功路径、状态码语义、数据语义不变。

**Non-Goals:**
- 不引入结构化日志框架或新的错误码体系。
- 不重构全部 handler 业务逻辑，仅收敛错误映射/分层违规点。
- 不修改前端错误展示协议（仍为 `{error: string}`）。

## Decisions

- **错误分类以类型为准**：API 层对错误做统一映射。`errors.As` 识别 `*domain.ValidationError` 时返回其安全消息与 4xx；未预期错误返回泛化 500 并 `log.Printf` 记录原始错误。备选：字符串匹配/白名单。未选，脆弱且易遗漏。
- **store 校验错误收敛为 ValidationError**：用户可见的输入/业务校验失败（含密码强度、用户名/密码必填、已知冲突）在 store 返回 `domain.ValidationError`（或等价领域错误）；DB/加解密/未知错误保持普通 error，由 API 层泛化。这样 400 可安全透出。
- **重复用户名/约束冲突**：在 store 层识别唯一约束冲突并转换为明确 `ValidationError`/业务错误，避免把数据库原文暴露到 API。
- **通知 SQL 下沉 store**：新增 store 方法承载到期资源查询与通知去重读写；notify 仅调用 store 并处理格式化/发送。备选：在 notify 定义 repository 接口。未选，当前规模下单一 store 包已是项目约定，新增接口无必要。
- **调度生命周期**：`StartScheduler` 接受 `context.Context`（或等价 stop 信号），循环 `select` ticker 与 ctx.Done；`app.Run` 传入进程上下文。保持默认行为不变。
- **测试**：更新断言“包含内部原文/具体 DB 文案”的用例为“状态码+安全消息/非空错误”；新增/补充用例覆盖 500 泛化不泄露内部细节、400 业务校验消息可见。

## Risks / Trade-offs

- [客户端依赖具体错误文案] → 仅收敛不安全/不稳定文案，业务校验消息保持明确；更新测试与必要前端提示兼容。
- [隐藏 400 细节影响排障] → 服务端日志保留原始错误；响应保持状态码与安全消息。
- [store 错误类型改造遗漏] → 以“默认泛化、白名单放开 ValidationError”为安全默认，逐个补齐用户可见校验路径。

## Migration Plan

- 无数据/配置迁移。部署即生效；回滚为代码回退。

## Open Questions

<!-- None. -->
