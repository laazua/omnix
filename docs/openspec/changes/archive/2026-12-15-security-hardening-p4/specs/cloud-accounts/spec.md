# Spec Delta

## MODIFIED Requirements

### Requirement: 云凭证加密与脱敏

系统 SHALL 使用 `OMNIX_ENCRYPTION_KEY` 对云账号 secret 做对称加密后存储；系统 MUST NOT 在 API 响应、日志或错误信息中暴露明文 secret 或完整 access key。系统 MUST 拒绝缺失或已知不安全占位值的加密密钥。系统 SHALL 支持通过可选旧密钥解密存量密文以完成平滑轮换，新写入 MUST 使用当前主密钥。

#### Scenario: 密钥加密存储

- **WHEN** 管理员保存云账号 secret
- **THEN** 数据库中仅存储密文与必要的加密元数据，不存储明文 secret

#### Scenario: 列表脱敏

- **WHEN** 系统返回云账号信息
- **THEN** `access_key_id` 仅显示掩码（保留末 4 位），secret 不出现在响应中

#### Scenario: 未配置加密密钥

- **WHEN** `OMNIX_ENCRYPTION_KEY` 未配置或为已知占位默认值，且系统尝试加解密云账号 secret
- **THEN** 系统拒绝该操作并提示需要配置安全的 `OMNIX_ENCRYPTION_KEY`

#### Scenario: 密钥轮换后可读取旧密文

- **WHEN** 管理员配置新的 `OMNIX_ENCRYPTION_KEY` 并将旧密钥配置为 `OMNIX_ENCRYPTION_KEY_OLD`
- **THEN** 系统可解密旧密钥加密的存量密文，且新保存的 secret 使用新主密钥加密
