# Proposal

## Why

当前所有 Go 代码（handlers/db/session/actions/sync/main/tests）都在仓库根目录，入口、业务、测试混在一起，根路径不清晰。需要按标准 Go 项目结构整理目录，保持根路径简单，且不改变运行时行为。

## What Changes

- 采用标准布局：`cmd/omnix/main.go` 作为入口；业务代码迁移到 `internal/app/`（单包，最小改动）。
- 根目录仅保留入口壳（`cmd/`）、`internal/`、`templates/`、`static/`、`config/`、`e2e/`、`openspec/`、`README`/`LICENSE`/`AGENTS`/`go.mod`/`.github` 等必要文件。
- 更新构建/运行/CI/e2e 启动路径（`./cmd/omnix`）。
- 不改变业务行为、路由、数据结构、模板路径约定。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

（无，纯结构重构，无行为契约变更）

## Impact

- 代码：Go 文件从根目录移动到 `cmd/omnix/` 与 `internal/app/`；包名/少量导出符号调整以支持 `cmd` 调用。
- 构建：`go build ./cmd/omnix`（替代 `go build .`）。
- e2e/CI：更新构建命令与工作路径。
- 无数据/依赖/运行时行为变更。

## Assumptions

- 保持 `templates/`、`static/` 在根目录；程序仍以当前工作目录读取它们（与现有 e2e 沙盒方式一致）。
- 为控制改动面，先采用“单 internal 包 + cmd 入口”的最小标准布局，不做过度分包。
