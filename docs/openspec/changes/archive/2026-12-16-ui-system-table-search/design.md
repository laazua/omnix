# Design

## Context

见 proposal.md - Why。列表已前端分页，数据本地全量加载。

## Goals / Non-Goals

**Goals:**
- 四个系统管理列表支持本地搜索并与分页联动。

**Non-Goals:**
- 不改后端/API。

## Decisions

- **选择**：前端 computed 过滤 + watch 搜索词重置页码。
- **理由**：与发布任务搜索一致，最小改动。

## Risks / Trade-offs

- [仅前端过滤] → 当前数据全量加载，规模可接受；后续可升级服务端搜索。
