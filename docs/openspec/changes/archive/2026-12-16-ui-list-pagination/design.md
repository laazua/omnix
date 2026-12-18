# Design

## Context

见 proposal.md - Why。现有 list 接口返回全量 items。

## Goals / Non-Goals

**Goals:**
- 统一分页交互，覆盖所有表格视图。

**Non-Goals:**
- 不改后端分页协议；不改表格数据字段。

## Decisions

- **选择**：前端本地分页（Pager 组件 + slice），默认 10 条/页。
- **理由**：最小改动覆盖全量表格；数据量增长后可按需升级服务端分页。

## Risks / Trade-offs

- [大数据量仍全量拉取] → 当前接口本就全量返回；后续可对大表加服务端分页。
