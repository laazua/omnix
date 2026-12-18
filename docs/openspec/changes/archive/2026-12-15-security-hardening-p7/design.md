# Design

## Context

见 `proposal.md`（Why）。现有守卫在事务内先计数再写入；PG 有 FOR UPDATE，SQLite 无。

## Goals / Non-Goals

**Goals:** 让守卫在 SQLite/PG 都原子成立。
**Non-Goals:** 重构整个 RBAC 模型。

## Decisions

### 1) 原子条件守卫
- **选择**：在执行会移除 `system.permissions` 的写入前，于同一事务内使用可串行化的保护动作：对 SQLite 通过 `BEGIN IMMEDIATE`（由现有写事务语义提供）+ 在写入前后使用单条条件查询并将“是否仍有其他管理员”作为写入条件（如 `DELETE/UPDATE ... WHERE EXISTS(SELECT 1 ... other admin ...)`）或在写入后校验并回滚；为简单可靠，采用“在同一事务内完成写入后立即重查，不满足则回滚”的单事务守卫，并对用户/角色相关写入统一走该路径。因为 SQLite 写事务本身互斥（单写连接）且我们使用单 DB 句柄/事务，这可满足原子性；PG 保留/加强行锁。
- **原因**：最小改动、跨 DB 一致。

## Risks / Trade-offs

- [SQLite 依赖写事务互斥] → 符合当前 store.Open/单 DB 模式；测试用并发验证。

## Migration Plan
- 无 schema 变更。验证：`make fmt vet test`、`go test -race ./internal/store ./internal/httpapi`。
