# Proposal

## Why

当前代码已有单元测试、E2E 与 `-race` 可通过的基础，但 AGENTS.md 要求的模糊测试、基准测试、竞态检测门禁、回归/功能覆盖证据以及“模式选型/效率”可审计性尚不完整。需要把这些差距收敛为明确的质量门禁与测试基线，避免后续功能继续堆叠时质量标准漂移。

## What Changes

- 为 Go 代码增加 fuzz 测试基线（优先覆盖 CSV 导入/解析、日期金额校验、资源 upsert/同步归一化等输入边界）
- 为关键热点增加 benchmark 基线（CSV 导入导出、资源列表筛选、同步 upsert）
- 将竞态检测纳入固定入口（Makefile/CI 可执行的 `race` 目标），不只依赖手工执行
- 明确回归/功能测试分层：单测覆盖核心规则，E2E 覆盖关键业务流；补齐缺口清单与最小门禁
- 建立“设计决策/效率证据”最小约束：复杂变更需记录选型理由（含模式/替代方案）与必要的基准或复杂度说明
- 不改变现有业务行为，不引入新第三方依赖（优先 Go 标准测试工具链）

## Capabilities

### New Capabilities

- `code-quality-gates`: 代码质量门禁与测试基线（fuzz/benchmark/race/回归与功能分层/设计决策证据）

### Modified Capabilities

（无）

## Impact

- 新增：`internal/app/*_fuzz_test.go`、`*_bench_test.go`（或等价命名）、Makefile `race/bench/fuzz` 目标、CI 工作流步骤
- 可能修改：`Makefile`、`.github/workflows/ci.yml`、`AGENTS.md`（仅当需要补充可执行约定）
- 风险：race/benchmark 在 CI 上耗时增加；需控制范围与运行时长
