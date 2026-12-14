# Tasks

## 1. 连接与配置

- [x] 1.1 新增 DB 配置解析（`OMNIX_DB_DRIVER`/`OMNIX_DB_DSN`，兼容 `OMNIX_DB`）与全局连接池初始化/关闭。验证：`go test ./internal/store/...`。
- [x] 1.2 将 `Open()` 调整为复用共享连接池（兼容现有调用），`cmd/omnixd` 启动初始化并在退出时关闭。验证：`go test ./cmd/... ./internal/...`。

## 2. 方言与迁移

- [x] 2.1 为 SQLite/PG 提供迁移 DDL 与方言分支（自增主键、PRAGMA/sqlite_master、补列逻辑）。验证：sqlite 下 `go test ./internal/store/...`。
- [x] 2.2 统一查询执行封装：PG 下 `?` 改写为 `$n`；将 `INSERT OR IGNORE` 改为 `ON CONFLICT DO NOTHING`。验证：`go test ./internal/store/...`。

## 3. 集成与文档

- [x] 3.1 补充 PostgreSQL 配置说明（开发 sqlite / 生产 pg）并确保现有行为不变。验证：`make fmt vet test`。
- [ ] 3.2（可选）增加 PG 集成测试入口（环境变量驱动）。验证：本地/CI 提供 PG DSN 时通过。

## Workflow follow-up

- 实现后补充主 spec：`data-storage`。
