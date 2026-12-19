# Spec Delta

## MODIFIED Requirements

### Requirement: 依赖方向单向

分层后的包依赖 MUST 保持单向：HTTP 层依赖用例/存储/领域，业务用例依赖存储/领域/能力包，存储依赖领域；领域包 MUST NOT 依赖 HTTP/存储/外部适配器实现。能力包（如通知、云同步、诊断）MUST NOT 直接创建数据库连接或执行散落业务 SQL，数据访问 MUST 通过 `internal/store` 的明确方法完成。

#### Scenario: 无循环依赖

- **WHEN** 构建并测试后端
- **THEN** Go 编译通过且不存在包循环依赖

#### Scenario: 通知能力通过 store 访问数据

- **WHEN** 通知能力需要查询到期资源或记录通知去重状态
- **THEN** 通过 `internal/store` 提供的方法完成，不在通知包中直接执行 SQL

### Requirement: 行为保持不变

重构 MUST NOT 改变现有 HTTP API、CLI 行为、数据库语义与业务规则；既有测试与门禁 MUST 继续通过。安全加固导致的错误响应文案收敛（如内部错误泛化）不视为业务规则变更，但 MUST 保持状态码语义正确且同步更新受影响测试。

#### Scenario: 回归通过

- **WHEN** 完成分层重构后运行项目门禁
- **THEN** `make fmt vet test race` 与既有 E2E/功能测试通过

#### Scenario: 错误响应加固不破坏业务语义

- **WHEN** 请求触发校验失败或内部错误
- **THEN** HTTP 状态码与业务处理结果保持正确，错误文案可调整为不泄露内部细节的安全表述
