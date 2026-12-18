# Design

## Context

见 `proposal.md`（Why）。P1 已在 `internal/store/endpoint_validate.go` 提供云 endpoint 安全校验，并在云同步中禁用重定向/限制响应体。本次复用该能力收口资源动作 webhook SSRF（#11），同时修复沙盒凭据 fail-open（#19）与登录无速率限制（#27/#24）。

## Goals / Non-Goals

**Goals:**
- 阻断资源动作 webhook/deeplink 对本地/内网/元数据目标的访问。
- 云沙盒在凭据缺失或空值时 fail-closed。
- 为登录失败提供内存限速与短时冷却，并正确处理可信代理。
- 为每项修复补回归测试。

**Non-Goals:**
- 会话 TTL/失效/绑定/Secure（P3）。
- 密钥 KDF/轮换（P4）。
- CI/沙盒构建链加固（P5）。
- 分布式限速（单实例内存限速即可）。

## Decisions

### 1) 动作 URL 复用安全校验
- **选择**：`validateTargetURL` 复用 `store.ValidateCloudEndpoint`（或同等逻辑）做 scheme+host+IP/解析校验；在配置加载、渲染后、webhook 执行前校验。webhook HTTP client 禁止重定向。
- **原因**：最小改动复用 P1 已验证逻辑，覆盖静态模板与动态渲染后地址。
- **备选**：单独再写一套校验——重复且易漂移。

### 2) 云沙盒凭据 fail-closed
- **选择**：`cmd/cloud-sandbox` 启动时若用户名或密码为空则退出；`Server` 登录比较前同样拒绝空凭据配置。
- **原因**：启动即失败最明显，避免误部署成无认证控制台。
- **备选**：自动生成随机密码——会影响现有本地使用习惯；文档化更清晰。

### 3) 登录限速（内存）
- **选择**：在 httpapi 增加轻量限速器（按 IP 和用户名两类 key 的失败计数窗口/冷却），仅记录失败，成功或冷却过期后清理。默认阈值保守（如 5 次/5 分钟失败后冷却 5 分钟），可用常量/配置后续调整。
- **原因**：无外部依赖、实现小、满足单实例部署。
- **备选**：引入 Redis/外部中间件——超出范围。

### 4) 可信代理地址解析
- **选择**：新增 `OMNIX_TRUSTED_PROXIES`（逗号分隔 IP/CIDR）。仅当 `RemoteAddr` 属于可信代理时才取 `X-Forwarded-For` 最左侧合法 IP；否则使用 `RemoteAddr` 的 host。
- **原因**：防止客户端伪造 XFF 绕过限速（#24）。
- **备选**：永远信任 XFF——不安全；永远不信任——反代部署下误限速，但可作为默认。

## Risks / Trade-offs

- [动作 URL 校验误伤内网 webhook] → 默认阻断；沙盒模式已有显式开关。若未来需要内网动作，单独设计 allowlist。
- [限速为进程内状态] → 多实例不共享；可接受（本项目单实例为主）。
- [XFF 解析错误导致限速失效/误伤] → 仅在可信代理白名单命中时采用；解析失败回退 RemoteAddr。

## Migration Plan

- 新增/更新环境变量文档：`OMNIX_TRUSTED_PROXIES`（可选）。
- 云沙盒若原本依赖空密码（不推荐）将无法启动，需设置密码。
- 验证：`make fmt vet test`、`go test -race ./internal/httpapi ./internal/cloudsandbox ./internal/store`、相关功能测试。

## Open Questions

- 无。
