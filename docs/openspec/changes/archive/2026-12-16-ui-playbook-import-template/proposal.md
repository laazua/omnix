# Proposal

## Why

新建 playbook 时常需要基于已有 playbook 微调，当前只能手工复制内容；同时按钮文案“新建/编辑 YAML”不够直观。

## What Changes

- 发布任务页按钮文案改为“新建/编辑playbook”。
- Playbook 编辑弹窗新增“从已有 playbook 导入”：选择后载入内容但不带文件名，用户填写新文件名后保存为新文件。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `release-management`: Playbook 编辑弹窗支持从已有 playbook 导入内容作为新建模板（不自动覆盖原文件名）。

## Impact

- 前端：`web/src/views/ReleaseTasks.vue`。
- 无后端/API 变更。
