# Spec Delta

## MODIFIED Requirements

### Requirement: 云账号管理（支持 endpoint）

系统 SHALL 允许管理员创建、查看、编辑、删除云账号。云账号 MUST 包含名称、provider（aliyun/tencent/aws）、AK、SK、regions、启用状态；MAY 包含可选 endpoint（用于沙盒/mock API）。AK/SK MUST 加密存储，列表与详情接口 MUST NOT 返回明文 SK。配置 endpoint 时，系统 MUST 仅接受显式的 `http` 或 `https` 地址，并 MUST 拒绝指向本地、环回、链路本地、内网或云元数据等非预期目标的地址；使用 endpoint 同步时，系统 MUST 限制响应体大小并拒绝超限响应。

#### Scenario: 管理员创建云账号

- **WHEN** 管理员提交合法的云账号信息
- **THEN** 系统保存账号，AK/SK 加密存储，SK 仅显示掩码

#### Scenario: 创建带 endpoint 的沙盒云账号

- **WHEN** 管理员提交包含 endpoint 的合法云账号信息
- **THEN** 系统保存 endpoint，后续同步使用该 endpoint

#### Scenario: 拒绝不安全的 endpoint

- **WHEN** 管理员提交的 endpoint 不是 http/https，或其目标属于本地/环回/内网/链路本地/元数据地址
- **THEN** 系统拒绝保存或拒绝使用该 endpoint，并返回可理解错误，不发起对该目标的同步请求

#### Scenario: endpoint 响应超限被拒绝

- **WHEN** endpoint 同步返回的响应体超过系统允许的大小上限
- **THEN** 系统终止该次读取并将同步结果标记为失败，不将超限内容写入资源数据

#### Scenario: 编辑账号不回显密钥

- **WHEN** 管理员打开编辑页
- **THEN** 系统展示名称/provider/regions/endpoint/启用状态与 AK/SK 掩码，不返回明文 SK；未填写新 SK 时保持原值

#### Scenario: 停用账号

- **WHEN** 管理员停用云账号
- **THEN** 账号保留但不再参与资源同步

#### Scenario: 非管理员访问

- **WHEN** 非 admin 用户访问云账号页面或 API
- **THEN** 系统拒绝并返回权限不足
