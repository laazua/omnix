# Spec Delta

## ADDED Requirements

### Requirement: SSH CA 签发记录查看

系统 SHALL 在发布管理相关页面提供 SSH CA 签发记录的只读查看入口，便于排障。

#### Scenario: 查看签发记录

- **WHEN** 具备发布凭证管理权限的用户进入签发记录视图
- **THEN** 页面展示签发请求状态、关联任务/凭证、模式、主体/TTL 摘要、请求人、时间与错误原因

#### Scenario: 不展示敏感材料

- **WHEN** 页面展示签发记录
- **THEN** 页面不展示证书内容与 SSH 公钥原文

#### Scenario: 无权限不展示

- **WHEN** 用户不具备发布凭证管理权限
- **THEN** 页面不显示签发记录入口，直访被拒绝
