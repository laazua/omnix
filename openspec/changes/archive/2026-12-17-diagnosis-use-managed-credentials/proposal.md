# Proposal

## Why

AI 运维诊断连接当前要求手工粘贴 SSH/K8s 密钥并独立加密存储，与“认证管理”中的发布凭证重复维护；SSH 主机的地址、账号也靠手填，资源台账已有的主机信息无法复用。应允许诊断连接直接引用认证管理凭证与资源台账中的主机资源，减少重复录入与漂移，同时保持旧连接兼容。

## What Changes

- 诊断连接支持绑定 `credential_id`（引用认证管理凭证）；新建/编辑绑定凭证时不再保存诊断连接自己的密钥副本。
- 诊断连接支持关联 `resource_ids`（资源台账）；SSH 连接以资源集合作为可诊断主机，发起诊断时选择本次目标主机（仅 1 个时自动选中），主机 IP 从资源推导，端口/用户名从凭证取。
- 诊断执行时：绑定凭证则读取凭证中的认证材料；未绑定则兼容读取旧连接已存密钥（存量连接可继续运行）。新建/编辑连接必须选择认证管理凭证，不再提供手工密钥入口。
- SSH 诊断支持认证管理中的全部 SSH 凭证认证方式：`password`、`private_key`、`ssh_cert`（私钥+证书）与 `ssh_ca_agent`（通过内网 CA agent 出站签发短期证书）；K8s 诊断仅允许引用 `kubernetes` 凭证；凭证类型不匹配时明确报错。
- 为具备诊断连接权限的用户提供凭证选项只读接口（仅元数据，不含 secret），用于下拉选择；后端校验凭证存在与类型匹配。
- 关联资源在诊断时作为上下文（资源名/IP）进入采集报告说明；资源已回收/缺 IP/不属于该连接时明确报错。
- 前端 AI 运维诊断连接表单改为必选认证管理凭证与主机资源（移除“不绑定/手工密钥”入口，不再要求粘贴密钥、不再必填主机地址）；认证凭证下拉按连接类型展示认证管理中的全部可用凭证；发起诊断时选择目标主机；兼容旧连接展示与操作。

## Capabilities

### New Capabilities
<!-- none -->

### Modified Capabilities
- `release-management`: 暴露供诊断引用的凭证选项元数据（不含密钥）。
- `ai-ops-diagnosis`: 诊断连接引用主机资源并推导目标地址，旧连接兼容。
- `web-frontend`: AI 运维诊断连接表单改为选择认证管理凭证与主机资源，发起诊断选择目标主机。

## Impact

- 后端：`internal/store/diagnosis.go`（credential_id/资源解析）、`internal/httpapi/diagnosis.go`（校验、目标主机推导、执行、CA 签发准备）、`internal/diagnosis/collector.go`（认证方式与证书、资源上下文）、`internal/sshauth`（复用 SSH 密钥/证书解析与 CA 签发请求，`internal/releaseexec` 同步复用）、测试。
- 前端：`web/src/views/Assistant.vue`、`web/src/api/client.ts`。
- 安全：凭证密钥/证书不通过选项接口返回；`ssh_ca_agent` 仅使用临时密钥与短期证书，不保存或降级为其他认证；资源选项复用 `/api/resources`（`resource.list` 权限），无权限时退回手填主机。
