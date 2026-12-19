# ssh-ca-node-trust Specification

## Purpose

提供将 Omnix 运行目录中的 SSH CA 公钥幂等安装到所选 SSH 主机的能力，使节点可信任该 CA 签发的 SSH 证书。

## Requirements

### Requirement: SSH CA 公钥来源

系统 SHALL 从 Omnix 运行目录读取 SSH CA 公钥文件用于节点信任配置。公钥路径 MUST 支持 `OMNIX_SSH_CA_PUBKEY_FILE` 环境变量覆盖，默认值为 `pki/ssh-ca.pub`（相对运行目录）。系统 MUST 仅使用该公钥文件，不得读取或暴露 CA 私钥。

#### Scenario: 读取默认公钥

- **WHEN** 未配置 `OMNIX_SSH_CA_PUBKEY_FILE` 且 `pki/ssh-ca.pub` 存在
- **THEN** 系统读取该文件作为待下发的 SSH CA 公钥

#### Scenario: 公钥文件缺失或无效

- **WHEN** 配置的公钥文件不存在、不可读或内容不是合法 SSH 公钥
- **THEN** 系统拒绝执行并返回明确错误，不对目标主机做任何修改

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

### Requirement: 配置接口权限与范围

系统 SHALL 仅向具备 `system.credentials` 权限的用户提供 SSH CA 公钥预览与节点配置信息/执行接口。接口响应 MUST NOT 包含 CA 私钥或所选凭证密钥。

#### Scenario: 无权限拒绝

- **WHEN** 不具备 `system.credentials` 权限的用户调用公钥预览或节点配置接口
- **THEN** 系统拒绝请求

#### Scenario: 目标资源无效

- **WHEN** 用户选择的资源不存在、无可用 IP 或凭证不可用于 SSH 登录
- **THEN** 系统拒绝该目标并返回明确错误

### Requirement: 节点信任配置状态记录与回显
系统 SHALL 持久化每个目标资源最近一次 SSH CA 信任配置结果（至少包含资源 ID、状态、消息、时间），并提供查询接口供具备 `system.credentials` 权限的用户读取。该状态表示 Omnix 记录的上次配置结果，不要求实时探测目标主机。

#### Scenario: 配置后记录结果
- **WHEN** 用户对某主机执行节点信任配置并得到成功或失败结果
- **THEN** 系统持久化该资源的最新配置状态与时间，后续查询可返回该记录

#### Scenario: 刷新或重启后可回显
- **WHEN** 用户刷新页面或 Omnix 服务重启后再次打开信任配置弹窗
- **THEN** 前端可通过查询接口获取历史状态并标记已配置/失败主机

#### Scenario: 未配置主机无标记
- **WHEN** 某资源尚无信任配置记录
- **THEN** 查询结果不包含该资源的成功标记
