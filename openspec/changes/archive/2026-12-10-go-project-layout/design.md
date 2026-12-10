# Design

## Context

见 `proposal.md`。当前 9 个 Go 源码文件与 2 个测试文件都在根目录、`package main`。e2e 从沙盒目录运行二进制并依赖相对路径 `templates/`/`static/`。

## Goals / Non-Goals

**Goals:**
- 根目录不再堆放业务 Go 源码。
- 标准入口 `cmd/omnix/main.go`；业务代码在 `internal/app/`。
- 构建/测试/e2e/CI/README 路径同步更新，行为不变。

**Non-Goals:**
- 不拆分多个业务包（避免大规模导出/循环依赖 churn）。
- 不引入 embed，不改变模板/静态资源加载方式。
- 不改变 DB/路由/配置行为。

## Decisions

### 1) 最小标准布局

- 决定：
  - `cmd/omnix/main.go`（`package main`）仅解析 `init-admin` 子命令并调用 `app.InitAdmin` / `app.Run`。
  - 现有 Go 源码与测试整体移动到 `internal/app/`，包名改为 `app`。
- 原因：满足标准布局与“根目录简洁”，同时把改动控制在“移动+包名+少量导出”。
- 备选：拆 `internal/store`/`internal/web`/`internal/sync`。否决：本次是结构整理，分包会放大风险且无行为收益。

### 2) 导出面最小

- 决定：只导出 `Run()`、`InitAdmin()`（及 tests 需要的同包符号不变，因为 tests 同包）。`main` 不直接触碰内部细节。
- 原因：保持边界小。

### 3) 资源与工作目录

- 决定：`templates/`、`static/`、`config/` 保持根目录；代码仍按相对 cwd 读取。e2e 沙盒复制方式不变，仅构建命令改为 `./cmd/omnix`。
- 原因：不改变运行约定，风险最低。

### 4) 构建/CI/文档

- 决定：构建命令统一为 `go build -o omnix ./cmd/omnix`；`go test ./...` 继续覆盖 `internal/app`。更新 `e2e/start-server.sh`、`.github/workflows/ci.yml`、`README.md`。
- 原因：路径变化必须同步。

## Risks / Trade-offs

- [相对路径依赖 cwd] → 保持不变；e2e 已覆盖启动与页面。
- [遗漏路径引用] → 用 `rg` 搜索旧 build 命令/根包假设并跑 go test+e2e。
- [包名变更导致测试编译问题] → 同包迁移，机械改动。

## Migration Plan

- 移动文件、改 package/import、更新脚本文档、运行测试。
- 回滚：回退提交即可，无数据迁移。

## Open Questions

（无）
