# Spec Delta

## MODIFIED Requirements

### Requirement: 回归与功能测试分层

系统 MUST 维持可执行的回归与功能测试分层：单元测试覆盖核心规则，功能/E2E 测试覆盖关键用户流程；新增关键缺陷修复 SHOULD 补充回归测试。

#### Scenario: 关键流程可验证

- **WHEN** 运行测试门禁
- **THEN** 单元测试与功能测试均可执行，并覆盖登录/权限/资源/同步等关键流程
