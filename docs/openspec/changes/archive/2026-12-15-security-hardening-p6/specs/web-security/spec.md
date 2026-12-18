# Spec Delta

## ADDED Requirements

### Requirement: 认证输入大小限制

系统 SHALL 对认证相关请求体与密码输入施加明确大小上限。系统 MUST 在执行密码哈希/KDF 前拒绝超长密码，并对 JSON 请求体设置合理上限，防止超大输入导致 CPU/内存放大。

#### Scenario: 超长密码被拒绝

- **WHEN** 客户端提交超过允许长度的密码进行登录或密码设置
- **THEN** 系统拒绝请求并返回明确错误，不执行昂贵的密码哈希计算

#### Scenario: 超大请求体被拒绝

- **WHEN** 客户端提交超过上限的 JSON 请求体
- **THEN** 系统拒绝请求并返回 4xx 错误
