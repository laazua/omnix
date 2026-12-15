# Spec Delta

## MODIFIED Requirements

### Requirement: 多通道发送与固定收件人

系统 SHALL 支持邮件、钉钉、飞书、企业微信通道；每个通道的目标/凭证由环境变量固定配置。未配置的通道 MUST 被跳过且不影响其他通道。发送结果、日志与错误信息 MUST NOT 暴露 webhook 完整 URL、token、密钥或其他敏感凭证。

#### Scenario: 多通道发送

- **WHEN** 多个通道已配置且汇总非空
- **THEN** 系统向每个已配置通道发送同一份汇总内容，并记录每个通道的发送结果

#### Scenario: 通道未配置

- **WHEN** 某通道缺少必要环境变量
- **THEN** 系统跳过该通道并记录原因，不导致整体任务 panic

#### Scenario: 发送失败隔离

- **WHEN** 某通道发送失败
- **THEN** 系统记录失败原因并继续发送其他通道

#### Scenario: 失败信息不泄露密钥

- **WHEN** webhook 通道发送失败且底层错误包含目标地址或凭证信息
- **THEN** 系统返回/记录的结果仅包含通道名与脱敏后的失败原因，不包含 webhook 完整 URL 或 token
