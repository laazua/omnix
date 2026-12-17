# CA Agent（内网签发代理）部署与配置

## 组件与两类密钥/证书

- `omnix`：外网控制面。创建 `ssh_ca_agent` 签发请求；内部接口 `POST /api/internal/ca-sign/pull|result`。
- `ca-agent`：内网 CA 代理。出站轮询拉取请求，按本地策略签发 SSH 证书后回传；不向内网暴露入站端口。

| 类型 | 生成命令 | 文件 | 用途 |
|---|---|---|---|
| X.509 mTLS | `init-root` / `issue-*` | `root/int/agent.crt/server.crt` 等 | `ca-agent <-> Omnix` 传输认证（HTTPS/mTLS） |
| SSH CA signer | `init` | `ca_signer`（私钥）/ `ca_signer.pub`（公钥） | 签发 SSH user/host 证书（SSH 登录信任） |

> 两套体系独立：SSH 登录是否通过取决于目标节点是否信任 `ca_signer.pub`，不是 X.509 证书。

## 1. 生成证书/密钥

### 1.1 X.509 mTLS 链（离线执行，Root 私钥离线保管）

`ca-agent` 使用 ECDSA P-256 生成 X.509 证书（PEM）：

```bash
# Root CA（默认 CN=omnix-root-ca, 3650天）
./ca-agent init-root \
  -cert root.crt -key root.key -cn omnix-root-ca -days 3650

# Intermediate CA（默认 1825天）
./ca-agent issue-intermediate \
  -root-cert root.crt -root-key root.key \
  -cert int.crt -key int.key -cn omnix-int-ca -days 1825

# agent 客户端证书（ClientAuth，给 ca-agent）
./ca-agent issue-client \
  -ca-cert int.crt -ca-key int.key \
  -cert agent.crt -key agent.key -cn agent-1 -days 365 \
  [-dns a,b] [-ips 1.2.3.4]

# Omnix 服务端证书（ServerAuth，给 Omnix HTTPS）
./ca-agent issue-server \
  -ca-cert int.crt -ca-key int.key \
  -cert server.crt -key server.key -cn omnix.example.com \
  -dns omnix.example.com -days 365 [-ips ...]

# 校验
./ca-agent verify -ca-cert int.crt -cert agent.crt
```

### 1.2 SSH CA 签发密钥（agent 持有私钥，公钥分发给目标主机）

```bash
./ca-agent init -key ./ca_signer
# 产物：./ca_signer（私钥，0600） ./ca_signer.pub（公钥，0644）
```

- `-key` 可自定义路径/文件名，不必叫 `ca_signer`；公钥固定输出为 `<key>.pub`。
- 运行时通过 `OMNIX_CA_SIGNER_KEY_FILE` 指定私钥路径。
- `init` 生成 ed25519 SSH CA signer key；ca-agent 签发证书时在进程内使用 Go `crypto/ssh` 签名（`SignCert`），不执行 `ssh-keygen -s`。手工等价示意：

```bash
ssh-keygen -s ca_key -I "request-id" -n "deploy" -V +600s id_ed25519.pub
# 对应：CA私钥 / KeyId / principals / ttl / 待签公钥
```

### 1.3 签发策略（fail-closed）

```bash
cat > policy.json <<'JSON'
{
  "allowed_modes": ["user", "host"],
  "allowed_principals": ["deploy", "ops-*"],
  "max_ttl_seconds": 600,
  "allowed_requesters": []
}
JSON
```

策略文件缺失/无效，或 mode/principal/ttl/requester 不匹配时拒绝签发；`OMNIX_CA_MAX_TTL_SECONDS` 也会限制实际签发 TTL。

## 2. 配置 Omnix（服务端）

```bash
# HTTPS（cert/key 必须成对）
export OMNIX_TLS_CERT_FILE=./server.crt
export OMNIX_TLS_KEY_FILE=./server.key

# 信任 agent 客户端证书的 CA（配置后启用客户端证书校验）
export OMNIX_CA_CLIENT_CA_FILE=./int.crt

# 内部签发接口 token（可与 mTLS 叠加）
export OMNIX_CA_AGENT_TOKEN=replace-me

# 内部签发接口限流（按 agent 身份+路径，每分钟，默认 120）
export OMNIX_CA_SIGN_RATE_LIMIT=120

./omnix
```

内部签发接口（`/api/internal/ca-sign/pull|result`）鉴权规则：
- 仅 token：`X-CA-Agent-Token` 或 `Authorization: Bearer <token>` 必须正确。
- 仅 mTLS：必须提供受信客户端证书（CN 作为 agent 身份）。
- mTLS + token：两者都必须通过。
- 都未配置：拒绝。

