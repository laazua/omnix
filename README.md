# Omnix 运维平台

运维组自用的资源台账：统一录入服务器 / 云主机 / 数据库等资源，支持搜索、筛选、CSV 导入导出、操作日志，以及资源申请与回收工单。

技术栈：Go 1.26 + SQLite（`modernc.org/sqlite`，纯 Go，无 cgo），可选 PostgreSQL（`OMNIX_DB_DRIVER=postgres`）；前端 Vue 3 + TypeScript + Vite。前后端构建统一由根目录 `Makefile` 驱动。

## 打包

```bash
make build
```

产出前端静态资源 `web/dist` 与后端二进制 `./omnix`。服务运行时从 `web/dist` 提供页面，两者需配套构建。

`make help` 查看全部目标。

## 模拟云平台沙盒

用于本地模拟阿里云/腾讯云/AWS 控制台，配合 Omnix 演示“云账号同步 → 资源管理”链路（不调用真实云 SDK）。

1. 启动模拟云平台（独立服务）：

```bash
# 必须显式设置安全密码（拒绝空值/默认弱密码）；默认仅监听 127.0.0.1:8793
CLOUD_SANDBOX_PASSWORD='<strong-password>' make cloud-sandbox
# 可用 CLOUD_SANDBOX_ADDR / CLOUD_SANDBOX_DB / CLOUD_SANDBOX_USER / CLOUD_SANDBOX_PASSWORD 覆盖
```

2. 打开 `http://127.0.0.1:8793` 登录，在阿里云/腾讯云/AWS 页签下创建测试实例。

3. 启动 Omnix（沙盒模式，允许本地 endpoint）：

```bash
OMNIX_DB=./data/omnix.db \
OMNIX_SECRET="$(openssl rand -hex 32)" \
OMNIX_ENCRYPTION_KEY="$(openssl rand -base64 32)" \
OMNIX_CLOUD_MODE=sandbox \
OMNIX_ADDR=127.0.0.1:8787 \
./omnix
```

   进入“资源管理 → 云账号”新增账号：
   - Provider 选 `aliyun` / `tencent` / `aws`
   - Endpoint 填 `http://127.0.0.1:8793`（模拟云平台地址）
   - AK/SK/区域按需填写（endpoint 模式下不会调用真实云）

4. 在“资源台账”点击“同步云资源”，选择全部或指定账号同步，即可把模拟云平台中的实例同步到 Omnix，再进行资源/工单/RBAC/动作等操作。

说明：模拟云平台数据存放在独立 `cloud-sandbox.db`；Omnix 数据仍在自己的 `omnix.db`，两者隔离。

## CA 签发代理（SSH CA / mTLS）

内网 `ca-agent` 出站拉取签发请求，Omnix 不持有 CA 私钥；支持 X.509 mTLS（Root/Intermediate 离线签发）+ token 双因素、单实例内存固定窗口限流、最小通配策略（fail-closed）。

```bash
make ca-agent      # 构建
make ca-sandbox    # 本地 HTTPS+mTLS 联调沙箱
```

详见 [docs/ca-agent.md](docs/ca-agent.md)。

## 配置与安全

- `OMNIX_SECRET` 为必填项，必须设置为非默认的强随机值（如 `openssl rand -hex 32`）；缺失或默认值时服务拒绝启动。
- `OMNIX_ADMIN_USER` / `OMNIX_ADMIN_PASSWORD` 仅用于首次引导创建管理员：管理员已存在时不会覆盖密码/角色；密码不能为空。建议初始化后移除环境变量。
- 首次初始化也可使用：`OMNIX_ADMIN_PASSWORD='<pw>' ./omnix init-admin <username>`（或通过 stdin 提供密码；不再支持命令行参数传密码）。
- 云账号 `endpoint` 仅允许 `http/https` 外部地址；本地/内网/元数据地址默认拒绝（`OMNIX_CLOUD_MODE=sandbox` 时允许本地沙盒地址）。
- 反向代理部署时可配置 `OMNIX_TRUSTED_PROXIES`（IP/CIDR，逗号分隔）；仅信任这些代理传入的 `X-Forwarded-For` 用于登录限速。
- 会话默认有效期 `12h`（可用 `OMNIX_SESSION_TTL` 调整）；密码/角色变更后旧会话失效。HTTPS（含可信代理 `X-Forwarded-Proto=https`）下会话 cookie 自动启用 `Secure`。
- `OMNIX_ENCRYPTION_KEY` 必填（禁止默认占位值）。推荐使用 32 字节随机密钥；轮换时配置 `OMNIX_ENCRYPTION_KEY_OLD` 以解密存量密文，新写入使用新密钥。
