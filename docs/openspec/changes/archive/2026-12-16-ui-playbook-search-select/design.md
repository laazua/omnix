# Design

## Context

见 proposal.md - Why。当前 Playbook 为普通 `<select>`。

## Goals / Non-Goals

**Goals:**
- Playbook 选择支持输入搜索过滤（combobox），不引入新依赖。

**Non-Goals:**
- 不改后端/API/存储。
- 不改变执行逻辑。

## Decisions

- **选择**：用输入框 + 过滤下拉列表的轻量 combobox（前端本地过滤 `playbooks` 名称）。选中后写入 `form.playbook`。
- **理由**：与现有主机搜索交互一致、无依赖。
- **备选**：datalist（样式不一致，放弃）；新增依赖（过重）。

## Risks / Trade-offs

- [键盘/焦点细节] → 保持最小交互（输入过滤、点击选择、失焦关闭）并手工验证。
