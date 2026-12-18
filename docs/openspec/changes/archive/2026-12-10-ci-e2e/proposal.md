# Proposal

## Why

目前后端测试与浏览器功能测试都只能手动执行，代码改动没有自动防线。接入 CI 后，每次推送和合并请求都会自动验证格式、静态检查、Go 测试与真实浏览器流程。

这是工具链补充，不改变系统行为。

## What Changes

- 新增 GitHub Actions 工作流：`gofmt`、`go vet`、`go test ./...`。
- 在同一流水线中安装 Node 与 Chromium，运行 `e2e/` 的 Playwright 测试。
- 失败时上传 Playwright 报告、截图与 trace。
- 更新 README，说明 CI 覆盖范围与本地等价命令。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

无。行为契约仍由 `resource-ledger` 与 `resource-requests` 主 spec 定义。

## Impact

- 新增 `.github/workflows/ci.yml`。
- 依赖 GitHub 托管仓库；其他平台需替换工作流文件。
- 不改变 Go 构建、运行、数据库与现有测试。
