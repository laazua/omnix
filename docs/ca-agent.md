# CA Agent（内网签发代理）沙箱与部署

## 组件

- `omnix`：外网控制面。创建 `ssh_ca_agent` 签发请求；内部接口 `POST /api/internal/ca-sign/pull|result`。
- `ca-agent`：内网 CA 代理。出站拉取请求，按本地策略签发 SSH 证书后回传；不向内网暴露入站端口。

## `ca-agent serve` 环境变量

| 环境变量 | 必填 | 作用 |
|---|---|---|
| `OMNIX_BASE_URL` | 是 | Omnix 地址（如 `https://omnix.example.com`） |
| `OMNIX_CA_SIGNER_KEY_FILE` | 是 | SSH 证书签发私钥（`ca_signer`） |
| `OMNIX_CA_POLICY_FILE` | 是 | 签发策略 JSON（fail-closed） |
| `OMNIX_CA_AGENT_TOKEN` | 条件必填 | 访问 Omnix 内部签发接口的 token；未配置 mTLS 客户端证书时必须配置 |
| `OMNIX_MTLS_CERT_FILE` | 可选(成对) | agent mTLS 客户端证书 |
| `OMNIX_MTLS_KEY_FILE` | 可选(成对) | agent mTLS 客户端私钥（与证书必须同时配置） |
| `OMNIX_MTLS_CA_FILE` | 可选 | 信任 Omnix 服务端证书的 CA（HTTPS/mTLS 时建议配置） |
| `OMNIX_CA_MAX_TTL_SECONDS` | 否 | 允许签发的最大 TTL，默认 `86400` |
| `OMNIX_CA_POLL_INTERVAL_SECONDS` | 否 | 轮询间隔秒数，默认 `3` |
| `OMNIX_CA_AGENT_ID` | 否 | agent 标识（上报用） |

> 不带子命令时 `ca-agent` 默认进入 `serve` 模式，因此缺少 `OMNIX_BASE_URL` 会直接报错。

## 证书/密钥生成

### 1) X.509 mTLS 链（离线执行，Root 私钥离线保管）

```bash
./ca-agent init-root          -cert root.crt -key root.key -cn omnix-root-ca -days 3650
./ca-agent issue-intermediate -root-cert root.crt -root-key root.key \
                              -cert int.crt  -key int.key  -cn omnix-int-ca -days 1825
./ca-agent issue-client       -ca-cert int.crt -ca-key int.key \
                              -cert agent.crt -key agent.key -cn agent-1 -days 365
# Omnix 服务端 HTTPS 证书
./ca-agent issue-server       -ca-cert int.crt -ca-key int.key \
                              -cert server.crt -key server.key -cn omnix.example.com \
                              -dns omnix.example.com -days 365
./ca-agent verify -ca-cert int.crt -cert agent.crt
```

### 2) SSH 签发密钥（内网 agent 持有私钥；公钥分发给目标主机信任）

```bash
./ca-agent init -key ./ca_signer
# 产物：./ca_signer（私钥，0600） ./ca_signer.pub（公钥）
```

### 3) 策略文件（最小示例，fail-closed）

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

策略为 fail-closed：文件缺失/无效，或 mode/principal/ttl/requester 不匹配时拒绝签发。

## 运行

Omnix（启用内部接口 mTLS + token 双因素可选）：

```bash
export OMNIX_TLS_CERT_FILE=./server.crt
export OMNIX_TLS_KEY_FILE=./server.key
export OMNIX_CA_CLIENT_CA_FILE=./int.crt      # 信任签发 agent client 的 CA
export OMNIX_CA_AGENT_TOKEN=replace-me
export OMNIX_CA_SIGN_RATE_LIMIT=120           # 单实例内存固定窗口(每分钟)
```

ca-agent（内网）：

```bash
export OMNIX_BASE_URL=https://omnix.example.com
export OMNIX_CA_AGENT_TOKEN=replace-me
export OMNIX_CA_SIGNER_KEY_FILE=./ca_signer
export OMNIX_CA_POLICY_FILE=./policy.json
export OMNIX_MTLS_CERT_FILE=./agent.crt
export OMNIX_MTLS_KEY_FILE=./agent.key
export OMNIX_MTLS_CA_FILE=./root.crt           # 信任 Omnix 服务端证书链的 CA
./ca-agent serve
```

## 本地沙箱联调

```bash
make ca-sandbox
```

脚本会本地构建、签发证书/密钥、启动 HTTPS+mTLS 的 omnix 与 ca-agent，插入一条签发请求并等待 `signed`。
