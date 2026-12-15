# Spec Delta

## MODIFIED Requirements

### Requirement: CSV 导出

系统 SHALL 支持将当前筛选结果导出为 CSV，导出内容 SHALL 包含生命周期/成本字段以及 `provider`、`external_id`、`cloud_account_id` 分类列。导出接口 MUST 要求已登录且具备资源读取权限的用户访问。

#### Scenario: 导出筛选结果

- **WHEN** 用户在已应用筛选的列表页点击导出
- **THEN** 系统下载包含当前筛选结果的 CSV 文件，且包含新增字段列

#### Scenario: 未登录导出被拒绝

- **WHEN** 未登录用户请求导出接口
- **THEN** 系统拒绝请求且不返回任何资源数据

#### Scenario: 无权限导出被拒绝

- **WHEN** 已登录但不具备资源读取权限的用户请求导出接口
- **THEN** 系统返回权限不足且不返回任何资源数据
