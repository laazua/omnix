# Design

## Context

见 proposal.md - Why。现有 `/assistant` 页面已包含诊断记录列表，后端已有 runs list/detail API。

## Goals / Non-Goals

**Goals:**
- 新增 `/assistant/logs` 日志页，迁移诊断记录展示并支持详情查看。

**Non-Goals:**
- 不改后端 API/权限模型。

## Decisions

- **选择**：新增 `DiagnosisLogs.vue` 复用现有 runs/detail API；侧边栏 AI助手下拆分“AI诊断/日志管理”。
- **理由**：与发版管理信息架构一致，改动最小。

## Risks / Trade-offs

- [权限粒度] → 日志页复用 `assistant.run`，与现有运行权限一致。
