# Proposal

## Why

`ca-agent -h/--help` 当前落入 `serve` 子命令解析，只打印 `Usage of serve:`，无法看到顶层子命令帮助，CLI 可发现性差。

## What Changes

- 为 `ca-agent` 增加顶层 `-h`/`--help`/`help` 支持，输出包含子命令列表与简要说明的 usage。
- 保持无参默认启动 `serve`、未知参数回退 `serve` 的现有兼容行为不变。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

<!-- None (no existing OpenSpec spec covers ca-agent CLI; small CLI usability fix). -->

## Impact

- 代码：`cmd/ca-agent/main.go`（必要时补测试）。
- 无 API/数据库/前端变更。
