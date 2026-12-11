# Proposal

## Why

本地开发目前要开两个终端：一个 `go run ./cmd/omnix`，一个 `cd web && npm run dev`；而对外入口只有 `make build`（面向生产产物）。开发者要记住两条命令和启动顺序，也容易忘记先装前端依赖。

## What Changes

- 新增 `make dev` 目标：一条命令同时启动后端（`go run ./cmd/omnix`，监听 `:8000`）与前端 Vite 开发服务器（`:5173`，`/api` 反向代理到后端）
- `dev` 不依赖 `web`/`build`：开发模式由 Vite 直接服务源码，无需先构建 `web/dist`
- 前端依赖按需安装（`web/node_modules` 缺失时才 `npm ci`），与 `web`/`e2e` 目标一致
- Ctrl-C 退出时一并终止后端进程，不留孤儿进程
- `make help` 补充 `dev` 说明；`README.md` 增加「本地开发」小节
- 不改任何 Go 代码、API 与运行时行为

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `project-layout`: 统一入口的能力从「构建/校验」扩展到「本地开发启动」，约定 `make dev` 同时拉起前后端且前端通过开发服务器代理调用后端 API

## Impact

- 修改：`Makefile`、`README.md`
- 不新增依赖（`vite` 已是 `web/` 的开发依赖）
- 兼容性：现有 `make build`/`make test`/`make e2e` 行为不变
