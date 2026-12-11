# Tasks

## 1. Makefile

- [x] 1.1 新增根目录 `Makefile`，实现 `web`（`web/dist`）、`backend`（`BIN ?= omnix`）、`build: web backend` 并加 `.NOTPARALLEL`；验证：`make build` 生成 `web/dist` 与 `./omnix`
- [x] 1.2 实现 `fmt`、`vet`、`test`、`e2e: web`、`clean`、`help` 目标；验证：`make fmt vet test` 全部成功且失败命令能让 make 非零退出
- [x] 1.3 验证前端构建失败时 `make build` 非零退出且不产出新的 `./omnix`（临时制造 `web/` 类型错误后回滚）

## 2. 文档与 CI

- [x] 2.1 `README.md` 构建章节改为 `make build`，并补充 `make test` / `make e2e`（含本地首次 `npx playwright install --with-deps chromium` 说明）；验证：按 README 命令从干净 `web/node_modules` 缺失状态可跑通
- [x] 2.2 `.github/workflows/ci.yml` 的 gofmt/vet/go test/前端构建改为调用 `make` 目标，保留 Playwright Chromium 安装步骤；验证：YAML 可解析且步骤与 `make` 目标一一对应
- [x] 2.3 本地用 CI 同序命令跑一遍（`make fmt vet test`、`make web`、`cd e2e && npm test`）；验证：全部通过

## Workflow follow-up

- 按项目流程人工审核 proposal/design 后再 apply。
- 合并后归档本 change。
