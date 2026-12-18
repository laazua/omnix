# Spec Delta

## ADDED Requirements

### Requirement: 内部签发接口 mTLS 与限流

系统 SHALL 对内部 CA 签发接口（pull/result）提供可配置的 mTLS 客户端证书校验与按 agent 身份限流。

#### Scenario: 启用 mTLS 后校验客户端证书

- **WHEN** Omnix 配置了受信 CA 且 agent 访问内部签发接口
- **THEN** 系统仅接受具备受信 client 证书的请求，未提供或不受信证书的请求被拒绝

#### Scenario: mTLS 与 token 叠加

- **WHEN** 部署同时启用 client 证书校验与 agent token 校验
- **THEN** 系统要求两者同时满足才允许访问内部签发接口

#### Scenario: 超限返回 429

- **WHEN** 同一 agent 身份在限流窗口内超过 pull/result 请求配额
- **THEN** 系统返回 429 并不泄露签发请求内容
