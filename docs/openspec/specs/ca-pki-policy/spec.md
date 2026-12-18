# ca-pki-policy Specification

## Purpose

定义内网 CA agent 的 X.509 传输信任链管理与 SSH 签发策略约束，确保签发能力可离线签发、可轮换、可审计且默认拒绝越权请求。

## Requirements

### Requirement: X.509 离线证书链管理

系统 SHALL 提供离线 CLI 管理用于 mTLS 的 X.509 证书链：Root CA、Intermediate CA 与 agent client leaf 证书。

#### Scenario: 初始化 Root CA

- **WHEN** 运维在离线环境执行 Root CA 初始化
- **THEN** 系统生成 Root CA 私钥与自签名证书，私钥文件权限受限且不用于在线签发服务

#### Scenario: 签发 Intermediate CA

- **WHEN** 运维使用离线 Root CA 签发 Intermediate CA
- **THEN** 系统生成由 Root CA 签名的 Intermediate CA 证书与私钥，证书可被链校验通过

#### Scenario: 签发 agent client leaf 证书

- **WHEN** 运维使用 Intermediate CA 为指定 agent 身份签发 client 证书
- **THEN** 系统生成可用于 mTLS 客户端认证的 leaf 证书，证书链可验证到 Root CA

#### Scenario: 校验证书链

- **WHEN** 运维执行证书链校验命令
- **THEN** 系统报告证书链是否有效、是否过期以及主体信息

### Requirement: CA agent 签发策略引擎

系统 SHALL 在签发 SSH 证书前按本地策略校验请求，默认拒绝不匹配策略的请求。

#### Scenario: 命中策略允许签发

- **WHEN** 签发请求的 mode、principals、TTL 等字段满足策略
- **THEN** agent 执行签发并返回 signed 结果

#### Scenario: 不命中策略拒绝签发

- **WHEN** 签发请求包含策略不允许的 mode、principal 或超出 TTL 上限
- **THEN** agent 不签发并返回 denied 结果，包含可审计原因

#### Scenario: 策略文件缺失或无效

- **WHEN** agent 启动或加载策略时发现策略文件缺失/无效
- **THEN** agent 拒绝启动或拒绝签发（fail-closed），不以空策略放行

### Requirement: CA agent mTLS 客户端身份

系统 SHALL 支持 ca-agent 使用 X.509 client 证书向 Omnix 内部签发 API 建立 mTLS 连接。

#### Scenario: 配置有效 client 证书

- **WHEN** ca-agent 配置了有效的 client 证书、私钥与 CA 信任链
- **THEN** agent 使用 mTLS 连接 Omnix 内部签发 API 并正常拉取/回传

#### Scenario: client 证书无效

- **WHEN** ca-agent 的 client 证书缺失、过期或不受信任
- **THEN** 连接失败并记录错误，不回传伪造签发结果
