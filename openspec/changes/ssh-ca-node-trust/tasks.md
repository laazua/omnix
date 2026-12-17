# Tasks

## 1. 后端公钥读取与下发

- [x] 1.1 新增 SSH CA 公钥读取逻辑（默认 `pki/ssh-ca.pub`，支持 `OMNIX_SSH_CA_PUBKEY_FILE`），校验公钥并返回指纹/内容；验证单测覆盖默认路径、环境变量覆盖、缺失/非法公钥
- [x] 1.2 新增节点信任配置执行逻辑：复用 SSH 凭证认证连接目标主机资源，幂等写入 `/etc/ssh/omnix_ssh_ca.pub` 与 `TrustedUserCAKeys`，`sshd -t` 失败不 reload；验证单测覆盖幂等/校验失败/权限错误/逐台结果

## 2. API 与前端

- [x] 2.1 新增 `GET /api/release/ssh-ca-pubkey` 与 `POST /api/release/ssh-ca-trust`（`system.credentials` 权限，响应不含密钥/私钥）；验证 httpapi 测试覆盖权限、参数校验、成功/失败返回
- [x] 2.2 认证管理页新增“配置节点信任 CA 公钥”入口：展示公钥预览/指纹，选择主机资源与 SSH 凭证并执行，逐台展示结果；验证 `make web` 通过

## 3. 整体验证

- [x] 3.1 运行 `make fmt vet test`，并对涉及 SSH/并发路径补 `go test -race`（相关包）通过；记录未做的真实节点冒烟风险

## Workflow follow-up

- 验收后归档 change 并同步主 specs。

## 风险记录

- 未做真实 SSH 节点冒烟：未在真实主机上验证 `sshd -t`/reload 行为、不同发行版 `systemctl/service` 差异、以及非 root/sudo 权限不足场景；当前以单测+接口测试覆盖参数/幂等脚本/逐台失败分支。
