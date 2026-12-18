# Design

## Context

见 `proposal.md` - Why。分支上已实现 A1 传输方向的基础：Omnix 内部 `/api/internal/ca-sign/pull|result`（token 鉴权）+ `ca-agent` 出站 worker + SSH signer 签发。缺 X.509 mTLS 链、策略与限流。

## Goals / Non-Goals

**Goals:**
- X.509 Root(离线) -> Intermediate -> agent client leaf 的离线管理 CLI。
- Omnix 内部签发 API 支持 mTLS client 校验（可与 token 叠加）与按身份限流。
- ca-agent 支持 mTLS 出站与签发前策略校验（默认拒绝）。

**Non-Goals:**
- 不把 Omnix 对外 Web/API 全面迁移到该 PKI（A1 仅内部链路）。
- 不实现 X.509 自动续期服务/ACME；不实现 SSH 原生证书链（OpenSSH 不支持）。
- 不实现分布式限流（单实例内存/本地即可）。

## Decisions

- **X.509 管理放在 `ca-agent` 子命令（离线执行）**
  - `init-root` / `issue-intermediate` / `issue-client` / `verify`；输出 PEM 文件，私钥 0600。
  - 备选：独立 `pki` 二进制（增加构建物）；选子命令以复用现有 cmd。

- **信任模型（A1）**
  - Root CA 离线，仅签发 Intermediate。
  - Intermediate 签发 client leaf（agent）；Omnix 配置 `OMNIX_CA_CLIENT_CA_FILE` 信任 CA 链。
  - Omnix 服务端 TLS 证书由现有部署/反代负责；本变更只要求 Omnix 能校验 client cert（若启用）。
  - 备选：Root 直签 leaf（小规模可行但不利于轮换）；保留 intermediate 层。

- **mTLS 与 token**
  - `OMNIX_CA_CLIENT_CA_FILE` 配置后启用 client cert 校验；`OMNIX_CA_AGENT_TOKEN` 仍可用；两者都配置时双因素。
  - ca-agent 配置 `OMNIX_MTLS_CERT_FILE`/`OMNIX_MTLS_KEY_FILE`/`OMNIX_MTLS_CA_FILE`。

- **签发策略（ca-agent 本地，fail-closed）**
  - 策略文件（JSON/YAML）字段：`allowed_modes`、`allowed_principals`（精确/通配，按实现选择最小可用）、`max_ttl_seconds`、可选 `allowed_requesters`。
  - 不命中/文件无效 -> denied，不签发。

- **限流（Omnix 内部 API）**
  - 固定窗口计数（per identity = cert subject 或 token 标识）；配置 `OMNIX_CA_SIGN_RATE_LIMIT`（次/窗口）。
  - 备选：令牌桶（更平滑但实现略大）；固定窗口足够且简单。

- **模式（GoF）**
  - 策略校验用策略/规则链（Strategy/Chain of Responsibility 的轻量形式）；限流用中间件/包装器。

## Risks / Trade-offs

- [Root/Intermediate 私钥泄露] → 离线生成、0600、不进仓库；轮换 leaf/intermediate。
- [证书过期导致签发中断] → `verify` 命令+过期检查；部署告警。
- [策略过严阻断发布] → denied 原因可审计；策略文件版本化。
- [限流误伤] → 窗口/阈值可配置；仅作用于 internal API。

## Migration Plan

- 先部署 Omnix（兼容：未配 CA 文件时保持 token 行为）。
- 离线签发证书链，配置 ca-agent mTLS，验证后再开启 Omnix 端强制 mTLS。
- 回滚：移除 `OMNIX_CA_CLIENT_CA_FILE` 恢复 token-only。

## Open Questions

- principal 匹配规则用精确列表还是 glob（实现时按最小可用选择，默认精确列表）。
- 限流窗口粒度（默认 60s）与默认阈值（实现时给保守默认）。
