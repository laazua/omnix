# Spec Delta

## ADDED Requirements

### Requirement: 诊断连接引用主机资源

系统 SHALL 支持诊断连接关联资源台账中的零个或多个资源。对 SSH 连接，关联资源集合 MUST 作为可诊断主机集合；发起诊断时 MUST 确定本次目标资源并从资源推导主机地址，旧连接（未关联资源但已配置主机）MUST 继续可执行。

#### Scenario: 选择主机资源创建 SSH 连接

- **WHEN** 具备诊断连接管理权限的用户创建 SSH 连接、选择认证凭证并关联一个或多个当前持有资源
- **THEN** 系统保存连接与资源关联，响应返回脱敏后的连接信息与 `resource_ids`

#### Scenario: 从资源推导目标主机

- **WHEN** 用户对已关联资源的 SSH 连接发起诊断并选择目标资源
- **THEN** 系统以该资源的 `ip`（为空时取 `private_ip`）作为主机地址，端口取凭证端口（缺省 22），用户名取凭证用户名，并将该资源记为诊断记录的关联资源

#### Scenario: 唯一资源自动选中

- **WHEN** SSH 连接仅关联一个资源且发起诊断未显式指定 `resource_id`
- **THEN** 系统以该唯一资源作为本次目标主机

#### Scenario: 多资源必须选择目标

- **WHEN** SSH 连接关联多个资源而发起诊断未指定 `resource_id`
- **THEN** 系统拒绝执行并提示选择目标主机

#### Scenario: 目标资源不属于连接

- **WHEN** 发起诊断传入的 `resource_id` 不在该连接的关联资源集合中
- **THEN** 系统拒绝执行

#### Scenario: 目标资源不可用

- **WHEN** 目标资源已回收（`released_at` 非空）、已被删除或缺少可用 IP
- **THEN** 系统拒绝执行并返回明确原因，不静默替换目标主机

#### Scenario: 旧连接兼容

- **WHEN** 用户对未关联资源、仅有手填主机信息的存量 SSH/K8s 连接发起诊断
- **THEN** 系统沿用连接自身的主机/端口/用户名与已存密钥或绑定凭证执行

#### Scenario: K8s 连接关联资源仅作上下文

- **WHEN** 用户为 K8s 连接关联资源并发起诊断
- **THEN** 系统不使用资源推导主机地址（仍使用 kubeconfig 与 `kube_context`），仅将资源信息作为诊断上下文记录

#### Scenario: 资源上下文进入诊断报告依据

- **WHEN** 诊断使用了目标资源
- **THEN** 传给模型的诊断输入包含资源名称与地址作为上下文，不包含任何凭证密钥

### Requirement: SSH 诊断支持认证管理全部 SSH 凭证

系统 SHALL 支持 SSH 诊断引用认证管理中所有 SSH 认证方式的凭证：`password`、`private_key`、`ssh_cert`、`ssh_ca_agent`。凭证类型不匹配（如 K8s 凭证用于 SSH 连接）时 MUST 明确报错。

#### Scenario: 使用 ssh_cert 凭证执行诊断

- **WHEN** SSH 连接绑定 `ssh_cert` 凭证并发起诊断
- **THEN** 系统从凭证 secret 拆分私钥与证书，构造 SSH 证书签名器连接目标主机，用户名与端口取自凭证

#### Scenario: 使用 ssh_ca_agent 凭证签发并执行诊断

- **WHEN** SSH 连接绑定 `ssh_ca_agent` 凭证并发起诊断
- **THEN** 系统生成临时密钥、按凭证 `meta_json` 创建签发请求并等待内网 CA agent 回传证书，校验格式后使用临时密钥与证书执行只读采集

#### Scenario: ssh_ca_agent 签发失败不降级

- **WHEN** `ssh_ca_agent` 签发被拒绝、返回无效证书或超时/请求取消
- **THEN** 系统明确返回失败原因，不降级为其他认证方式，且不创建诊断记录

#### Scenario: 存量旧连接继续兼容

- **WHEN** 存量连接未绑定凭证（`credential_id=0`）且保存了旧密码或私钥 secret
- **THEN** 系统按旧认证材料自动识别并继续执行诊断
