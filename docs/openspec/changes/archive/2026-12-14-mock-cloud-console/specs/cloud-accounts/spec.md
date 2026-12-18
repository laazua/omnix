# Spec Delta

## ADDED Requirements

### Requirement: 云账号管理（支持 endpoint）

系统 SHALL 允许管理员创建、查看、编辑、删除云账号。云账号 MUST 包含名称、provider（aliyun/tencent/aws）、AK、SK、regions、启用状态；MAY 包含可选 endpoint（用于沙盒/mock API）。AK/SK MUST 加密存储，列表与详情接口 MUST NOT 返回明文 SK。

#### Scenario: 管理员创建云账号

- **WHEN** 管理员提交合法的云账号信息
- **THEN** 系统保存账号，AK/SK 加密存储，SK 仅显示掩码

#### Scenario: 创建带 endpoint 的沙盒云账号

- **WHEN** 管理员提交包含 endpoint 的云账号信息
- **THEN** 系统保存 endpoint，后续同步使用该 endpoint

#### Scenario: 编辑账号不回显密钥

- **WHEN** 管理员打开编辑页
- **THEN** 系统展示名称/provider/regions/endpoint/启用状态与 AK/SK 掩码，不返回明文 SK；未填写新 SK 时保持原值

#### Scenario: 停用账号

- **WHEN** 管理员停用云账号
- **THEN** 账号保留但不再参与资源同步

#### Scenario: 非管理员访问

- **WHEN** 非 admin 用户访问云账号页面或 API
- **THEN** 系统拒绝并返回权限不足

## REMOVED Requirements

### Requirement: 云账号管理

**Reason**：云账号增加可选 endpoint 字段以支持模拟云平台接入。

**Migration**：旧账号 endpoint 为空，行为与原真实云同步一致。
