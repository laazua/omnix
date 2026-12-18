# Design

## 平台

使用 GitHub Actions。仓库当前没有远程，先按最常见的 GitHub 落地；工作流只依赖标准 Go/Node 命令，迁移到 GitLab CI 或 Gitea Actions 时替换触发与步骤语法即可。

## 流水线

单个 `test` job，顺序执行：

1. 检出代码，按 `go.mod` 安装 Go（当前要求 1.26+）。
2. `gofmt -l .` 必须为空。
3. `go vet ./...`。
4. `go test ./...`。
5. 安装 Node 20 与 `e2e/package-lock.json` 锁定的依赖。
6. `npx playwright install --with-deps chromium`。
7. `npm test`，由 `e2e/start-server.sh` 构建当前代码并在隔离沙盒中启动服务。

## 失败诊断

失败时上传 `e2e/report` 与 `e2e/test-results`，保留 7 天。Playwright 已配置失败截图与 trace。

## 取舍

- 不拆分为并行 job，减少重复安装与缓存配置；当前规模下单 job 足够。
- 不引入第三方 CI 封装 action，只用官方 checkout/setup-go/setup-node/upload-artifact。
- 不在 CI 中运行 `go build` 单独步骤，`go test` 与沙盒启动脚本已覆盖编译。
