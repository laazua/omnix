# Design

## Context

见 `proposal.md`（Why）。当前 `CloudEncKey()` 对 `OMNIX_ENCRYPTION_KEY` 做 `SHA256` 后作为 AES-256-GCM key，无默认值拒绝、无轮换。云账号与发布凭据都复用该加解密。

## Goals / Non-Goals

**Goals:**
- 拒绝缺失/占位默认加密密钥。
- 支持主密钥+旧密钥解密回退，实现平滑轮换。
- 不破坏现有密文读取。
- 新写入只使用主密钥。

**Non-Goals:**
- 自动批量重加密存量数据（更新时自然重加密）。
- 外部 KMS/HSM。
- 会话密钥轮换（已单独处理）。

## Decisions

### 1) 密钥加载与默认值拒绝
- **选择**：`CloudEncKey`/新 `LoadEncryptionKeys` 拒绝空值和已知占位值（如 `change-me*`、`default` 等与项目 `.env.example` 一致的默认值）。
- **原因**：阻断明显不安全配置。

### 2) 兼容派生 + 轮换回退
- **选择**：支持两种密钥输入：32 字节 base64/hex（推荐，直接作为 key）和普通字符串（兼容旧模式，使用 SHA256 派生）。解密时先用主密钥尝试，再用 `OMNIX_ENCRYPTION_KEY_OLD`（若配置）尝试；加密只用主密钥。
- **原因**：兼容存量密文，提供轮换路径，无需 DB schema 变更。
- **备选**：强制切换到 KDF+salt——需要存储 salt/版本并迁移存量数据，风险更大。

### 3) 启动前校验
- **选择**：在应用启动时校验加密密钥配置有效（若系统功能需要该密钥）；`init-admin` 等不依赖密文的路径不强制。
- **原因**：尽早暴露错误。

## Risks / Trade-offs

- [旧口令式密钥仍可被配置] → 通过拒绝默认值降低风险；文档推荐随机 32 字节密钥。
- [解密回退尝试多个 key] → 仅 1-2 个 key，AES-GCM 认证失败成本可忽略。
- [未自动重加密] → 轮换后旧密文仍可读；更新凭据时会用新密钥重写。

## Migration Plan

- 轮换步骤：设置 `OMNIX_ENCRYPTION_KEY=<new>`、`OMNIX_ENCRYPTION_KEY_OLD=<old>`，重启；确认后移除 OLD。
- 验证：`make fmt vet test`、`go test -race ./internal/store`。

## Open Questions

- 无。
