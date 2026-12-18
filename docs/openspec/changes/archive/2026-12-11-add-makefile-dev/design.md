# Design

## Context

参见 proposal.md。现有事实：

- 后端：`cmd/omnix`，默认监听 `:8000`（`OMNIX_ADDR` 可改），API 全部在 `/api/*`，SPA 从工作目录的 `web/dist` 提供。
- 前端：Vite（`web/`），`npm run dev` 默认 `:5173`，`vite.config.ts` 已把 `/api` 代理到 `http://localhost:8000`；前端所有请求都走 `/api/*`（含导出、导入、模板下载）。
- Makefile：`.NOTPARALLEL`，`web`/`e2e` 采用 `test -d node_modules || npm ci`。

## Goals / Non-Goals

**Goals:**

- `make dev` 一条命令拉起前后端，Ctrl-C 干净退出
- 开发模式不构建 `web/dist`，前端改动即时生效
- 复用现有 Vite 代理，不改前端请求路径

**Non-Goals:**

- 不引入 `air`/`nodemon` 等热重载工具（后端改动仍需手动重启）
- 不新增 `concurrently` 等 npm 依赖
- 不改后端监听地址逻辑、不加健康检查端点
- 不处理 `OMNIX_ADDR` 被覆盖后与 Vite 代理不一致的情况（约定开发时保持默认 `:8000`）

## Decisions

1. **单个 `dev` 目标：后台 `go run` + `trap` 清理**
   ```make
   dev:
       @cd web && (test -d node_modules || $(NPM) ci)
       @$(GO) run ./cmd/omnix & \
       pid=$$!; \
       trap 'kill $$pid 2>/dev/null' EXIT INT TERM; \
       cd web && $(NPM) run dev
   ```
   用反斜杠续行让后半段在同一个 shell 里执行，才能把后台 PID 传给 `trap`。替代方案：拆成 `dev-backend`/`dev-web` 两个终端（还是两条命令），或引入 `concurrently`（多一个依赖换同样的效果）。

2. **用 `go run` 而不是先 `make backend` 再执行**
   后端改动后 `make dev` 重启即生效，且 `dev` 不产出根目录 `./omnix`，不污染构建产物。代价是每次启动多一次编译（秒级），可接受。

3. **`dev` 不依赖 `web` 目标**
   Vite 直接服务源码，构建 `web/dist` 对开发模式无用，反而拖慢启动。这与 `build`/`e2e` 必须产出 `web/dist` 的语义区分开。

4. **依赖安装沿用 `test -d node_modules || npm ci`**
   与现有 `web`/`e2e` 一致；不重复写 `npm install`。

5. **端口约定：后端 `:8000`、前端 `:5173`**
   写死在 Vite 代理里。`make help` 与 README 说明开发时使用 `:5173`；若需改后端端口，必须同步改 `web/vite.config.ts`，不在本变更范围内。

## Risks / Trade-offs

- [`go run` 的子进程可能不随父进程退出] → `trap` 向 `go run` 发 TERM，Go 工具链会把信号转发给子进程；验证任务里用 `pgrep -f 'cmd/omnix'`/端口占用检查兜底。
- [后端崩溃时前端开发服务器仍在运行，`make dev` 不退出] → 开发场景下可见（页面 API 报错），不额外加监督逻辑。
- [同时开多个 `make dev` 会端口冲突] → Vite 会自动换端口，后端会直接报错退出；属预期。
- [`web/dist` 不存在时后端在 `:8000` 上 SPA 页面不可用] → 开发统一走 `:5173`；README 说明访问地址。

## Migration Plan

无迁移。合并后开发者改用 `make dev` 进行本地开发；旧的「两个终端」方式仍可继续使用。回滚只需删除 `dev` 目标与 README 相应小节。
