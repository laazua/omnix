# Design

## Context

见 proposal.md。现状：69 个 Go 单测通过，`go test -race` 可通过，Playwright E2E 11 条通过；但无 fuzz/benchmark、Makefile/CI 无 race 门禁、无明确的回归分层与性能证据约定。

## Goals / Non-Goals

**Goals:**
- 用 Go 原生工具链补齐 fuzz/benchmark/race 可执行入口
- 把关键路径（CSV/校验/upsert/列表筛选/同步）纳入基线
- 让 CI 能稳定执行（时间可控）

**Non-Goals:**
- 不引入第三方测试框架
- 不追求 100% 覆盖率指标
- 不在本变更中重构业务逻辑（除非为可测性做最小调整）

## Decisions

1. **Fuzz 范围（首批）**
   - CSV 解析/导入行处理（`parse/import` 相关纯函数）
   - 资源字段清洗与校验（日期/金额/billing_cycle/cloud_account_id）
   - 通知/同步归一化中的字符串处理（不触网）
   - 约定：fuzz 目标命名 `FuzzXxx`，放在 `internal/app`，每个目标限制 seed/输入规模，默认短跑。

2. **Benchmark 范围（首批）**
   - `BenchmarkImportCSV`（N 行）
   - `BenchmarkListResources`（带筛选）
   - `BenchmarkUpsertSyncedResource`（创建/更新）
   - 约定：`go test -run '^$' -bench . -benchmem ./internal/app`

3. **Race 门禁**
   - Makefile 增加 `race` 目标（`go test -race ./...`）
   - CI 增加 race 步骤（可与 test 分开；若耗时过长则仅 internal/app，但默认全包）

4. **回归/功能分层**
   - 单测：规则/边界/错误路径（含 bugfix 回归）
   - E2E：登录、权限、资源 CRUD/筛选、CSV、工单流转、关键页面可用
   - 缺口以 tasks 清单跟踪，不要求一次补完所有历史缺口

5. **设计/效率证据**
   - 非平凡变更在 proposal/design 中记录选型与替代方案；热点路径附 benchmark 结果或复杂度说明
   - 不强制“必须使用某个设计模式”，但要求选型与场景匹配并可解释

## Risks / Trade-offs

- [CI 时间增加] → race/fuzz 分层：PR 跑 race+短 fuzz seed；长 fuzz 手工/定时。
- [fuzz 依赖可测性] → 优先抽纯函数/已有函数，不为 fuzz 大改架构。
- [benchmark 波动] → 作为对比基线，不设脆弱绝对阈值。

## Verification Evidence (2026-12-11)

- `make fmt vet test race`：通过
- `make bench`（`internal/app`）：
  - `BenchmarkListResources` ~2.18ms/op, 422KB/op, 2715 allocs/op (200 rows)
  - `BenchmarkUpsertSyncedResource` ~1.05ms/op, 7295B/op, 129 allocs/op
  - `BenchmarkImportCSV` ~16.73ms/op, 987KB/op, 11187 allocs/op (100 rows/import)
  - `BenchmarkExportCSV` ~ms/op（CSV 写出 200 行）
- `make fuzz`：3 个 fuzz 目标各 smoke 3s，通过（无 crash）
- `make web`：通过
