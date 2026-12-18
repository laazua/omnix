# Proposal

## Why

P1 加固后，审计仍有高风险剩余项：资源动作 webhook 会按配置 URL 发起服务端请求且仅校验 scheme，存在 SSRF/内网探测风险（#11）；云沙盒在凭据配置缺失或空值时可能形成弱认证/放行面（#19）；登录接口无失败限速，且客户端地址缺少可信代理边界，存在暴力破解与日志/限速绕过风险（#27/#24）。需要在不引入会话模型重构与密钥体系迁移的前提下收口。

## What Changes

- 资源动作目标 URL 校验：复用/统一安全 endpoint 校验，阻断本地/内网/链路本地/元数据目标；webhook 执行前再次校验并禁止危险重定向。
- 云沙盒认证收口：凭据缺失或空值时拒绝启动/拒绝认证（fail-closed）；保留本地沙盒用途但不默认放行。
- 登录防暴力破解：对登录失败增加基于 IP/账号的限速与短时冷却；仅在可信代理配置下信任 `X-Forwarded-For`，否则使用直连地址。
- 补齐回归测试（单测/功能/竞态按需）与必要配置说明。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `resource-actions`: 动作目标 URL 必须通过安全校验，服务端 webhook 执行不得访问非预期内网/本地/元数据地址。
- `mock-cloud-console`: 云沙盒控制面认证在凭据缺失或无效配置时必须 fail-closed。
- `web-security`: 登录接口必须具备防暴力破解限速，并正确处理可信代理下的客户端地址。

## Impact

- 后端：`internal/httpapi/actions.go`、`internal/httpapi/api.go`、`internal/httpapi/session.go`（或新限速组件）、`internal/cloudsandbox/server.go`、`cmd/cloud-sandbox/main.go`。
- 复用：`internal/store/endpoint_validate.go` 或抽取共享校验（避免包循环）。
- 测试：`internal/httpapi/*_test.go`、`internal/cloudsandbox/*_test.go`、动作相关测试。
- 文档：README/.env.example（可信代理/沙盒凭据说明）。
- 非范围：会话 TTL/失效/绑定/Secure（P3）；加密 KDF/轮换（P4）；CI/sandbox 构建加固（P5）。
