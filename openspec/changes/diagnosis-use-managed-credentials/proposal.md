# Proposal

## Why

AI 运维诊断连接当前要求手工粘贴 SSH/K8s 密钥并独立加密存储，与“认证管理”中的发布凭证重复维护。应允许诊断连接直接引用认证管理凭证，减少重复录入与密钥漂移，同时保持旧连接兼容。

## What Changes

- 诊断连接支持绑定 `credential_id`（引用认证管理凭证）；新建/编辑绑定凭证时不再保存诊断连接自己的密钥副本。
- 诊断执行时：绑定凭证则读取凭证中的密钥/账号信息；未绑定则兼容读取旧连接已存密钥（存量连接可继续运行）。
- SSH 诊断仅允许引用 `password`/`private_key` 类型 SSH 凭证；K8s 诊断仅允许引用 `kubernetes` 凭证；`ssh_cert`/`ssh_ca_agent` 暂不支持并明确报错。
- 为具备诊断连接权限的用户提供凭证选项只读接口（仅元数据，不含 secret），用于下拉选择；后端校验凭证存在与类型匹配。
- 前端 AI 运维诊断连接表单改为选择认证管理凭证（不再要求粘贴密钥）。

## Capabilities

### New Capabilities
<!-- none -->

### Modified Capabilities
- `release-management`: 暴露供诊断引用的凭证选项元数据（不含密钥）。
- `web-frontend`: AI 运维诊断连接表单改为选择认证管理凭证，并兼容旧连接展示。

## Impact

- 后端：`internal/store/diagnosis.go`（credential_id/兼容读取）、`internal/httpapi/diagnosis.go`（校验与执行取凭证）、`internal/httpapi/release.go`（凭证选项接口）、测试。
- 前端：`web/src/views/Assistant.vue`、`web/src/api/client.ts`。
- 安全：凭证密钥不通过选项接口返回；不支持的凭证类型明确拒绝。
