# Proposal

## Why

当前 `ssh_ca_agent` 已打通签发闭环，但信任与治理仍偏弱：agent 仅靠静态 token 调 Omnix 内部接口、无 mTLS、无请求限流；CA agent 侧无签发策略引擎（任意请求都会签）；SSH signer key 缺少离线 Root/Intermediate 证书链管理流程（X.509，用于传输信任）。需要补齐“离线 Root CA -> Intermediate -> leaf”链管理与运行时策略约束。

## What Changes

- 新增 X.509 证书链管理 CLI（`ca-agent` 子命令）：离线 `init-root`、`issue-intermediate`、`issue-client`、`verify`，用于 mTLS 证书链（Root 离线保管，Intermediate/leaf 按需签发）。
- Omnix 内部签发 API（`/api/internal/ca-sign/*`）支持 mTLS 客户端证书校验（A1：仅该链路）；可与现有 agent token 叠加为双因素；按 agent 身份做限流（超限 429）。
- `ca-agent` 支持 mTLS 客户端证书访问 Omnix；新增签发策略引擎（策略文件）在签名前校验 mode/principals/TTL/来源等，不命中则拒绝并回传 denied。
- 明确 SSH signer key 生命周期：由离线流程生成/轮换并分发公钥到目标机；不作为 X.509 链的一部分。

## Capabilities

### New Capabilities
- `ca-pki-policy`: X.509 离线证书链管理、agent mTLS 身份、签发策略与内部 API 限流的系统行为契约。

### Modified Capabilities
- `release-management`: 内部 CA 签发 agent 接口的鉴权/限流行为增强（mTLS 可选/叠加、超限响应），与现有 token/请求契约兼容。

## Impact

- 后端 Omnix：`internal/httpapi/release_ca_sign.go`（mTLS 校验、限流）、`internal/httpapi/handlers.go`/server 配置、配置项与测试。
- CA agent：`cmd/ca-agent`（子命令）、`internal/caagent`（PKI 生成/签发/校验、策略引擎、mTLS client 配置、worker）、测试。
- 配置/运维：`OMNIX_CA_CLIENT_CA_FILE`、agent 端证书/key/CA 路径、策略文件路径、限流参数；`.env.example`/文档。
- 安全：Root 私钥离线；服务端仅持有 trust/leaf；策略默认拒绝；限流防滥用。
