# backend-layered-structure Specification

## Purpose

定义 Omnix 后端按启动装配、HTTP 接入、业务用例/能力、存储与领域模型分层组织的包结构、单向依赖边界及重构保持行为不变的要求，确保职责清晰、可测试并防止循环依赖。

## Requirements

### Requirement: 后端分层包结构

系统 MUST 将后端代码按职责拆分为清晰的包边界，至少区分启动装配、HTTP 接入、业务用例、存储、领域模型；云同步与通知能力 MUST 位于独立包中。

#### Scenario: 代码组织可辨识

- **WHEN** 开发者查看后端目录结构
- **THEN** 能从包名直接识别 HTTP、存储、领域、云同步、通知与启动装配的职责边界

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
