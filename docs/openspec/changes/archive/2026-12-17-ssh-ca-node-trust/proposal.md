# Proposal

## Why

Omnix 已支持 SSH CA 签发代理，但目标主机信任 CA 公钥仍需人工登录配置，易遗漏且步骤重复。需要在认证管理页提供基于受管主机资源的 CA 公钥下发能力，把 `pki` 中的 SSH CA 公钥幂等安装到所选 SSH 节点。

## What Changes

- 新增 SSH CA 公钥节点信任配置能力：从运行目录 `pki/ssh-ca.pub`（可用 `OMNIX_SSH_CA_PUBKEY_FILE` 覆盖）读取公钥，在所选主机资源上通过所选 SSH 凭证执行幂等安装与 sshd 配置校验/重载。
- 认证管理页新增“配置节点信任 CA 公钥”入口：展示公钥预览/指纹，选择资源与 SSH 凭证，执行后逐台展示结果。
- 不新增通用远程命令执行接口；不暴露 CA 私钥；不自动 sudo。

## Capabilities

### New Capabilities

- `ssh-ca-node-trust`: 通过已有 SSH 凭证将 Omnix 运行目录中的 SSH CA 公钥幂等安装到所选主机资源，并返回逐台执行结果。

### Modified Capabilities

- `web-frontend`: 认证管理页面新增 SSH CA 公钥预览与节点信任配置入口。

## Impact

- 后端：新增公钥读取/下发接口与 SSH 执行逻辑（复用现有 SSH 认证能力/主机资源解析），新增相关测试。
- 前端：`web/src/views/ReleaseAuth.vue`、`web/src/api/client.ts`（如需）增加入口与调用。
- 运行目录：约定 `pki/ssh-ca.pub`（默认）作为受信公钥来源；`pki/` 私钥等文件不对外暴露。