## 3. 配置 ca-agent（内网）

```bash
export OMNIX_BASE_URL=https://omnix.example.com      # 必填

# SSH 签发 CA 私钥 + 策略（必填）
export OMNIX_CA_SIGNER_KEY_FILE=./ca_signer
export OMNIX_CA_POLICY_FILE=./policy.json

# 访问 Omnix 的 token（未配置 mTLS 客户端证书时必填）
export OMNIX_CA_AGENT_TOKEN=replace-me

# mTLS 客户端证书（cert/key 必须成对）；CA 用于信任 Omnix 服务端证书
export OMNIX_MTLS_CERT_FILE=./agent.crt
export OMNIX_MTLS_KEY_FILE=./agent.key
export OMNIX_MTLS_CA_FILE=./root.crt

# 可选
export OMNIX_CA_AGENT_ID=agent-1
export OMNIX_CA_MAX_TTL_SECONDS=86400
export OMNIX_CA_POLL_INTERVAL_SECONDS=3

./ca-agent serve
```

启动校验：`OMNIX_BASE_URL`、`OMNIX_CA_SIGNER_KEY_FILE`、`OMNIX_CA_POLICY_FILE` 必填；`OMNIX_CA_AGENT_TOKEN` 与 mTLS 客户端证书至少配置一种；`OMNIX_MTLS_CERT_FILE/KEY` 必须成对。

## 4. Omnix 中如何使用 SSH CA 认证

- `ssh_cert`（静态）：在凭证 secret 中直接填“私钥 + SSH 证书”，Omnix 拆分后直接认证。
- `ssh_ca_agent`（动态）：在凭证中配置 `ca_mode/principals/ttl_seconds`（meta）；执行发布/诊断时 Omnix 生成临时密钥对和 `release_sign_request`（含公钥/模式/principals/ttl），ca-agent 签发后回传证书，Omnix 用“临时私钥 + 返回证书”连接。诊断场景签发失败不会创建诊断 run。

## 5. 目标节点 SSH 信任配置

### user 证书模式（节点信任 CA 签发的用户证书）

```bash
# 1. 分发 CA 公钥到节点
scp ca_signer.pub root@node:/etc/ssh/ca_signer.pub

# 2. 配置 sshd 信任该 CA
echo 'TrustedUserCAKeys /etc/ssh/ca_signer.pub' | sudo tee -a /etc/ssh/sshd_config

# 3. 重载 sshd
sudo systemctl reload sshd
```

连接时使用“私钥 + CA 签发的证书”（Omnix 执行器会自动传入）：

```bash
ssh -i id_ed25519 -o CertificateFile=id_ed25519-cert.pub deploy@node
```

### host 证书模式（客户端信任节点主机证书）

```bash
# 节点 sshd 配置 host 证书
HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub
```

客户端 `known_hosts` 信任 CA：

```text
@cert-authority *.example.com ssh-ed25519 AAAA...CA_PUBLIC_KEY...
```

> 还需确保签发请求的 principal、TTL、证书类型与策略/目标主机配置一致，否则会被策略拒绝或 SSH 拒绝。

## 6. 本地沙箱联调

```bash
make ca-sandbox
```

脚本会本地构建、签发证书/密钥、启动 HTTPS+mTLS 的 omnix 与 ca-agent，插入一条签发请求并等待 `signed`。

## 7. 常见启动问题

### `http: TLS handshake error ... client sent an HTTP request to an HTTPS server`

Omnix 配置了 `OMNIX_TLS_CERT_FILE/KEY` 时服务端是 HTTPS。排查：

- `ca-agent` 的 `OMNIX_BASE_URL` 必须是 `https://...`（不要用 `http://`）。
- 浏览器访问登录页也要用 `https://<host>:<port>`；本地自签证书需手动信任。
- 若本地不启用 TLS：同时移除 Omnix 的 `OMNIX_TLS_CERT_FILE/KEY`，并把 `OMNIX_BASE_URL` 改回 `http://...`。

### `tls: failed to verify certificate: x509: cannot validate certificate for 127.0.0.1 because it doesn't contain any IP SANs`

服务端证书缺少 IP/DNS SAN。重新签发 server 证书并重启 Omnix：

```bash
./ca-agent issue-server \
  -ca-cert ./pki/root.crt -ca-key ./pki/root.key \
  -cert ./pki/server.crt -key ./pki/server.key \
  -cn localhost -dns localhost -ips 127.0.0.1 -days 365
```

`-ca-cert/-ca-key` 要与签发该证书时使用的 CA 一致；`ca-agent` 的 `OMNIX_MTLS_CA_FILE` 需信任该 CA 链。
