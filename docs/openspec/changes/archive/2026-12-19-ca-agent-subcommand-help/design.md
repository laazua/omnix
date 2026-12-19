# Design

## Context

见 `proposal.md`。当前顶层 `help` 分支直接打印总 usage；子命令使用默认 flag usage。

## Goals / Non-Goals

**Goals:**
- `help <command>` 输出对应子命令帮助。
- 子命令帮助包含说明、flags、示例。

**Non-Goals:**
- 不引入 CLI 框架，不改变命令参数语义。

## Decisions

- 顶层解析 `help [command]`：无 command 打印总 usage；有 command 分发到对应 usage 输出。
- 每个子命令设置 `fs.Usage`（或统一 help 渲染函数），保持 flag 默认值/解析不变。

## Risks / Trade-offs

- [帮助文本与实现漂移] → 文本与 flag 定义放近、保持最小。
