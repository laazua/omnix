# Spec Delta

## ADDED Requirements

### Requirement: 资源同步支持选择云账号

系统 SHALL 在资源台账页同步入口提供云账号选择，允许用户选择“全部启用账号”或指定云账号后再执行同步。

#### Scenario: 选择指定账号同步

- **WHEN** 具备 `resource.manage` 权限的用户在同步弹窗中选择某个云账号并确认
- **THEN** 前端调用同步接口并仅请求同步该账号，页面展示该次同步结果

#### Scenario: 默认同步全部启用账号

- **WHEN** 用户未选择具体云账号直接确认同步
- **THEN** 前端按原有全量方式同步所有启用云账号

#### Scenario: 无云账号管理权限时仍可同步

- **WHEN** 用户具备 `resource.manage` 权限但不具备 `resource.cloud_accounts` 权限
- **THEN** 页面仍可发起同步，默认按全部启用账号执行
