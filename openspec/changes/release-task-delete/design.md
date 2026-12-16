# Design

## Context

见 proposal.md - Why。任务更新已拒绝运行中任务。

## Goals / Non-Goals

**Goals:**
- 安全删除非运行中任务及其运行记录。

**Non-Goals:**
- 不支持批量删除；不删除外部系统资源。

## Decisions

- **选择**：store 事务内检查状态、删 runs、删 task；前端确认框 + running 禁用。
- **理由**：与更新语义一致，最小改动。

## Risks / Trade-offs

- [误删] → 前端确认提示“运行日志也会一并删除”；后端拒绝 running。
