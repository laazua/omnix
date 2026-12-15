# Spec Delta

## MODIFIED Requirements

### Requirement: 最后管理员保护

系统 SHALL 确保至少保留一个具备 `system.permissions` 的用户。该保护 MUST 在并发修改下保持原子，不得因检查与写入之间的竞态而被绕过。

#### Scenario: 并发移除最后管理员被拒绝

- **WHEN** 两个并发请求都试图移除最后一个具备 `system.permissions` 的用户/角色授权
- **THEN** 系统最多只允许一个不破坏不变量的请求成功；最终至少保留一个具备 `system.permissions` 的用户

#### Scenario: 非最后管理员可正常修改

- **WHEN** 系统中存在多个具备 `system.permissions` 的用户且管理员修改其中一个
- **THEN** 修改成功且系统仍保留至少一个具备 `system.permissions` 的用户
