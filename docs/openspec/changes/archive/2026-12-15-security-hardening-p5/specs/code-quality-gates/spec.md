# Spec Delta

## ADDED Requirements

### Requirement: CI 工作流供应链与合并门禁

系统 MUST 将 GitHub Actions 工作流中的第三方/第一方 action 引用固定到不可变 commit SHA。自动化合并流程 MUST NOT 仅凭 CI 成功就将 PR 合并到主干；合并必须满足仓库配置的人工审批/保护规则。

#### Scenario: action 引用不可变

- **WHEN** 维护者审查 CI workflow
- **THEN** action 使用 commit SHA 固定（可用注释标注版本号），而非可变分支/tag

#### Scenario: CI 成功不等于自动合并

- **WHEN** PR 的 CI 运行成功
- **THEN** 工作流不会绕过人工审批直接合并 PR
