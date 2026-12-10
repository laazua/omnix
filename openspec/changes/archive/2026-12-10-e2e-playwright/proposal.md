# Proposal

## Why

浏览器功能测试目前只存在于临时目录，后续改动无法自动回归。把它们收进仓库，让任何人克隆后都能用一条命令验证真实页面交互。

这是测试工具与脚本的补充，不改变系统行为。

## What Changes

- 新增 `e2e/` 目录：Playwright 配置、10 个浏览器用例、依赖锁定与说明。
- 新增隔离沙盒启动脚本：每次运行构建当前 Go 代码、使用独立临时数据库与端口，不触碰 `omnix.db`。
- 更新 `.gitignore`，忽略 `node_modules/`、沙盒数据库与测试报告。
- README 补充运行方式。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

无。行为契约仍由 `resource-ledger` 与 `resource-requests` 主 spec 定义。

## Impact

- 新增 Node 开发依赖（`@playwright/test`），仅用于测试。
- 仓库使用者需自行安装 Chromium 浏览器。
- 不改变 Go 构建、运行与数据库。
