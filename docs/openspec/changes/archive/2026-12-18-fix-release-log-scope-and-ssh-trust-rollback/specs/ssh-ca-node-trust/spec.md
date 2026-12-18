# Spec Delta

## MODIFIED Requirements

### Requirement: 节点信任配置执行

系统 SHALL 允许具备凭证管理权限的用户选择一个或多个 SSH 主机资源，并提供用于本次登录的用户名与密码（可选端口，默认 22），对每台主机幂等安装 SSH CA 公钥并使 sshd 信任该公钥。执行 MUST 仅使用本次输入的密码认证登录目标主机，不得读取凭证列表中的凭证密钥，不得提供通用任意命令执行入口。

#### Scenario: 幂等安装并生效

- **WHEN** 用户对所选主机发起配置且提供的用户名/密码可连接
- **THEN** 系统将公钥写入 `/etc/ssh/omnix_ssh_ca.pub`（0644），确保 `sshd_config` 含 `TrustedUserCAKeys /etc/ssh/omnix_ssh_ca.pub`，执行 `sshd -t`，校验通过后重载 sshd，并返回该主机成功结果

#### Scenario: 已配置时不重复破坏

- **WHEN** 目标主机已存在相同公钥文件且 `sshd_config` 已包含对应 `TrustedUserCAKeys` 配置
- **THEN** 系统不重复追加配置行，并返回已是期望状态的成功结果

#### Scenario: 单主机失败不阻断其他主机

- **WHEN** 批量配置中某台主机连接失败、权限不足或 sshd 校验失败
- **THEN** 系统记录该主机失败原因并继续处理其余主机，最终返回逐台结果

#### Scenario: sshd 校验失败不重载

- **WHEN** 写入配置后 `sshd -t` 校验失败
- **THEN** 系统不执行 sshd 重载并返回失败原因

#### Scenario: sshd 校验失败时回滚本次变更

- **WHEN** 本次执行已写入 CA 公钥或 `sshd_config`，但随后 `sshd -t` 校验失败
- **THEN** 系统回滚本次写入的 `sshd_config` 与 CA 公钥变更，返回失败结果，且后续再次执行时不会因残留文件被误判为已配置而跳过校验
