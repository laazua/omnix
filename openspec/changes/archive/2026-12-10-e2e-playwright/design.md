# Design

## 目录

```
e2e/
  package.json          仅含 @playwright/test
  package-lock.json     锁定依赖
  playwright.config.js  单 worker、串行、失败截图与 trace
  specs.spec.js         10 个功能用例
  start-server.sh       构建并启动隔离沙盒
  README.md             运行说明
```

## 沙盒策略

- `start-server.sh` 每次删除并重建 `e2e/.sandbox/`。
- 从仓库根目录 `go build` 当前代码到沙盒，复制 `templates/` 与 `static/`。
- 在沙盒数据库中执行 `init-admin`，创建固定测试管理员。
- 使用独立端口（默认 8791，可用 `OMNIX_E2E_PORT` 覆盖），避免与开发实例冲突。
- 沙盒目录、数据库、报告全部被 `.gitignore` 忽略。

## 测试策略

- `workers: 1`、`fullyParallel: false`，用例串行共享同一份沙盒数据。
- 用例按“账号 → 资源 → CSV → 日志 → 工单全流程 → 权限”顺序组织。
- 只做功能断言，不做视觉回归。
- 失败时保留截图与 trace，便于排查。

## 取舍

- 不引入前端构建、不拆分 page object，保持单文件用例的可读性。
- 不把 E2E 纳入 Go 测试命令；通过 `cd e2e && npm test` 单独运行。
