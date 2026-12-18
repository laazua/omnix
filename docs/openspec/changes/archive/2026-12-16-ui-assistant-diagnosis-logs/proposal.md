# Proposal

## Why

AI 运维诊断记录目前只在 AI助手页底部简单展示，缺少独立日志查看入口，不便于排查历史诊断。

## What Changes

- AI助手侧边栏新增“日志管理”子路由（`/assistant/logs`），展示 AI 运维诊断记录列表与详情（报告/证据/错误）。
- AI助手页保留配置与发起诊断能力，原“诊断记录”列表迁移到日志管理页，避免重复。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities
- `web-frontend`: AI助手增加诊断日志管理子页面，诊断记录从主页面迁移到日志页。

## Impact

- 前端：`web/src/App.vue`、`web/src/router/index.ts`、`web/src/views/Assistant.vue`、新增 `web/src/views/DiagnosisLogs.vue`、`web/src/api/client.ts`。
- 无后端变更（复用现有 diagnosis runs API）。
