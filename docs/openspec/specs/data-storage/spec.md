# data-storage Specification

## Purpose

定义 Omnix 对默认 SQLite 与可选 PostgreSQL 的双数据库支持、兼容初始化迁移、连接池使用与配置校验要求，确保不同数据库后端下业务数据访问行为一致且配置错误可被明确拒绝。

## Requirements

### Requirement: 数据库驱动可配置

系统 SHALL 支持通过配置选择 SQLite 或 PostgreSQL 作为后端存储。未配置 PostgreSQL 时 MUST 保持 SQLite 默认行为。

#### Scenario: 开发环境默认 SQLite

- **WHEN** 未配置 `OMNIX_DB_DRIVER`（或配置为 `sqlite`）
- **THEN** 系统使用 SQLite 数据库文件启动，现有本地开发流程可用

#### Scenario: 生产环境使用 PostgreSQL

- **WHEN** 配置 `OMNIX_DB_DRIVER=postgres` 与 `OMNIX_DB_DSN`
- **THEN** 系统连接 PostgreSQL 并完成迁移后正常提供服务

#### Scenario: 配置无效

- **WHEN** 配置了不支持的数据库驱动或缺少必要 DSN
- **THEN** 系统启动失败并输出可理解错误

### Requirement: 双数据库迁移兼容

系统 SHALL 为 SQLite 与 PostgreSQL 提供兼容的初始化迁移，使核心业务表结构可用。

#### Scenario: SQLite 迁移

- **WHEN** 系统以 SQLite 启动
- **THEN** 自动创建/补齐现有业务所需表结构

#### Scenario: PostgreSQL 迁移

- **WHEN** 系统以 PostgreSQL 启动
- **THEN** 自动创建/补齐与 SQLite 等价的业务表结构（类型/自增语义按 PG 方言实现）

### Requirement: 存储连接池

系统 SHALL 使用进程级数据库连接池提供查询能力，避免每次查询新建连接。

#### Scenario: 服务运行期间复用连接

- **WHEN** 服务处理多个 API 请求
- **THEN** 数据库访问通过共享连接池完成，服务关闭时连接池被正常关闭
