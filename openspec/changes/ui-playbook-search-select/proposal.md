# Proposal

## Why

发布任务中 Playbook 下拉选项在文件增多时难以快速定位，需要在选择框内支持搜索过滤。

## What Changes

- 将发布任务表单中的 Playbook 普通下拉改为可搜索 combobox：输入关键字过滤目录内 playbook，点击选择；保留刷新/新建编辑与历史值兼容显示。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: Playbook 选择控件支持按名称搜索过滤（前端交互增强，不改变 API/执行语义）。

## Impact

- 前端：`web/src/views/ReleaseTasks.vue`。
- 无后端/API/数据变更。
