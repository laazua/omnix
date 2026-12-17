# Design

## Context

当前数据库没有外键级联，资源行与工单、发布任务、签发请求、诊断记录之间通过 `resource_id` / `resource_ids` / `task_id` 关联。开发时只清空 `resource` 会留下悬空引用；现有 `DeleteResource` 会写日志并受未完成工单保护，不适合批量重置。

参见 `proposal.md` 和 `specs/dev-resource-reset/spec.md`。

## Goals / Non-Goals

**Goals:**
- 提供一个独立、可预演、单事务的 SQLite 清理入口。
- 清理资源及其直接或间接依赖资源的数据，同时保留账号、凭证与业务配置。
- 用测试固定清理边界与失败回滚行为。

**Non-Goals:**
- 不提供 HTTP 接口或前端入口。
- 不接入 `make build`、`make all` 产物，也不进入正常服务运行流程。
- 不支持 PostgreSQL 或远程数据库。
- 不清理 `cloud_account`、凭证、模型配置、权限、用户或自增序列。

## Decisions

1. **独立命令 `cmd/omnix-devtool`**
   - 使用标准库 `flag` 接收 `--db` 与 `--yes`；`--db` 必填，只接受已存在的本地 SQLite 文件。
   - 不读取 `OMNIX_DB` / `OMNIX_DB_DRIVER` / `OMNIX_DB_DSN`，避免环境变量误指向其他数据库。
   - 不加入 `Makefile` 的 `build` 目标；开发时通过 `go run ./cmd/omnix-devtool ...` 使用。

2. **存储层重置函数**
   - 在 `internal/store` 新增 `ResetResourceDomain(db *sql.DB, execute bool) (ResetCounts, error)`（名称可在实现时按包内风格微调）。
   - 在同一事务内先查询待删 ID/计数；`execute=false` 时回滚，`execute=true` 时按子表到父表顺序删除后提交。
   - 工单以 `resource_id IS NOT NULL` 识别引用资源记录；发布任务以 `resource_id != 0` 或 `resource_ids` 解析出非空资源集合识别；签发请求按被删任务的 `task_id` 或 `task_run_id` 关联清理，诊断场景 `task_id=0` 的记录保留。
   - 删除顺序：`resource_log`、`action_log` → 引用资源工单的 `ticket_log`、`ticket` → 关联 `release_sign_request` → `release_task_run` → `release_task` → `diagnosis_connection_resource` → 非空 `resource_id` 的 `diagnosis_run` → `resource`。
   - `release_task.resource_ids` 使用 JSON 解析判断是否引用资源；无法解析时按引用资源处理以避免遗留孤儿任务。

3. **预演输出**
   - 默认输出目标路径、逐表待删行数和合计，并提示加 `--yes` 执行；不修改数据库。
   - `--yes` 时输出逐表实际删除行数。输出使用稳定表名，便于开发者确认清理范围。

## Risks / Trade-offs

- [实际清理不可逆] → 默认预演、要求显式 `--db` 与 `--yes`，并打印目标路径与各表行数。
- [服务运行中占用 SQLite] → 沿用 busy timeout，锁冲突时返回错误并回滚；文档提示清理前停止本地服务。
- [清理边界随表结构变化遗漏新表] → 在存储层集中维护重置逻辑并用覆盖各关联表的测试固定行为，新增资源关联表时同步更新测试。
