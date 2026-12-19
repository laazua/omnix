# Design

## Context

见 `proposal.md`。当前 `main.go` 对未知顶层参数回退到 `serve()`；`serve()` 使用 `FlagSet("serve", ExitOnError)` 解析参数，因此 `-h` 会打印 serve 用法并退出。

## Goals / Non-Goals

**Goals:**
- 顶层 `-h/--help/help` 输出清晰 usage。
- 不破坏现有子命令与 serve 默认行为。

**Non-Goals:**
- 不重构 ca-agent 子命令框架。

## Decisions

- 在顶层 switch 前/中显式处理 help，打印固定 usage 文本并 `os.Exit(0)`。
- 保留 default 回退 `serve(os.Args[1:])`。
