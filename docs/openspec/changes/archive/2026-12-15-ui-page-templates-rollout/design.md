# Design

## Context

见 `proposal.md`。Slice 1 已提供 `PageHeader`/`EmptyState`/`LoadingBlock`/Toast/ConfirmDialog 与样式分层；本 slice 在不改 API/权限/业务逻辑前提下逐页迁移现有视图。

## Goals / Non-Goals

**Goals:**
- 业务页面复用统一模板与反馈。
- 原生 confirm/alert 在危险操作处替换为 ConfirmDialog/toast。

**Non-Goals:**
- 不改后端/API/权限。
- 不做新业务功能。

## Decisions

### 1) 按页面类型渐进迁移
- **选择**：列表页先统一（PageHeader/filters/Loading/Empty），再详情/表单页统一动作与反馈。
- **原因**：风险低，可逐页验证。

### 2) 复用 Slice 1 组件
- **选择**：仅复用现有基础组件，必要时补小样式，不新建框架。
- **原因**：保持一致与最小改动。

## Risks / Trade-offs

- [遗漏页面状态分支] → 每页至少覆盖加载/空/错误路径；`make web` + 手动冒烟。
- [模板替换影响布局] → 保留现有业务 class，增量替换。

## Migration Plan

- 逐页替换模板；无数据/接口迁移。回滚即回退前端提交。
