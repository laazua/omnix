# Proposal

## Why

最后管理员守卫（#34）已在 P1 下沉到 store 事务，并在 Postgres 使用 `FOR UPDATE`；但 SQLite 侧仍是检查后写入，存在并发窗口（低概率）。需要用跨 SQLite/Postgres 一致的原子守卫收口。

## What Changes

- 将“最后一个 system.permissions 持有者”守卫改为同一事务内的原子条件校验（基于当前数据的单语句计数/条件写入），避免并发双请求同时通过检查。
- 补齐并发/回归测试。

## Capabilities

### New Capabilities

<!-- None. -->

### Modified Capabilities

- `rbac-access-control`: 最后管理员保护在并发下也必须成立。

## Impact

- 后端：`internal/store/rbac_crud.go`
- 测试：`internal/store/*_test.go` / `internal/httpapi/*_test.go`
