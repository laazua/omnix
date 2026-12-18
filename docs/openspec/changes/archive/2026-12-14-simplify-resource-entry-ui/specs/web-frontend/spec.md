# Spec Delta

## ADDED Requirements

### Requirement: 资源台账录入入口聚合

系统 SHALL 在资源台账页聚合资源录入操作：手动新增 MUST 作为主按钮直接进入录入表单；CSV 导入、模板下载与云同步 MUST 收纳在次级菜单中；CSV 导入 MUST 在弹窗内完成并反馈结果。三种录入方式与原有导入、同步功能 MUST 全部保留。

#### Scenario: 手动新增资源

- **WHEN** 具备 `resource.manage` 权限的用户点击“新增资源”
- **THEN** 系统直接进入手动录入表单

#### Scenario: 从菜单发起导入或同步

- **WHEN** 用户展开“更多”菜单
- **THEN** 可看到“导入 CSV”“下载导入模板”“同步云资源”三个入口

#### Scenario: CSV 导入成功

- **WHEN** 用户在导入弹窗选择合法 CSV 并确认导入
- **THEN** 弹窗关闭、页面提示导入条数并刷新资源列表

#### Scenario: CSV 导入失败

- **WHEN** 用户导入的 CSV 存在行级错误
- **THEN** 弹窗保持打开并展示错误行与原因，且不写入任何数据

#### Scenario: 无权限用户看不到录入入口

- **WHEN** 不具备 `resource.manage` 权限的用户访问资源台账页
- **THEN** 页面不显示新增、导入、模板下载与同步入口，也不显示同步状态

#### Scenario: 同步状态保持可见

- **WHEN** 用户完成一次云同步或此前已有同步记录
- **THEN** 资源台账页以单行状态提示展示最近一次同步的结果、时间与摘要
