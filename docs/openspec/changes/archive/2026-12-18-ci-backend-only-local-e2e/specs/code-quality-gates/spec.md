# Spec Delta

## ADDED Requirements

### Requirement: CI 与本地前端门禁分工

系统 SHALL 在持续集成中仅执行后端 Go 质量门禁（格式、静态检查、测试、竞态检测与 fuzz smoke），MUST NOT 在 CI 中安装 Node/Chromium、构建前端或执行 Playwright E2E。前端构建与浏览器功能测试 MUST 在提交前通过本地 `make e2e` 完成，通过后方可提交。

#### Scenario: CI 仅运行后端门禁

- **WHEN** 推送代码或创建 Pull Request 触发 CI
- **THEN** CI 仅执行 Go 后端质量门禁步骤，不包含 Node 安装、前端构建或浏览器功能测试

#### Scenario: 提交前运行本地 E2E

- **WHEN** 开发者在本地准备创建提交
- **THEN** 开发者先运行 `make e2e` 构建前端并执行 Playwright 测试，全部通过后再提交
