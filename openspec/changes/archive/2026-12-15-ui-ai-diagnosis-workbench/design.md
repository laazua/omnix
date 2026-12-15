# Design

## Context

见 `proposal.md`。后端 `diagnosis_run` 已返回 `report`、`evidence`（JSON 字符串，含 name/cmd/output/error）、`status/error`；前端当前仅用 `<pre>` 展示报告。

## Goals / Non-Goals

**Goals:**
- 结构化渲染报告与证据，提升排障可读性。
- 证据可折叠，默认收起长输出。
- 保持对旧/纯文本报告兼容。

**Non-Goals:**
- 不改后端协议、不做流式诊断。
- 不引入 Markdown 渲染依赖（先用纯文本/分段渲染）。

## Decisions

### 1) 前端解析 evidence JSON
- **选择**：在视图内安全解析 `evidence` JSON；失败则回退原文展示。
- **原因**：无后端改动，兼容旧数据。

### 2) 结果区块化
- **选择**：状态摘要 + 报告块 + 证据折叠列表（`details/summary`）。
- **原因**：原生可达性好、实现小。

## Risks / Trade-offs

- [报告非结构化] → 报告仍按文本块展示，证据结构化已能显著提升可用性。
- [大输出] → 证据默认折叠，输出使用滚动容器。

## Migration Plan

- 仅前端视图变更；无数据迁移。
