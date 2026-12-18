# Proposal

## Why

构建入口散落在多处：后端是 `go build -o omnix ./cmd/omnix`，前端是 `cd web && npm ci && npm run build`，README、CI、E2E 文档各写一遍，容易走样。服务端从 `web/dist` 提供 SPA，漏掉前端构建会得到一个能启动但页面 404 的二进制——这类错误目前只能靠人记住顺序。

## What Changes

- 新增根目录 `Makefile`，作为唯一构建入口：
  - `make build`：先构建前端（`web/dist`），再构建后端（`./omnix`），保证产物配套
  - 子目标：`web`、`backend`、`fmt`、`vet`、`test`、`e2e`、`clean`
  - `make e2e` 依赖前端构建，避免 E2E 跑到过期 `web/dist`
- 把 `gofmt` / `go vet` / `go test` / 前端构建 / Playwright E2E 等命令收进 Makefile 目标
- `README.md` 的「构建」章节改为 `make build`
- `.github/workflows/ci.yml` 改为调用 `make` 目标，而不是重复写命令
- 不改变 Go 代码、API 与运行时行为；`e2e/start-server.sh` 保持现状（它构建到独立沙盒目录）

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `project-layout`: 构建入口由裸 `go build` / `npm` 命令改为 Makefile 目标，并约定 `make build` 同时产出前端静态资源与后端二进制

## Impact

- 新增文件：`Makefile`
- 修改：`README.md`、`.github/workflows/ci.yml`
- 依赖：`make`、`node`/`npm`（已用于前端构建）；不新增第三方依赖
- 兼容性：`go build ./cmd/omnix` 仍然可用，属于新增入口而非替换
