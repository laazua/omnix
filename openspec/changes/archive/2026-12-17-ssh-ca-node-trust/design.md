# Design

## Context

见 `proposal.md`。当前 `pki/ssh-ca.pub` 已存在于运行目录，但后端/前端均无读取与下发逻辑；认证管理页仅管理凭证与签发记录。SSH 执行能力已存在于诊断与发布模块，可复用 SSH 认证方式（密码/私钥/证书/CA agent）建立连接。

## Goals / Non-Goals

**Goals:**
- 提供固定动作接口：读取本地 CA 公钥并在所选主机上幂等配置 `TrustedUserCAKeys`。
- 复用现有资源与 SSH 凭证模型，逐台返回结果。
- 不暴露私钥/凭证密钥，不提供通用远程命令执行。

**Non-Goals:**
- 不支持上传/替换 CA 私钥或公钥。
- 不自动 sudo、不管理 sudo 密码。
- 不做后台任务编排（请求内同步执行，逐台处理）。

## Decisions

- **公钥来源**：`OMNIX_SSH_CA_PUBKEY_FILE`，默认 `pki/ssh-ca.pub`。读取后校验为合法 SSH 公钥（`ssh.ParseAuthorizedKey`），同时计算指纹供预览；仅读公钥。
- **接口**：`GET /api/release/ssh-ca-pubkey` 返回 `{path, fingerprint, public_key}`（仅公钥）；`POST /api/release/ssh-ca-trust` 接收 `{credential_id, resource_ids}`，按资源逐台执行并返回 `{results:[{resource_id,name,host,status,message}]}`。权限复用 `system.credentials`。
- **执行方式**：按资源取 IP（`ip`/`private_ip`），端口/用户名/认证来自所选 SSH 凭证；使用 Go `x/crypto/ssh` 建立连接（复用现有 SSH 认证组装逻辑）。每台主机执行固定脚本：写 `/etc/ssh/omnix_ssh_ca.pub`（内容一致则跳过），确保 `sshd_config` 存在唯一 `TrustedUserCAKeys /etc/ssh/omnix_ssh_ca.pub`（缺失才追加），`sshd -t` 通过后 reload（`systemctl reload sshd || service sshd reload || service ssh reload`）；任一步失败则该主机失败且不 reload（校验失败时）。
- **幂等/安全**：不使用 shell 拼接公钥内容（通过 stdin/base64 或安全传输写文件）；不记录公钥私密内容外的凭证明文；错误信息做截断。

## Risks / Trade-offs

- [远端需 root 权限] → 不自动 sudo，失败时明确返回权限/命令错误。
- [sshd 配置差异] → 仅追加标准 `TrustedUserCAKeys` 行并先 `sshd -t`；校验失败不 reload，降低锁死风险（但已写入的文件保留）。
- [批量执行耗时] → 请求内逐台执行并设置单主机超时；主机数量过多时前端显示进行中，后续如需要再演进为任务化。
