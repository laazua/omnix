# Design

## Context

参见 proposal.md。现有事实：

- 后端入口 `./cmd/omnix`，`go build -o omnix ./cmd/omnix`；服务从工作目录的 `web/dist` 提供 SPA（未使用 `embed`）。
- 前端 `web/`：`npm ci && npm run build`（内含 `vue-tsc`）。
- E2E `e2e/start-server.sh` 自行 `go build` 到沙盒并复制 `web/dist`；CI 在 `.github/workflows/ci.yml` 里重复了 gofmt/vet/test/前端构建/Playwright 五段命令。

## Goals / Non-Goals

**Goals:**

- 一个入口产出配套产物：`make build` → `web/dist` + `./omnix`
- 命令只写一处：CI 调 make 目标，不再重复命令
- 目标独立可用：`make test`、`make e2e`、`make fmt`、`make vet` 可单独跑

**Non-Goals:**

- 不引入 Go `embed`、不改前端产物加载方式
- 不改 `e2e/start-server.sh`（它构建到独立沙盒，路径由脚本自己管）
- 不做打包/发布（Docker、版本号注入、交叉编译矩阵）
- 不自动安装 Playwright 的系统依赖（`--with-deps` 需要 root，交给 CI 步骤）

## Decisions

1. **`build: web backend` + `.NOTPARALLEL:`**
   用 Make 依赖表达顺序，并用 `.NOTPARALLEL` 防止 `make -j` 并行导致后端先于前端完成。替代方案是让 `backend: web`，但那会让单跑 `make backend` 也强制构建前端，代价更大。

2. **前端依赖按需安装：`test -d node_modules || npm ci`**
   保留 lockfile 的确定性，同时避免每次 `make build` 重装依赖。替代方案是每次 `npm ci`（慢、清空 node_modules）或 `npm install`（可能改 lockfile）。

3. **产物路径沿用根目录 `./omnix`，变量 `BIN ?= omnix`**
   与 README/现有习惯一致，且允许 CI 或调试时覆盖；不新增 `bin/` 目录。

4. **`make e2e` 只跑测试，前置依赖（前端产物、Chromium）由依赖关系/CI 步骤保证**
   `e2e: web` 保证不再拿旧 `web/dist` 跑浏览器测试；Chromium 安装留在 CI 的 `npx playwright install --with-deps chromium`，本地首次运行由 README 说明。替代方案是把 `playwright install` 写进目标，但那会在无 root 环境失败或在 CI 重复安装。

5. **CI 保留工具链安装步骤，只把命令换成 `make`**
   `setup-go`/`setup-node` 提供版本与缓存，`make` 只负责执行命令；这样本地与 CI 的命令完全一致，缓存策略不变。

## Risks / Trade-offs

- [开发者本地没有 `npm ci` 过的 `web/node_modules`，首次 `make build` 会装依赖] → 可接受，且只在 node_modules 缺失时发生。
- [`.NOTPARALLEL` 让整个 Makefile 串行] → 当前目标都是 IO 密集型且数量少，串行对总耗时影响可忽略；换来顺序正确。
- [CI 与本地仍有环境差异（Chromium 系统库）] → CI 保留 `--with-deps` 步骤，README 注明本地首次安装命令。
- [`make e2e` 直接依赖 `web` 目标，会重建前端] → 预期行为，E2E 必须验证最新前端。

## Migration Plan

无数据迁移。合并后开发者改用 `make build` / `make test` / `make e2e`；旧的裸命令仍可用。回滚只需删除 `Makefile` 并还原 README/CI 两处命令。
