# Tasks

## 1. Makefile 与 CI 门禁

- [x] 1.1 在 Makefile 增加 `race`、`bench`、`fuzz` 目标（默认范围 `./internal/app`/`./...` 明确）
- [x] 1.2 在 CI 中接入 `race`（以及可选的短 fuzz smoke）并保持耗时可控

## 2. Fuzz 测试基线

- [x] 2.1 为 CSV 解析/导入关键路径添加 fuzz 测试（panic/越界/错误处理）
- [x] 2.2 为资源字段校验/清洗（日期、金额、计费周期、cloud_account_id）添加 fuzz 测试

## 3. Benchmark 基线

- [x] 3.1 为 CSV 导入/导出添加 benchmark
- [x] 3.2 为资源列表筛选与同步 upsert 添加 benchmark

## 4. 回归与功能补缺

- [x] 4.1 梳理关键缺口并补充必要回归测试（按本 change 实际触达范围）
- [x] 4.2 确认 E2E 覆盖关键流程，必要时补最小用例

## 5. 验证与文档

- [x] 5.1 运行 `make fmt vet test race`、`make bench`、短时 `make fuzz` 验证通过
- [x] 5.2 在 change/design 中记录选型与效率证据（基准输出摘要）

## Workflow follow-up

- 按项目流程人工审核 proposal/spec/design/tasks 后再 apply。
- 实现合并后归档本 change，同步主 spec（code-quality-gates）。
