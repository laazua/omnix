# Proposal

## Why

当前加密密钥派生仅为 `SHA256(OMNIX_ENCRYPTION_KEY)`（#22），且未拒绝空值/默认占位值（#17）。这使云账号/发布凭据密文依赖弱口令式配置，且缺少轮换路径。需要在不破坏现有密文可解密的前提下收口配置风险并提供可操作的密钥轮换机制。

## What Changes

- 启动/加解密前校验 `OMNIX_ENCRYPTION_KEY`：拒绝缺失、空值、已知占位默认值。
- 支持密钥轮换：主密钥用于新加密；可选旧密钥（`OMNIX_ENCRYPTION_KEY_OLD`）仅用于解密回退，便于平滑轮换。
- 支持显式密钥材料格式（推荐 base64/hex 编码的 32 字节随机密钥）；兼容现有 SHA256(字符串) 派生用于读取旧密文（避免破坏存量数据）。
- 补齐测试与文档（轮换步骤、密钥生成方式）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `cloud-accounts`: 云凭证加密配置必须安全有效，并支持不中断存量数据的密钥轮换。

## Impact

- 后端：`internal/store/cloud_account.go`（密钥加载/加解密）、`internal/store/release.go`/相关调用路径、可能的启动校验（`internal/app/run.go`）。
- 测试：`internal/store/*_test.go`。
- 文档：README/.env.example。
- 非范围：会话/CSRF 密钥轮换；外部 KMS；自动批量重加密任务（可后续）。
