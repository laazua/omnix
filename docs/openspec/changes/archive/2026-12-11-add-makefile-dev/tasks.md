# Tasks

## 1. Makefile dev 目标

- [x] 1.1 在 `Makefile` 新增 `dev` 目标（后台 `go run ./cmd/omnix` + `trap` 清理 + `web` 内 `npm run dev`，依赖缺失时先 `npm ci`），并加入 `.PHONY`；验证：`make dev` 后 `:8000` 与 `:5173` 均监听
- [x] 1.2 `make help` 增加 `dev` 一行说明；验证：`make help` 输出含 `dev`

## 2. 文档

- [x] 2.1 `README.md` 新增「本地开发」小节：`make dev`、访问 `http://localhost:5173`、端口约定与 Ctrl-C 退出；验证：按 README 命令从干净状态可启动

## 3. 验证

- [x] 3.1 实测登录闭环：`make dev` 后从 `:5173` 登录并访问资源列表；验证：经 Vite 代理的 `/api/*` 返回正常
- [x] 3.2 验证退出清理：Ctrl-C 后 `:8000`/`:5173` 均无进程监听；验证：`ss -ltn` 或 `pgrep -f cmd/omnix` 为空
- [x] 3.3 验证既有目标未受影响：`make fmt vet test` 与 `make build` 仍通过

## Workflow follow-up

- 按项目流程人工审核 proposal/design 后再 apply。
- 合并后归档本 change。
