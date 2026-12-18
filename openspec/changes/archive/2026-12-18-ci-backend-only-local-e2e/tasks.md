# Tasks

## 1. CI 与本地门禁约定

- [x] 1.1 从 `.github/workflows/ci.yml` 移除前端构建、E2E 依赖/Chromium 安装、Playwright 执行与报告上传步骤，仅保留后端 Go 门禁
- [x] 1.2 在 `AGENTS.md`、`openspec/config.yaml` 记录“每次提交前先运行 `make e2e`，通过后再提交”
- [x] 1.3 更新 `code-quality-gates` 规范，明确 CI 与本地前端 E2E 职责

## 2. 验证

- [x] 2.1 运行 `make e2e` 通过；检查 CI workflow 无 Node/前端/e2e 步骤残留
