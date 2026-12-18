# Design

## Context

见 proposal.md。现有 CI 在 Go 门禁后继续执行前端构建与浏览器测试；`Makefile` 已有 `e2e: web` 可在本地完成相同链路。

## Goals / Non-Goals

**Goals:**
- CI 只承担后端 Go 门禁。
- 前端/E2E 门禁由开发者提交前本地 `make e2e` 执行。

**Non-Goals:**
- 不改 Playwright 用例、前端构建脚本或后端测试。
- 不新增 Git hook/CI 触发限制。

## Decisions

- 删除 CI 中 `setup-node` 及其后续前端构建、E2E 安装、Chromium 安装、浏览器测试、失败报告上传步骤；保留 `make fmt/vet/test/race/fuzz` 与 openspec-only 跳过逻辑。
- 在 `AGENTS.md` 与 `openspec/config.yaml` 记录提交前 `make e2e` 约定，使后续开发流程可持续执行。
- 理由：避免 CI 维护 Node/Chromium 环境并缩短流水线，同时保留本地全链路验证。备选：保留 CI 前端步骤但仅手动触发——仍会产生环境维护与重复验证，未采用。

## Risks / Trade-offs

- [远端前端回归延迟发现] → 提交前强制本地 `make e2e`；开发者环境仍需 Node/Chromium。
- [CI 只覆盖后端] → 人工/合并门禁依赖本地 E2E 结果与 PR 审查。
