# code-quality-gates Specification

## Purpose

为 Omnix 建立可执行的代码质量门禁与测试基线，确保核心路径具备模糊测试、基准测试、竞态检测与可审计的回归/功能验证。

## Requirements

### Requirement: 模糊测试基线

系统 MUST 为关键输入解析与归一化路径提供 fuzz 测试，覆盖 CSV/字段清洗/日期金额等边界输入；fuzz 用例 MUST 可通过 Go 标准工具链运行。

#### Scenario: 运行 fuzz 基线

- **WHEN** 开发者或 CI 运行 fuzz 目标
- **THEN** 已纳入基线的 fuzz 用例可被发现并执行，且不会因 panic/崩溃失败

### Requirement: 基准测试基线

系统 MUST 为关键热点路径提供 benchmark 基线（至少包含 CSV 导入/导出、资源列表筛选、同步 upsert），用于评估变更对性能的影响。

#### Scenario: 运行 benchmark 基线

- **WHEN** 开发者运行 benchmark 目标
- **THEN** 基准测试可执行并输出可比较的性能结果

### Requirement: 竞态检测门禁

系统 MUST 提供可重复执行的竞态检测入口，并在持续集成中执行（或定义明确的阻断门禁）。

#### Scenario: 执行竞态检测

- **WHEN** 运行 race 目标
- **THEN** Go 测试以 `-race` 执行并在发现数据竞争时失败

### Requirement: 回归与功能测试分层

系统 MUST 维持可执行的回归与功能测试分层：单元测试覆盖核心规则，功能/E2E 测试覆盖关键用户流程；新增关键缺陷修复 SHOULD 补充回归测试。

#### Scenario: 关键流程可验证

- **WHEN** 运行测试门禁
- **THEN** 单元测试与功能测试均可执行，并覆盖登录/权限/资源/工单/同步等关键流程

### Requirement: 设计与效率可审计

对于非平凡变更，设计文档或变更说明 MUST 记录选型理由（含采用的模式/结构与替代方案）及效率考量；当存在热点路径时 SHOULD 提供 benchmark 证据。

#### Scenario: 变更评审

- **WHEN** 评审一个涉及核心逻辑的变更
- **THEN** 评审者能从变更文档与测试证据中确认选型理由与性能影响

### Requirement: CI 工作流供应链与合并门禁

系统 MUST 将 GitHub Actions 工作流中的第三方/第一方 action 引用固定到不可变 commit SHA。自动化合并流程 MUST NOT 仅凭 CI 成功就将 PR 合并到主干；合并必须满足仓库配置的人工审批/保护规则。

#### Scenario: action 引用不可变

- **WHEN** 维护者审查 CI workflow
- **THEN** action 使用 commit SHA 固定（可用注释标注版本号），而非可变分支/tag

#### Scenario: CI 成功不等于自动合并

- **WHEN** PR 的 CI 运行成功
- **THEN** 工作流不会绕过人工审批直接合并 PR

### Requirement: CI 与本地前端门禁分工

系统 SHALL 在持续集成中仅执行后端 Go 质量门禁（格式、静态检查、测试、竞态检测与 fuzz smoke），MUST NOT 在 CI 中安装 Node/Chromium、构建前端或执行 Playwright E2E。前端构建与浏览器功能测试 MUST 在提交前通过本地 `make e2e` 完成，通过后方可提交。

#### Scenario: CI 仅运行后端门禁

- **WHEN** 推送代码或创建 Pull Request 触发 CI
- **THEN** CI 仅执行 Go 后端质量门禁步骤，不包含 Node 安装、前端构建或浏览器功能测试

#### Scenario: 提交前运行本地 E2E

- **WHEN** 开发者在本地准备创建提交
- **THEN** 开发者先运行 `make e2e` 构建前端并执行 Playwright 测试，全部通过后再提交
