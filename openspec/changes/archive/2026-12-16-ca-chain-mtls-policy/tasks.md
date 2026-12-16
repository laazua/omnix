# Tasks

## 1. X.509 证书链管理 CLI

- [x] 1.1 实现 `ca-agent` 离线子命令 `init-root`/`issue-intermediate`/`issue-client`/`verify`（PEM 输出、0600 权限、链校验）；验证：单测覆盖签发与校验通过/过期/非受信失败。
- [x] 1.2 为 PKI 关键解析与校验路径补充模糊/边界测试；验证：`go test ./internal/caagent -run PKI -count=1` 通过。

## 2. Omnix 内部 API mTLS 与限流

- [x] 2.1 为 `/api/internal/ca-sign/*` 增加可配置 mTLS client 校验（可与 token 叠加）与按 agent 身份固定窗口限流；验证：httpapi 测试覆盖无证书/错误证书/双因素/429。
- [x] 2.2 为限流器与鉴权路径补充竞态检查；验证：`go test -race ./internal/httpapi -run CASign -count=1` 通过。

## 3. ca-agent mTLS 与签发策略

- [x] 3.1 ca-agent worker 支持 mTLS client 配置连接 Omnix；验证：测试覆盖 TLS 配置加载与请求携带 client 证书（或集成桩）行为。
- [x] 3.2 实现签发策略引擎（fail-closed：mode/principals/TTL/来源校验）并在签名前执行；验证：单测覆盖允许、拒绝、策略无效。

## 4. 集成与文档

- [x] 4.1 补充端到端/集成用例（离线签发链->Omnix mTLS+token->agent 拉取->策略放行/拒绝->限流）并更新 `.env.example`/配置说明；验证：`make fmt vet test` 通过，相关包 race 通过。

## Workflow follow-up

- 实现完成后按 OpenSpec 流程归档本 change，并与 `ssh-ca-agent-signing` 的归档顺序保持一致（先有 agent 接口再增强鉴权/限流）。
