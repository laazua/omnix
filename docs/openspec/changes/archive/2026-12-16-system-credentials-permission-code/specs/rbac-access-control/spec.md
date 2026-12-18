# Spec Delta

## MODIFIED Requirements

### Requirement: 权限点定义与管理
系统 SHALL 支持权限点的增删改查。权限点 MUST 包含唯一 `code`、名称、类型（`group` 或 `page`）及可选父权限；`code` MUST 保持唯一且符合命名规则。

#### Scenario: 创建权限点
- **WHEN** 管理员提交合法的 `code`、名称和类型创建权限点
- **THEN** 系统创建该权限点并可在权限列表中查询到

#### Scenario: 权限 code 唯一
- **WHEN** 管理员创建或更新权限点时使用了已存在的 `code`
- **THEN** 系统拒绝请求并返回明确错误

#### Scenario: 编辑权限点 code
- **WHEN** 管理员修改已存在权限点的 `code` 且新 `code` 合法、唯一
- **THEN** 系统保存新 `code`，该权限点的角色绑定关系保持不变

#### Scenario: 删除权限点
- **WHEN** 管理员删除一个未被系统锁定引用的权限点
- **THEN** 系统移除该权限点及其角色绑定关系

### Requirement: 默认角色权限与迁移兼容
系统 SHALL 在升级时预置默认权限点与 `admin`、`ops`、`requester` 角色绑定，并将现有用户的旧角色迁移为对应角色绑定，保持既有访问能力兼容。

#### Scenario: 迁移旧用户角色
- **WHEN** 系统在已有 `user.role` 数据的库上启动迁移
- **THEN** 每个旧用户获得与其原角色对应的角色绑定且可正常登录

#### Scenario: 默认管理员权限兼容
- **WHEN** 迁移后的管理员用户登录系统
- **THEN** 该用户拥有系统管理与原有管理能力所需的权限

#### Scenario: AI 诊断权限默认绑定
- **WHEN** 系统升级到包含 AI 运维诊断能力的版本
- **THEN** 系统预置 AI 诊断相关权限点，并为 `admin` 绑定管理/使用权限、为 `ops` 绑定诊断使用权限，既有用户无需手工修复即可按角色获得对应能力

#### Scenario: 认证管理权限码迁移
- **WHEN** 系统在包含旧权限码 `release.auth` 的库上启动升级
- **THEN** 系统将该权限点迁移为 `system.credentials`（保留原角色绑定），既有授权用户仍可访问认证管理
