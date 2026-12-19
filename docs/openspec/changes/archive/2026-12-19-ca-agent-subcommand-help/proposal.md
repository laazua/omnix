# Proposal

## Why

`ca-agent help <command>` 目前返回顶层帮助，且各子命令 `-h` 仅显示 Go flag 默认 usage，缺少命令说明与示例，不便使用。

## What Changes

- 支持 `ca-agent help <command>`（等价该命令帮助），`ca-agent help` 保持顶层帮助。
- 为各子命令提供自定义 usage：一行说明、参数、示例。
- 保持现有命令行为与默认 `serve`/未知参数回退兼容。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

<!-- None (no existing OpenSpec spec covers ca-agent CLI). -->

## Impact

- 代码：`cmd/ca-agent/main.go`（可能拆分少量 help 文本/函数）。
- 无 API/数据库/前端变更。
