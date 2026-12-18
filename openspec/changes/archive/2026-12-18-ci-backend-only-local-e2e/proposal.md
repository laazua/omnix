# Proposal

## Why

当前 CI 同时安装 Node/Chromium、构建前端并运行 Playwright，耗时较长且把前端/E2E 验证耦合在远端流水线中。项目约定改为提交前本地运行 `make e2e` 作为前端门禁，CI 专注后端 Go 质量门禁。

## What Changes

- 从 `.github/workflows/ci.yml` 移除 Node 安装、前端构建、E2E 依赖/Chromium 安装、Playwright 执行与报告上传。
- CI 仅保留 Go 格式、静态检查、测试、竞态检测与 fuzz smoke。
- 将“提交前先运行 `make e2e`，通过后再提交”写入 `AGENTS.md` 与 `openspec/config.yaml`。
- 更新 `code-quality-gates` 主规范：明确 CI 与本地前端 E2E 的职责边界。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `code-quality-gates`: CI 仅运行后端 Go 门禁；前端构建与 Playwright E2E 移到本地提交前 `make e2e` 门禁。

## Impact

- `.github/workflows/ci.yml`
- `AGENTS.md`、`openspec/config.yaml`
- `openspec/specs/code-quality-gates/spec.md`
- 无 Go/前端业务逻辑、API、数据变更；不改变现有 `make e2e` 目标。
