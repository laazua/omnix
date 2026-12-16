# Proposal

## Why

发布任务页新建/编辑表单常驻顶部，占用空间；任务列表缺少搜索，任务多时定位成本高。

## What Changes

- 新建/编辑发布任务表单改为右侧抽屉；新增“新建任务”按钮触发。
- 任务列表新增本地搜索（按名称/类型/状态/创建人/ID 过滤）。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-frontend`: 发布任务页表单改为右侧抽屉，并支持任务列表搜索。

## Impact

- 前端：`web/src/views/ReleaseTasks.vue`。
- 无后端/API 变更。
