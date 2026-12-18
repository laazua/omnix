# Design

## Context

见 proposal.md - Why。弹窗已有文件名与 YAML 编辑器。

## Goals / Non-Goals

**Goals:**
- 支持导入已有 playbook 内容作为新建模板，不自动填充文件名。

**Non-Goals:**
- 不改后端/API。

## Decisions

- **选择**：弹窗内增加“从已有 playbook 导入”下拉；选中后读取内容填充编辑器，清空文件名并提示。
- **理由**：最小改动，复用现有读取 API。

## Risks / Trade-offs

- [误覆盖] → 导入不带文件名，用户必须显式填写新文件名。
