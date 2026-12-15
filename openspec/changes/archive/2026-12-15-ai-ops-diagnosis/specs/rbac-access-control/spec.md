# Spec Delta

## MODIFIED Requirements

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
