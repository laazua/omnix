# CA Agent（内网签发代理）沙箱与部署

## 组件

- `omnix`：外网控制面。创建 `ssh_ca_agent` 签发请求；内部接口 `POST /api/internal/ca-sign/pull|result`。
- `ca-agent`：内网 CA 代理。出站拉取请求，按本地策略签发 SSH 证书后回传；不向内网暴露入站端口。

## X.509 证书链（mTLS）

离线生成（Root 私钥离线保管）：

```bash
./ca-agent init-root -cert root.crt -key root.key -cn omnix-root-ca
./ca-agent issue-intermediate -root-cert root.crt -root-key root.key -cert int.crt -key int.key -cn omnix-int-ca
./ca-agent issue-client -ca-cert int.crt -ca-key int.key -cert agent.crt -key agent.key -cn agent-1
./ca-agent issue-server -ca-cert int.crt -ca-key int.key -cert server.crt -key server.key -cn omnix.example.com -dns omnix.example.com
./ca-agent verify -ca-cert int.crt -cert agent.crt
```

## SSH 签发密钥与策略

```bash
./ca-agent init -key ./ca_signer
cat > policy.json <<'JSON'
{"allowed_modes":["user","host"],"allowed_principals":["deploy","ops-*"],"max_ttl_seconds":600}
JSON
```

策略为 fail-closed：文件缺失/无效或不匹配（mode/principal/ttl/requester）则拒绝签发。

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
