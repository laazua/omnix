# Spec Delta

## ADDED Requirements

### Requirement: 列表分页

系统 SHALL 为前端列表表格提供分页控件，避免长列表一次性全部展开。

#### Scenario: 列表分页展示

- **WHEN** 用户进入包含列表表格的页面且数据条数超过单页容量
- **THEN** 页面展示分页控件并仅渲染当前页数据，用户可切换页码与每页条数

#### Scenario: 筛选后回到首页

- **WHEN** 用户修改搜索或筛选条件导致结果集变化
- **THEN** 分页重置到第 1 页，避免停留在空页
