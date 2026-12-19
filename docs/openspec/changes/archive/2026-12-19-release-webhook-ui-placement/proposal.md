# Proposal

## Why

发布任务的 Webhook 配置当前放在“日志/详情”卡片中，且入口依赖日志详情打开方式，不符合“Webhook 是任务触发配置”的用户习惯，导致可发现性差。

## What Changes

- 将 Webhook 配置从日志详情卡片中移出，改为独立的 Webhook 配置入口（任务列表行 `Webhook` 按钮，打开独立配置面板）。
- 在编辑已有任务抽屉中同步展示 Webhook 配置（便于配置任务时查看/复制）。
- 不改变 webhook 后端 API、token/权限/触发语义；不改变日志详情内容。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

<!-- None (UI placement refactor only; no spec-level behavior change). -->

## Impact

- 前端：`web/src/views/ReleaseTasks.vue`（列表操作、独立 Webhook 面板/抽屉、编辑抽屉展示）。
- 无后端/API/数据变更。
