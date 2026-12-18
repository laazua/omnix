# Proposal

## Why

当前后端仅支持 SQLite（`modernc.org/sqlite`，本地文件）。开发环境希望保持 SQLite 的轻量启动，生产环境需要 PostgreSQL 以获得更好的并发、运维与部署能力。

## What Changes

- 支持双数据库：开发默认 SQLite，生产配置 PostgreSQL。
- 存储层改为进程级数据库连接池（替代每次 `Open()` 新建连接）。
- 统一 SQL 执行入口，兼容 SQLite `?` 与 PostgreSQL `$n` 占位符。
- 迁移/DDL 按数据库方言分支（SQLite/PG），保留现有自动迁移能力。
- 配置新增 `OMNIX_DB_DRIVER`、`OMNIX_DB_DSN`（兼容现有 `OMNIX_DB`）。

## Capabilities

### New Capabilities

- `data-storage`：数据库驱动选择、连接池、方言迁移与配置。

### Modified Capabilities

（无需求语义变更；现有业务能力保持不变）

## Impact

- 后端：`internal/store/*`（连接、迁移、查询执行）、`cmd/omnixd` 启动/关闭。
- 依赖：新增 PostgreSQL `database/sql` 驱动（`pgx/v5/stdlib`）。
- 测试：默认 SQLite；新增/预留 PostgreSQL 集成测试路径。
- 配置/文档：README/部署说明补充 PG 配置。
