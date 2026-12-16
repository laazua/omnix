# Design

## Context

当前存储层使用 `database/sql` + `modernc.org/sqlite`，`Open()` 每次新建连接，SQL/迁移含 SQLite 特有语法（`PRAGMA`、`sqlite_master`、`INSERT OR IGNORE`、`AUTOINCREMENT`、`?` 占位符）。

## Goals / Non-Goals

**Goals:**

- 开发默认 SQLite，生产可配置 PostgreSQL。
- 业务代码保持 `database/sql` 风格，改动最小。
- 迁移自动执行，保持现有数据模型语义。

**Non-Goals:**

- 不引入 ORM。
- 不做 SQLite -> PG 数据自动搬迁工具（本次仅提供兼容运行能力）。
- 不重构业务表结构/字段语义。

## Decisions

- **驱动**：SQLite 保留 `modernc.org/sqlite`；PostgreSQL 使用 `github.com/jackc/pgx/v5/stdlib`。
- **配置**：`OMNIX_DB_DRIVER`（`sqlite` 默认 / `postgres`），`OMNIX_DB_DSN`；兼容 `OMNIX_DB` 作为 SQLite 路径。
- **连接池**：新增全局 `Init/Close/DB`（或等价）初始化一次；`Open()` 兼容包装为返回共享 DB，逐步去除每次 Open/Close。
- **占位符**：新增统一执行封装（`exec/query/queryRow`），PG 时将 `?` 改写为 `$n`；SQLite 原样。
- **方言**：
  - DDL 两份或按 driver 拼装关键差异（SQLite `INTEGER PRIMARY KEY AUTOINCREMENT`；PG `BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`）。
  - `INSERT OR IGNORE` 改为 `ON CONFLICT DO NOTHING`。
  - SQLite `PRAGMA`/`sqlite_master` 仅在 SQLite 分支执行；PG 用 `information_schema`/`ADD COLUMN IF NOT EXISTS`。
- **时间/布尔**：保持现有 TEXT/INTEGER 用法，避免跨库语义漂移。

## Risks / Trade-offs

- [占位符改写漏网] → 所有 store 查询走统一封装；补 PG 集成测试。
- [每次 Open() 残留] → 先改为共享池，保留兼容函数降低风险。
- [方言迁移不一致] → 以现有 SQLite schema 为基准，为 PG 编写等价 DDL 并做 smoke 测试。
- [双库测试成本] → 默认 sqlite 单测；PG 用环境变量触发的集成测试。
