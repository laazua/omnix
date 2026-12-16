# Spec Delta

## ADDED Requirements

### Requirement: 系统管理列表搜索

系统 SHALL 在系统管理子页面（用户管理、角色管理、权限管理、认证管理）的列表中提供本地搜索过滤。

#### Scenario: 搜索过滤列表

- **WHEN** 用户在系统管理列表页输入搜索关键字
- **THEN** 列表仅显示匹配记录，分页回到第 1 页

#### Scenario: 无匹配结果

- **WHEN** 搜索关键字无匹配记录
- **THEN** 页面展示无匹配提示，不影响新增/编辑入口
